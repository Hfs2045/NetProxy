package service

import (
	"context"
	"sync"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/serviceapi"
)

// DefaultNetworkQualityConfigURL 是 sing-box 自带的测速配置源（Apple CDN）。
const DefaultNetworkQualityConfigURL = "https://mensura.cdn-apple.com/api/v1/gm/config"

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
	options.RequestTimeout = time.Duration(rounds)*maxRuntime + 30*time.Second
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
		return result
	}
	if result.Mbps <= 0 && result.Error == "" {
		result.Error = "未取得测速结果"
	}
	return result
}
