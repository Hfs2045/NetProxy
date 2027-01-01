// Package egress 也提供节点带宽测试。
//
// sing-box / clash API 只有延迟（URLTest），没有带宽。这里用「临时切节点 →
// 经本地 mixed 入站 127.0.0.1:7080 拉大文件 → 算 Mbps → 恢复原节点」的方式串行测。
// 带宽不能并发测（互相抢），所以同一时刻只跑一个任务。
package egress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	// speedRequestTimeout 单个测速源的单次请求超时上限。
	// 换源时还有 2 个备源，所以不能太长，否则一个节点要等 45 秒。
	speedRequestTimeout = 9 * time.Second
	// speedWarmup 先读多少字节不计时（跳过 TLS 握手和慢启动）。
	speedWarmup = 256 << 10
	// speedMaxBody 最多读这么多，防止跑飞。
	speedMaxBody = 48 << 20
)

// speedSource 是一个测速下载源。
type speedSource struct {
	name string
	url  string
}

// speedSources 按顺序尝试的测速源。
//
// Cloudflare 的 __down 会偶发 429（限流）且对 bytes 有体积上限，
// 所以配了几个备源：第一个源失败就换下一个。
var speedSources = []speedSource{
	{name: "cloudflare", url: "https://speed.cloudflare.com/__down?bytes=33554432"},
	{name: "ovh", url: "https://proof.ovh.net/files/10Mb.dat"},
	{name: "google", url: "https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb"},
}

// SpeedResult 是单个节点的带宽测试结果。
// Mbps 为 0 且 Error 非空表示失败。
type SpeedResult struct {
	Mbps float64 `json:"mbps"`
	// Bytes 本次实际读到的有效字节数（不含 warmup）。
	Bytes int64  `json:"bytes,omitempty"`
	// DurationMs 计时时长。
	DurationMs int64  `json:"duration_ms,omitempty"`
	// Source 实际使用的测速源。
	Source string `json:"source,omitempty"`
	Error  string `json:"error,omitempty"`
}

var (
	speedMu  sync.Mutex
	speedRun = false
)

// 只有一个测速任务能跑，重复调用直接拒绝。
var ErrSpeedBusy = errors.New("已有测速任务在运行")

// Measure 对单个 outbound 测带宽。
//
// switchFn 负责把 selector 组切到这个成员，restoreFn 负责切回去；
// 两者都由调用方注入（因为 egress 包不知道策略组的实现）。
// 如果 switchFn 为 nil 就跳过切换（测试或直连场景）。
func Measure(ctx context.Context, switchFn, restoreFn func(context.Context) error) (SpeedResult, error) {
	speedMu.Lock()
	if speedRun {
		speedMu.Unlock()
		return SpeedResult{}, ErrSpeedBusy
	}
	speedRun = true
	speedMu.Unlock()
	defer func() {
		speedMu.Lock()
		speedRun = false
		speedMu.Unlock()
	}()

	if switchFn != nil {
		if err := switchFn(ctx); err != nil {
			return SpeedResult{}, fmt.Errorf("切换节点失败: %w", err)
		}
	}
	result := probe(ctx)
	if restoreFn != nil {
		// 恢复失败不能盖掉已有结果，但要把错误带出去。
		if err := restoreFn(context.WithoutCancel(ctx)); err != nil && result.Error == "" {
			result.Error = "恢复节点失败: " + err.Error()
		}
	}
	return result, nil
}

// probe 依次尝试各测速源，第一个成功的即采用。
func probe(ctx context.Context) SpeedResult {
	var lastErr string
	for _, source := range speedSources {
		result, err := probeSource(ctx, source)
		if err == nil {
			return result
		}
		lastErr = err.Error()
		if ctx.Err() != nil {
			break
		}
	}
	if lastErr == "" {
		lastErr = "没有可用的测速源"
	}
	return SpeedResult{Error: lastErr}
}

// probeSource 从单个源下载并算 Mbps。
//
// 计时分两段：先不计时地读掉 warmup（TLS 握手 + 慢启动），再开始计时读 speedMaxBody。
// 中途超时/断流也按已读字节算速度，除非一个字节都没读到。
func probeSource(ctx context.Context, source speedSource) (SpeedResult, error) {
	transport := &http.Transport{
		Proxy:               http.ProxyURL(&url.URL{Scheme: "http", Host: defaultProxyAddr}),
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		TLSHandshakeTimeout: 6 * time.Second,
		DisableCompression:  true,
	}
	client := &http.Client{Transport: transport, Timeout: speedRequestTimeout}
	defer transport.CloseIdleConnections()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source.url, nil)
	if err != nil {
		return SpeedResult{}, err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept-Encoding", "identity")
	response, err := client.Do(request)
	if err != nil {
		// URL 太长，卡片上显示不下；这里只保留底层原因。
		return SpeedResult{}, fmt.Errorf("连接失败: %s", rootCause(err))
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return SpeedResult{}, fmt.Errorf("HTTP %d", response.StatusCode)
	}

	// warmup 不计时；读到的字节不够就退回从头算。
	if _, err = io.CopyN(io.Discard, response.Body, speedWarmup); err != nil {
		if errors.Is(err, io.EOF) {
			return SpeedResult{}, errors.New("测试文件过小")
		}
		return SpeedResult{}, fmt.Errorf("预热下载失败: %w", err)
	}
	started := time.Now()
	count, copyErr := io.CopyN(io.Discard, response.Body, speedMaxBody)
	elapsed := time.Since(started)
	// 读满 speedMaxBody 时 CopyN 返回 nil；提前 EOF 但读到了数据也算有效。
	if count == 0 {
		if copyErr != nil && (errors.Is(copyErr, context.DeadlineExceeded) || osIsTimeout(copyErr)) {
			return SpeedResult{}, errors.New("下载超时，节点不可用")
		}
		if copyErr != nil {
			return SpeedResult{}, fmt.Errorf("下载中断: %w", copyErr)
		}
		return SpeedResult{}, errors.New("下载无效")
	}
	if elapsed <= 0 {
		return SpeedResult{}, errors.New("计时异常")
	}
	mbps := float64(count) * 8 / elapsed.Seconds() / 1e6
	return SpeedResult{
		Mbps:       round2(mbps),
		Bytes:      count,
		DurationMs: elapsed.Milliseconds(),
		Source:     source.name,
	}, nil
}

// rootCause 剥掉 url.Error 里冗长的 URL，只留底层原因。
func rootCause(err error) string {
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		return urlErr.Err.Error()
	}
	return err.Error()
}

func osIsTimeout(err error) bool {
	type timeout interface{ Timeout() bool }
	var t timeout
	return errors.As(err, &t) && t.Timeout()
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}
