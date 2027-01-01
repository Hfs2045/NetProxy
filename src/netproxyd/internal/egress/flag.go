// Package egress 提供节点所在国家（旗帜）的查询。
//
// 代理页的节点列表来自 /policy-groups，那里只有 tag 和类型，没有服务器地址。
// 本模块从 Catalog 的 provider.json 读出每个节点的 server，解析成 IP 后
// 查 ipwho.is 拿到国家代码，再拼成 emoji 国旗。
//
// 结果按 server 缓存（24 小时）：节点不会频繁换服务器，
// 而每个 IP 一次查询都要发网。
package egress

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// flagTTL 服务器地址到国家代码的缓存时长。
	flagTTL = 24 * time.Hour
	// flagLookupTimeout 单个 IP 的国家查询超时。
	flagLookupTimeout = 6 * time.Second
	// flagMaxBody 单次应答上限。
	flagMaxBody = 64 << 10
	// flagMaxWorkers 并发查询数。IP 查询很轻，可以并发。
	// 一百多个节点去重后通常只剩三四十个地址，这里留够并发。
	flagMaxWorkers = 16
)

// FlagInfo 是一个节点的国家信息。
type FlagInfo struct {
	// Tag 是节点标签（providerTag/nodeTag 形式）。
	Tag string `json:"tag"`
	// Server 是节点服务器地址。
	Server string `json:"server,omitempty"`
	// CountryCode 是两位国家代码，如 JP。
	CountryCode string `json:"country_code,omitempty"`
	// Flag 是 emoji 国旗，如 🇯🇵。
	Flag string `json:"flag,omitempty"`
	// Country 是国家名。
	Country string `json:"country,omitempty"`
	// Error 表示这一项没查到。
	Error string `json:"error,omitempty"`
}

// flagCacheItem 是缓存条目。
type flagCacheItem struct {
	code    string
	country string
	at      time.Time
}

var (
	flagMu    sync.Mutex
	flagCache = map[string]flagCacheItem{}
)

// FlagLookup 按 IP 查国家代码与国名，带 24 小时缓存。
func FlagLookup(ctx context.Context, ip string) (string, string, error) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return "", "", errors.New("IP 为空")
	}
	flagMu.Lock()
	if item, ok := flagCache[ip]; ok && time.Since(item.at) < flagTTL {
		flagMu.Unlock()
		return item.code, item.country, nil
	}
	flagMu.Unlock()

	code, country, err := queryFlag(ctx, ip)
	if err != nil {
		return "", "", err
	}
	flagMu.Lock()
	flagCache[ip] = flagCacheItem{code: code, country: country, at: time.Now()}
	flagMu.Unlock()
	return code, country, nil
}

// flagSource 是一个按 IP 查国家的服务。
type flagSource struct {
	name string
	// url 是服务前缀，IP 拼在后面。
	url string
	// suffix 接在 IP 之后（ipapi.co 需要 /json/ 后缀）。
	suffix string
	parse  func(body []byte) (string, string, error)
}

// flagSources 按顺序尝试的归属查询源。
//
// 单个源偶尔会超时或限流，所以像 IP 页那样多备几个，
// 前一个失败就换下一个。
var flagSources = []flagSource{
	{name: "ipwho.is", url: "https://ipwho.is/", parse: parseFlagIPWho},
	{name: "ipapi.co", url: "https://ipapi.co/", suffix: "/json/", parse: parseFlagIPAPICo},
}

// queryFlag 并发查询各归属源，谁先回有效结果就用谁。
func queryFlag(ctx context.Context, ip string) (string, string, error) {
	type answer struct {
		code    string
		country string
		err     error
	}
	results := make(chan answer, len(flagSources))
	for _, item := range flagSources {
		go func(item flagSource) {
			code, country, err := queryFlagSource(ctx, item, ip)
			results <- answer{code: code, country: country, err: err}
		}(item)
	}
	var last error
	for left := len(flagSources); left > 0; left-- {
		result := <-results
		if result.err != nil {
			last = result.err
			continue
		}
		return result.code, result.country, nil
	}
	if last == nil {
		last = errors.New("查询失败")
	}
	return "", "", last
}

// queryFlagSource 请求单个归属源并解析结果。
func queryFlagSource(ctx context.Context, item flagSource, ip string) (string, string, error) {
	target := item.url + url.PathEscape(ip) + item.suffix
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", "", err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	// ipapi.co 用 Accept 头筛格式，缺省会返回 406。
	request.Header.Set("Accept-Language", "en")
	client := &http.Client{Timeout: flagLookupTimeout}
	response, err := client.Do(request)
	if err != nil {
		return "", "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("HTTP %d", response.StatusCode)
	}
	body := make([]byte, flagMaxBody)
	length, err := response.Body.Read(body)
	if err != nil && length == 0 {
		return "", "", errors.New("应答为空")
	}
	return item.parse(body[:length])
}

// parseFlagIPWho 解析 ipwho.is 的应答。
func parseFlagIPWho(body []byte) (string, string, error) {
	// ipwho.is 返回的字段很多，这里只取需要的几个，避免因多余字段解析失败。
	var payload struct {
		Success     *bool  `json:"success"`
		Message     string `json:"message"`
		Country     string `json:"country"`
		CountryCode string `json:"country_code"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", "", fmt.Errorf("解析应答失败: %w", err)
	}
	// ipwho.is 查不到时也返回 200，必须看 success 字段。
	if payload.Success != nil && !*payload.Success {
		message := strings.TrimSpace(payload.Message)
		if message == "" {
			message = "查询失败"
		}
		return "", "", errors.New(message)
	}
	return normalizeCountry(payload.CountryCode, payload.Country)
}

// parseFlagIPAPICo 解析 ipapi.co 的应答。
func parseFlagIPAPICo(body []byte) (string, string, error) {
	// ipapi.co 的 country 是两位代码，country_name 才是国名。
	var payload struct {
		Error      *struct {
			Info string `json:"info"`
		} `json:"error"`
		Country     string `json:"country"`
		CountryName string `json:"country_name"`
		CountryCode string `json:"country_code"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", "", fmt.Errorf("解析应答失败: %w", err)
	}
	if payload.Error != nil {
		message := strings.TrimSpace(payload.Error.Info)
		if message == "" {
			message = "查询失败"
		}
		return "", "", errors.New(message)
	}
	code := payload.CountryCode
	if code == "" {
		code = payload.Country
	}
	return normalizeCountry(code, payload.CountryName)
}

// normalizeCountry 校验国家代码并归一化。
func normalizeCountry(code, country string) (string, string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 2 {
		return "", "", errors.New("国家代码无效")
	}
	return code, strings.TrimSpace(country), nil
}

// ResolveServerIP 把节点服务器地址解析成 IP。
// 本身就是 IP 就直接返回；域名走一次 DNS。
func ResolveServerIP(ctx context.Context, server string) (string, error) {
	server = strings.TrimSpace(server)
	if server == "" {
		return "", errors.New("服务器地址为空")
	}
	// 去掉可能带的端口。
	if host, _, err := net.SplitHostPort(server); err == nil {
		server = host
	}
	if net.ParseIP(server) != nil {
		return server, nil
	}
	if !plausibleHostname(server) {
		return "", errors.New("不是有效地址")
	}
	resolver := &net.Resolver{}
	addresses, err := resolver.LookupIPAddr(ctx, server)
	if err != nil {
		return "", fmt.Errorf("解析 %s 失败: %w", server, err)
	}
	for _, address := range addresses {
		if ipv4 := address.IP.To4(); ipv4 != nil {
			return ipv4.String(), nil
		}
	}
	if len(addresses) > 0 {
		return addresses[0].IP.String(), nil
	}
	return "", fmt.Errorf("%s 没有可用地址", server)
}

// plausibleHostname 判断字符串是否像主机名。
//
// 有些订阅把注册机构名（如 "LLC"、"Inc."）或街道地址写进 server 字段，
// 这些值不能拿去 DNS 解析，否则会被解析到无关的地址，标出错误的国家。
func plausibleHostname(server string) bool {
	if server == "" || len(server) > 253 {
		return false
	}
	// 必须有根标签，且每一段都像域名标签。
	labels := strings.Split(server, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 {
			return false
		}
		for index := 0; index < len(label); index++ {
			char := label[index]
			switch {
			case char >= 'a' && char <= 'z':
			case char >= 'A' && char <= 'Z':
			case char >= '0' && char <= '9':
			case char == '-' || char == '_':
			default:
				return false
			}
		}
	}
	// 顶级标签必须是字母，不含空格也不像街道地址。
	top := labels[len(labels)-1]
	if len(top) < 2 {
		return false
	}
	for index := 0; index < len(top); index++ {
		char := top[index]
		if char < 'A' || char > 'Z' {
			if char < 'a' || char > 'z' {
				return false
			}
		}
	}
	return true
}

// FlagFromCode 用两位国家代码拼出 emoji 国旗。
func FlagFromCode(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 2 {
		return ""
	}
	var builder strings.Builder
	for _, letter := range code {
		if letter < 'A' || letter > 'Z' {
			return ""
		}
		builder.WriteRune(0x1F1E6 + (letter - 'A'))
	}
	return builder.String()
}

// ResolveFlags 批量查一组节点的国家与旗帜。
//
// items 是 (节点标签, 服务器地址) 列表。服务器地址相同的节点会共享结果，
// 并发查询，最后按输入顺序返回。
func ResolveFlags(ctx context.Context, items []FlagItem) []FlagInfo {
	results := make([]FlagInfo, len(items))
	for index, item := range items {
		results[index] = FlagInfo{Tag: item.Tag, Server: item.Server}
	}
	// 先按 server 去重，避免同一个 IP 查多次。
	unique := map[string]bool{}
	for _, item := range items {
		if item.Server != "" {
			unique[item.Server] = true
		}
	}
	servers := make([]string, 0, len(unique))
	for server := range unique {
		servers = append(servers, server)
	}
	codes := make(map[string]string, len(servers))
	countries := make(map[string]string, len(servers))
	var mutex sync.Mutex
	var wait sync.WaitGroup
	semaphore := make(chan struct{}, flagMaxWorkers)
	for _, server := range servers {
		wait.Add(1)
		go func(server string) {
			defer wait.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			ip, err := ResolveServerIP(ctx, server)
			if err != nil {
				return
			}
			code, country, err := FlagLookup(ctx, ip)
			if err != nil {
				return
			}
			mutex.Lock()
			codes[server] = code
			countries[server] = country
			mutex.Unlock()
		}(server)
	}
	wait.Wait()
	for index := range results {
		server := results[index].Server
		code, ok := codes[server]
		if !ok {
			if results[index].Server != "" {
				results[index].Error = "未识别"
			}
			continue
		}
		results[index].CountryCode = code
		results[index].Country = countries[server]
		results[index].Flag = FlagFromCode(code)
	}
	return results
}

// FlagItem 是待查询的节点。
type FlagItem struct {
	Tag    string
	Server string
}
