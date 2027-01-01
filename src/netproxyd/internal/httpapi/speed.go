package httpapi

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/contract"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/host"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/service"
)

// speedTestBudget 是成员数量未知时的兜底超时预算。
const speedTestBudget = 60 * time.Second

// speedTestOverhead 是单次网络质量测试里不由采样时长覆盖的固定开销。
//
// 核心要先下载测速配置、再做 5 次空闲延迟探测，这些步骤各自要完成一次
// 完整的 TLS 握手，实测额外需要十几秒。
const speedTestOverhead = 15 * time.Second

// registerSpeed 注册节点带宽测速。
// 超时预算按待测节点数量动态放大，否则节点一多就会被整体超时误判成失败。
func (s *Server) registerSpeed() {
	s.routeWithBudget("POST /api/v1/proxy/speedtest", speedTestBudget, s.speedTestBudget, true, s.speedTest)
}

// speedTestBudget 根据请求里的成员数量算出这次测速需要多久。
//
// 请求正文只能读一次，所以先完整取出再放回去，handler 才能正常解析。
func (s *Server) speedTestBudget(r *http.Request) time.Duration {
	if r.Body == nil || r.Body == http.NoBody {
		return speedTestBudget
	}
	content, err := io.ReadAll(io.LimitReader(r.Body, bodyLimit))
	if err != nil {
		return speedTestBudget
	}
	r.Body = io.NopCloser(bytes.NewReader(content))
	var input struct {
		Members           []string `json:"members"`
		MaxConcurrent     int      `json:"max_concurrent"`
		MaxRuntimeSeconds int      `json:"max_runtime_seconds"`
	}
	if err := json.Unmarshal(content, &input); err != nil {
		return speedTestBudget
	}
	count := len(input.Members)
	if count == 0 {
		// 成员由后端按策略组解析，数量未知，用最坏情况给足预算。
		return maxOperationTime
	}
	concurrent := input.MaxConcurrent
	if concurrent <= 0 {
		concurrent = 6
	}
	if concurrent > 10 {
		concurrent = 10
	}
	runtime := time.Duration(input.MaxRuntimeSeconds) * time.Second
	if runtime <= 0 {
		runtime = 8 * time.Second
	}
	if runtime > 20*time.Second {
		runtime = 20 * time.Second
	}
	rounds := (count + concurrent - 1) / concurrent
	// 每轮都要跑完整的配置下载与空闲探测，预算按轮数放大。
	return time.Duration(rounds)*(runtime+speedTestOverhead) + 30*time.Second
}

// speedTest 对策略组里的节点并发测带宽。
//
// 请求体：{"core_started_at_millis":N,"group_tag":"...","members":["..."]}
// members 为空时测整组（排除策略组本身与 block）。
//
// 用 sing-box 的 StartNetworkQualityTest：它直接绑定指定出站，
// 不经过策略组，所以多个节点可以真正并发测速。
func (s *Server) speedTest(ctx context.Context, r *http.Request) (contract.Result, error) {
	var input struct {
		CoreStartedAtMillis *int64 `json:"core_started_at_millis"`
		GroupTag            string `json:"group_tag"`
		Members             []string `json:"members"`
		MaxConcurrent       int    `json:"max_concurrent"`
		MaxRuntimeSeconds   int    `json:"max_runtime_seconds"`
	}
	if err := resourceDecode(r, &input); err != nil {
		return contract.Result{}, err
	}
	if input.CoreStartedAtMillis == nil {
		return contract.Result{}, &service.Error{Code: "policy.invalid", Message: "必须提供核心实例标识"}
	}
	members, err := s.speedTestMembers(ctx, input.GroupTag, input.Members)
	if err != nil {
		return contract.Result{}, err
	}
	if len(members) == 0 {
		return contract.Result{}, &service.Error{Code: "policy.member_not_found", Message: "没有可测速的节点"}
	}
	concurrent := input.MaxConcurrent
	if concurrent <= 0 {
		concurrent = 6
	}
	if concurrent > 10 {
		concurrent = 10
	}
	runtime := time.Duration(input.MaxRuntimeSeconds) * time.Second
	if runtime <= 0 {
		runtime = 8 * time.Second
	}
	if runtime > 20*time.Second {
		runtime = 20 * time.Second
	}
	results, err := host.MeasureNetworkQuality(ctx, s.options, members, concurrent, runtime)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Success("proxy.speed", "节点测速结果", results), nil
}

// speedTestMembers 确定要测哪些出站。
//
// 优先用调用方给的 members；没给就取策略组成员，排除策略组与 block。
func (s *Server) speedTestMembers(ctx context.Context, groupTag string, requested []string) ([]string, error) {
	if len(requested) > 0 {
		return requested, nil
	}
	snapshot, err := host.ReadPolicyGroups(ctx, s.options)
	if err != nil {
		return nil, err
	}
	members := make([]string, 0, 32)
	seen := make(map[string]bool)
	for _, group := range snapshot.Groups {
		if groupTag != "" && group.Tag != groupTag {
			continue
		}
		for _, item := range group.Items {
			// 策略组本身与 block 都不是可测速的出站。
			if item.Type == "block" || item.Type == "selector" ||
				item.Type == "urltest" || item.Type == "loadbalance" {
				continue
			}
			if seen[item.Tag] {
				continue
			}
			seen[item.Tag] = true
			members = append(members, item.Tag)
		}
	}
	if groupTag != "" && len(members) == 0 {
		return nil, &service.Error{Code: "policy.group_not_found", Message: "核心中没有这个策略组"}
	}
	slices.Sort(members)
	return members, nil
}
