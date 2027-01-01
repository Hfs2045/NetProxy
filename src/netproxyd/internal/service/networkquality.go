package service

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/serviceapi"
)

// DefaultNetworkQualityConfigURL 是 sing-box 自带的测速配置源（Apple CDN）。
const DefaultNetworkQualityConfigURL = "https://mensura.cdn-apple.com/api/v1/gm/config"

// networkQualityOverhead 是单次网络质量测试里不由 maxRuntime 覆盖的固定开销。
//
// 核心的测试流程是：先下载测速配置，再做 5 次空闲延迟探测，最后才是受
// maxRuntime 约束的下载/上传采样。前两步各自要完成一次完整的 TLS 握手，
// 实测额外需要十几秒，所以超时预算必须把它们算进去，否则并发测速会被
// 整体超时误判成失败。
const networkQualityOverhead = 15 * time.Second

// NetworkQualityResult 是单个出站的带宽与延迟测试结果。
type NetworkQualityResult struct {
	// Outbound 是出站标签。
	Outbound string `json:"outbound"`
	// Mbps 是下载带宽（兆比特每秒）。
	Mbps float64 `json:"mbps"`
	// LatencyMs 是空闲延迟。
	LatencyMs int32 `json:"latency_ms,omitempty"`
	// ElapsedMs 是本次测速耗时。
	ElapsedMs int64 `json:"elapsed_ms,omitempty"`
	// Error 表示该出站测速失败。
	Error string `json:"error,omitempty"`
}

// MeasureNetworkQuality 并发测多个出站的带宽。
//
// 每个出站用独立的 Service API 调用（StartNetworkQualityTest 直接绑定出站，
// 不经过策略组），所以可以真正并发；并发数由 maxConcurrent 限制。
func MeasureNetworkQuality(
	ctx context.Context,
	options Options,
	outbounds []string,
	maxConcurrent int,
	maxRuntime time.Duration,
) ([]NetworkQualityResult, error) {
	if len(outbounds) == 0 {
		return nil, nil
	}
	if maxConcurrent <= 0 {
		maxConcurrent = 4
	}
	if maxRuntime <= 0 {
		maxRuntime = 10 * time.Second
	}
	options = normalizeOptions(options)
	// 批次要分几轮跑完，每轮都得有完整的测速时间，超时按轮数放大。
	rounds := (len(outbounds) + maxConcurrent - 1) / maxConcurrent
	options.RequestTimeout = time.Duration(rounds)*(maxRuntime+networkQualityOverhead) + 30*time.Second
	client, requestContext, cancel, err := newClient(ctx, options)
	if err != nil {
		return nil, err
	}
	defer cancel()

	results := make([]NetworkQualityResult, len(outbounds))
	var wait sync.WaitGroup
	semaphore := make(chan struct{}, maxConcurrent)
	for index, outbound := range outbounds {
		wait.Add(1)
		go func(index int, outbound string) {
			defer wait.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			results[index] = measureOne(requestContext, client, outbound, maxRuntime)
		}(index, outbound)
	}
	wait.Wait()
	return results, nil
}

// measureOne 测单个出站，取最后一帧的下载容量。
func measureOne(ctx context.Context, client *serviceapi.Client, outbound string, maxRuntime time.Duration) NetworkQualityResult {
	result := NetworkQualityResult{Outbound: outbound}
	err := client.NetworkQualityTest(ctx, outbound, DefaultNetworkQualityConfigURL, maxRuntime,
		func(progress serviceapi.NetworkQualityTestProgress) error {
			if progress.DownloadCapacity > 0 {
				// 核心返回的 downloadCapacity 单位是比特每秒，转成 Mbps。
				result.Mbps = float64(progress.DownloadCapacity) / 1e6
			}
			if progress.IdleLatencyMs > 0 {
				result.LatencyMs = progress.IdleLatencyMs
			}
			result.ElapsedMs = progress.ElapsedMs
			if progress.Error != "" {
				result.Error = progress.Error
			}
			return nil
		})
	if err != nil {
		if result.Error == "" {
			result.Error = err.Error()
		}
		result.Mbps = 0
		result.Error = shortSpeedError(result.Error)
		return result
	}
	if result.Mbps <= 0 && result.Error == "" {
		result.Error = "未取得测速结果"
	}
	result.Error = shortSpeedError(result.Error)
	return result
}

// shortSpeedError 把核心返回的长错误压成一句能直接显示的短句。
//
// 原始错误带着完整的 URL 和 Go 的错误包装，直接透传会在卡片里撑破一行，
// 甚至只剩下 "Post \"http:/" 这种没有信息量的残片。
func shortSpeedError(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return ""
	}
	switch {
	case strings.Contains(message, "fetch config"):
		return "取不到测速源"
	case strings.Contains(message, "measure idle latency"):
		return "延迟探测失败"
	case strings.Contains(message, "connection refused"):
		return "出口被拒绝"
	case strings.Contains(message, "tls: handshake failure"),
		strings.Contains(message, "TLS handshake timeout"):
		return "握手失败"
	case strings.Contains(message, "no such host"):
		return "域名解析失败"
	case strings.Contains(message, "network is unreachable"),
		strings.Contains(message, "no route to host"):
		return "网络不可达"
	case strings.Contains(message, "i/o timeout"),
		strings.Contains(message, "context deadline exceeded"),
		strings.Contains(message, "timeout"):
		return "测速超时"
	}
	// 兜底：只保留第一段，避免整串 URL 挤爆卡片。
	if index := strings.IndexByte(message, '\n'); index > 0 {
		message = message[:index]
	}
	if len(message) > 48 {
		message = message[:48]
	}
	return message
}
