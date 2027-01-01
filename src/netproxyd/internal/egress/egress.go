// Package egress 检测当前出口 IP 及其纯净度。
//
// 做法参考 Magic V2Ray：并发请求 api.ip.sb 与 ipwho.is 两个源，
// 谁的应答「字段完整」谁就是赢家；先到但不完整的应答只作为兜底。
// 请求默认经由本地 sing-box 的 mixed 入站发起，代理不可用时自动回退直连。
package egress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	json "encoding/json/v2"
)

const (
	// defaultProxyAddr 是 defaults/config/singbox/config.json 里的 mixed 入站：
	// {"type":"mixed","tag":"mixed-in","listen":"127.0.0.1","listen_port":7080}
	// 走它发起检测请求，拿到的才是「代理出口」的 IP 而不是本机直连 IP。
	defaultProxyAddr = "127.0.0.1:7080"
	// requestTimeout 单个源的请求超时；两个源并发，整体远小于接口的 15 秒预算。
	requestTimeout = 8 * time.Second
	// cacheTTL 检测结果的内存缓存时长，避免每次打开页面都发网。
	cacheTTL = 10 * time.Minute
	// maxBodySize 应答体上限，两个源正常都只有几百字节。
	maxBodySize = 64 << 10
	// userAgent 部分源会按 UA 拒绝空 UA 的请求。
	userAgent = "NetProxy-EgressCheck/1.0"
)

// ipPattern 校验 IP 文本，兼容 IPv4 与 IPv6（双栈时 api.ip.sb 会返回 IPv6）。
var ipPattern = regexp.MustCompile(`^[0-9a-fA-F:.]{3,45}$`)

// Info 是出口 IP 检测的最终结果。
type Info struct {
	IP            string  `json:"ip"`
	ISP           string  `json:"isp,omitempty"`
	Org           string  `json:"organization,omitempty"`
	ASN           int     `json:"asn,omitempty"`
	Country       string  `json:"country,omitempty"`
	CountryCode   string  `json:"country_code,omitempty"`
	Region        string  `json:"region,omitempty"`
	RegionCode    string  `json:"region_code,omitempty"`
	City          string  `json:"city,omitempty"`
	Timezone      string  `json:"timezone,omitempty"`
	PostalCode    string  `json:"postal_code,omitempty"`
	ContinentCode string  `json:"continent_code,omitempty"`
	Latitude      float64 `json:"latitude,omitempty"`
	Longitude     float64 `json:"longitude,omitempty"`
	// 归一化后的纯净度判断，见 purity.go 的 classify。
	IPType    string `json:"ip_type,omitempty"` // hosting / isp / business / mobile / proxy / unknown
	IsProxy   bool   `json:"is_proxy"`
	IsHosting bool   `json:"is_hosting"`
	IsMobile  bool   `json:"is_mobile"`
	Flag      string `json:"flag,omitempty"`       // emoji 国旗
	Source    string `json:"source,omitempty"`     // ip.sb / ipwho.is
	LatencyMs int64  `json:"latency_ms,omitempty"` // 请求耗时
	CheckedAt string `json:"checked_at,omitempty"`
}

// proxyClient 经由本地 sing-box mixed 入站出网。
var proxyClient = newClient(&url.URL{Scheme: "http", Host: defaultProxyAddr})

// directClient 是回退用的直连客户端（不带 Proxy）。
var directClient = newClient(nil)

func newClient(proxy *url.URL) *http.Client {
	transport := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout: 4 * time.Second,
		IdleConnTimeout:     30 * time.Second,
		MaxIdleConns:        4,
	}
	if proxy != nil {
		transport.Proxy = http.ProxyURL(proxy)
	}
	return &http.Client{Transport: transport, Timeout: requestTimeout}
}

// source 描述一个检测源；parse 返回归一化后的 Info 以及源的 connection.type（可选）。
type source struct {
	name  string
	url   string
	parse func([]byte) (Info, string, error)
}

// sources 两个源同时查，谁先回完整数据谁赢。
var sources = []source{
	{name: "ip.sb", url: "https://api.ip.sb/geoip", parse: parseIPSB},
	{name: "ipwho.is", url: "https://ipwho.is/", parse: parseIPWho},
}

// Query 返回出口 IP 信息。force 为 true 时跳过内存缓存强制重新检测。
func Query(ctx context.Context, force bool) (Info, error) {
	if !force {
		if cached, ok := loadCache(); ok {
			return cached, nil
		}
	}
	info, err := race(ctx)
	if err != nil {
		return Info{}, err
	}
	saveCache(info)
	return info, nil
}

type fetchResult struct {
	info Info
	err  error
}

// race 并发请求两个源：先到且字段完整的应答立即胜出，
// 先到但不完整的先存着继续等另一个源，两个都不完整才用兜底结果。
func race(ctx context.Context) (Info, error) {
	results := make(chan fetchResult, len(sources))
	for _, item := range sources {
		go func(item source) {
			info, err := fetch(ctx, item)
			// 带缓冲的 chan 保证败者协程也能写出去并退出，不会泄漏。
			results <- fetchResult{info: info, err: err}
		}(item)
	}
	var (
		partial     Info
		havePartial bool
		lastErr     error
	)
	for left := len(sources); left > 0; left-- {
		select {
		case result := <-results:
			if result.err != nil {
				lastErr = result.err
				continue
			}
			if complete(result.info) {
				// 字段完整：立即胜出。
				return result.info, nil
			}
			if !havePartial {
				partial, havePartial = result.info, true
			}
		case <-ctx.Done():
			// 上下文取消：不再等剩下的源，有兜底结果就用兜底结果。
			lastErr = ctx.Err()
			left = 1 // 递减后会退出循环
		}
	}
	if havePartial {
		return partial, nil
	}
	if lastErr == nil {
		lastErr = errors.New("出口 IP 检测失败：两个检测源都没有返回有效数据")
	}
	return Info{}, lastErr
}

// complete 判断应答字段是否完整（对应 Magic V2Ray 的 _geoComplete）。
// 注意 Info 的 Latitude/Longitude 用 float64，无法区分「缺失」与真实 0，
// 这里以「不同时为 0」近似原实现的 latitude != null && longitude != null。
func complete(info Info) bool {
	return info.IP != "" &&
		info.CountryCode != "" &&
		(info.ISP != "" || info.Org != "") &&
		info.ASN > 0 &&
		(info.City != "" || info.Region != "") &&
		(info.Latitude != 0 || info.Longitude != 0)
}

// fetch 请求单个源：先走本地代理，代理不可用时回退直连再试一次。
func fetch(ctx context.Context, item source) (Info, error) {
	started := time.Now()
	body, err := get(ctx, item.url, true)
	if err != nil {
		// sing-box 没启动或端口被改过：直连重试，换机换配置都不至于整个功能失效。
		body, err = get(ctx, item.url, false)
		if err != nil {
			return Info{}, err
		}
	}
	info, connType, err := item.parse(body)
	if err != nil {
		return Info{}, err
	}
	info.Source = item.name
	info.LatencyMs = time.Since(started).Milliseconds()
	info.CheckedAt = time.Now().Format(time.RFC3339)
	classify(&info, connType)
	return info, nil
}

// get 发起 GET 请求；viaProxy 为 true 时经本地 mixed 入站（HTTP 代理）。
func get(ctx context.Context, target string, viaProxy bool) ([]byte, error) {
	client := directClient
	if viaProxy {
		client = proxyClient
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		if viaProxy {
			return nil, fmt.Errorf("经本地代理请求 %s 失败: %w", target, err)
		}
		return nil, fmt.Errorf("请求 %s 失败: %w", target, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("请求 %s 返回 HTTP %d", target, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBodySize))
	if err != nil {
		return nil, fmt.Errorf("读取 %s 应答失败: %w", target, err)
	}
	return body, nil
}

// validIP 用正则校验 IP 文本，挡住 "error"、"undefined" 之类的脏值。
func validIP(text string) bool {
	return ipPattern.MatchString(text)
}

// flexInt 兼容 ASN 既可能是数字（ipwho.is）也可能是字符串（个别线路）。
// 解析失败时保持 0，不让整个源因为一个字段作废。
type flexInt int

func (value *flexInt) UnmarshalJSON(data []byte) error {
	text := strings.Trim(strings.TrimSpace(string(data)), `"`)
	if text == "" || text == "null" {
		*value = 0
		return nil
	}
	if number, err := strconv.Atoi(text); err == nil {
		*value = flexInt(number)
	}
	return nil
}

// geoIPSB 对应 https://api.ip.sb/geoip 的平铺结构（没有 postal 和 flag）。
type geoIPSB struct {
	IP              string  `json:"ip"`
	ISP             string  `json:"isp"`
	Organization    string  `json:"organization"`
	ASNOrganization string  `json:"asn_organization"`
	ASN             flexInt `json:"asn"`
	Country         string  `json:"country"`
	CountryCode     string  `json:"country_code"`
	Region          string  `json:"region"`
	RegionCode      string  `json:"region_code"`
	City            string  `json:"city"`
	Timezone        string  `json:"timezone"`
	ContinentCode   string  `json:"continent_code"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
}

// geoIPWho 对应 https://ipwho.is/ 的嵌套结构。
type geoIPWho struct {
	IP            string  `json:"ip"`
	Success       *bool   `json:"success"`
	Message       string  `json:"message"`
	Country       string  `json:"country"`
	CountryCode   string  `json:"country_code"`
	Region        string  `json:"region"`
	RegionCode    string  `json:"region_code"`
	City          string  `json:"city"`
	Postal        string  `json:"postal"`
	ContinentCode string  `json:"continent_code"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Flag          struct {
		Emoji string `json:"emoji"`
	} `json:"flag"`
	Connection struct {
		ASN  flexInt `json:"asn"`
		Org  string  `json:"org"`
		ISP  string  `json:"isp"`
		Type string  `json:"type"`
	} `json:"connection"`
	Timezone struct {
		ID string `json:"id"`
	} `json:"timezone"`
}

// parseIPSB 归一化 api.ip.sb 的应答；它没有 connection.type，返回空串。
func parseIPSB(body []byte) (Info, string, error) {
	var raw geoIPSB
	if err := json.Unmarshal(body, &raw); err != nil {
		return Info{}, "", fmt.Errorf("解析 api.ip.sb 应答失败: %w", err)
	}
	info := Info{
		IP:            strings.TrimSpace(raw.IP),
		ISP:           strings.TrimSpace(raw.ISP),
		Org:           strings.TrimSpace(raw.Organization),
		ASN:           int(raw.ASN),
		Country:       raw.Country,
		CountryCode:   strings.ToUpper(strings.TrimSpace(raw.CountryCode)),
		Region:        raw.Region,
		RegionCode:    raw.RegionCode,
		City:          raw.City,
		Timezone:      raw.Timezone,
		ContinentCode: raw.ContinentCode,
		Latitude:      raw.Latitude,
		Longitude:     raw.Longitude,
	}
	if info.Org == "" {
		// organization 为空时退到 asn_organization，两个字段语义相同。
		info.Org = strings.TrimSpace(raw.ASNOrganization)
	}
	if !validIP(info.IP) {
		return Info{}, "", errors.New("api.ip.sb 返回的 IP 格式无效")
	}
	// api.ip.sb 不返回国旗，用国家代码自己拼一个。
	info.Flag = flagFromCountryCode(info.CountryCode)
	return info, "", nil
}

// parseIPWho 归一化 ipwho.is 的应答，并把 connection.type 交给 classify。
func parseIPWho(body []byte) (Info, string, error) {
	var raw geoIPWho
	if err := json.Unmarshal(body, &raw); err != nil {
		return Info{}, "", fmt.Errorf("解析 ipwho.is 应答失败: %w", err)
	}
	// ipwho.is 报错也返回 200，必须用 success 字段判失败。
	if raw.Success != nil && !*raw.Success {
		message := strings.TrimSpace(raw.Message)
		if message == "" {
			message = "success=false"
		}
		return Info{}, "", fmt.Errorf("ipwho.is 返回失败: %s", message)
	}
	info := Info{
		IP:            strings.TrimSpace(raw.IP),
		ISP:           strings.TrimSpace(raw.Connection.ISP),
		Org:           strings.TrimSpace(raw.Connection.Org),
		ASN:           int(raw.Connection.ASN),
		Country:       raw.Country,
		CountryCode:   strings.ToUpper(strings.TrimSpace(raw.CountryCode)),
		Region:        raw.Region,
		RegionCode:    raw.RegionCode,
		City:          raw.City,
		Timezone:      raw.Timezone.ID,
		PostalCode:    raw.Postal,
		ContinentCode: raw.ContinentCode,
		Latitude:      raw.Latitude,
		Longitude:     raw.Longitude,
		Flag:          raw.Flag.Emoji,
	}
	if !validIP(info.IP) {
		return Info{}, "", errors.New("ipwho.is 返回的 IP 格式无效")
	}
	if info.Org == "" {
		info.Org = info.ISP
	}
	return info, strings.TrimSpace(raw.Connection.Type), nil
}

// 内存缓存，10 分钟过期，避免每次打开页面都发网。
var (
	cacheMu    sync.Mutex
	cacheValue Info
	cacheAt    time.Time
)

// loadCache 返回未过期的缓存结果。
func loadCache() (Info, bool) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if cacheValue.IP == "" || time.Since(cacheAt) > cacheTTL {
		return Info{}, false
	}
	// 缓存里已经存了 CheckedAt，直接返回即可。
	return cacheValue, true
}

// saveCache 写入缓存并记录时间戳。
func saveCache(info Info) {
	cacheMu.Lock()
	cacheValue, cacheAt = info, time.Now()
	cacheMu.Unlock()
}
