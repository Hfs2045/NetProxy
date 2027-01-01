package egress

import "strings"

// 纯净度判断：不依赖任何 key 的启发式，只用 ipwho.is 的 connection.type
// 与 asn/org 名称做关键词匹配。ip.sb 没有 connection.type，只能靠关键词兜底。

// hostingKeywords 云厂商 / 机房 ASN 关键词（小写匹配）。
var hostingKeywords = []string{
	"amazon", "aws", "google cloud", "microsoft", "azure", "digitalocean", "vultr",
	"linode", "hetzner", "ovh", "oracle", "alibaba", "aliyun", "tencent cloud",
	"cloudflare", "akamai", "fastly", "bandwagon", "hostwinds", "leaseweb",
	"contabo", "scaleway", "upcloud",
}

// mobileKeywords 移动蜂窝网络关键词（小写匹配）。
var mobileKeywords = []string{
	"mobile", "cellular", "wireless", "china mobile", "t-mobile", "verizon wireless",
	"lte", "4g", "5g",
}

// proxyKeywords 代理 / VPN 服务商关键词（小写匹配）。
var proxyKeywords = []string{
	"vpn", "proxy", "tor", "nordvpn", "expressvpn", "mullvad", "surfshark", "wireguard",
}

// classify 归一化纯净度字段。
// connType 来自 ipwho.is 的 connection.type（可以是 business / education /
// government / hosting / inactive / isp），ip.sb 没有该字段时传空串。
func classify(info *Info, connType string) {
	switch strings.ToLower(strings.TrimSpace(connType)) {
	case "hosting":
		info.IPType = "hosting"
		info.IsHosting = true
	case "isp":
		info.IPType = "isp"
	case "business":
		info.IPType = "business"
	case "education", "government":
		// 学校 / 政府网络属于原生商宽一类，直接沿用原值。
		info.IPType = "business"
	case "inactive":
		// ipwho.is 标记为未分配的段，按机房处理更接近真实观感。
		info.IPType = "hosting"
		info.IsHosting = true
	case "mobile":
		info.IPType = "mobile"
		info.IsMobile = true
	case "proxy":
		info.IPType = "proxy"
		info.IsProxy = true
	}

	// 再补一层 org/isp 关键词匹配：ip.sb 只有组织名，没有 connection.type。
	text := strings.ToLower(strings.TrimSpace(info.Org + " " + info.ISP))
	if text != "" {
		if containsAny(text, hostingKeywords) {
			info.IsHosting = true
		}
		if containsAny(text, mobileKeywords) {
			info.IsMobile = true
		}
		if containsAny(text, proxyKeywords) {
			info.IsProxy = true
		}
	}

	// 源没给 connection.type（或给的是 isp/business）时，用标签反推一个类型。
	if info.IPType == "" {
		switch {
		case info.IsProxy:
			info.IPType = "proxy"
		case info.IsHosting:
			info.IPType = "hosting"
		case info.IsMobile:
			info.IPType = "mobile"
		default:
			info.IPType = "unknown"
		}
	}
}

// containsAny 判断文本是否命中任意关键词。
func containsAny(text string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}

// flagFromCountryCode 用两位国家代码拼出 emoji 国旗（🇨🇳）。
// api.ip.sb 不返回国旗，只能自己算；代码不合法时返回空串。
func flagFromCountryCode(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 2 {
		return ""
	}
	// 区域指示符 U+1F1E6 起步，按 A-Z 的偏移取字母。
	var builder strings.Builder
	for _, letter := range code {
		if letter < 'A' || letter > 'Z' {
			return ""
		}
		builder.WriteRune(0x1F1E6 + (letter - 'A'))
	}
	return builder.String()
}
