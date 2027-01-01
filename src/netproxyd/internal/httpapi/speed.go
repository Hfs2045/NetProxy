package httpapi

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/contract"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/host"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/service"
)

// registerSpeed 注册节点带宽测速。
// 并发跑多个出站，预算给到 60 秒。
func (s *Server) registerSpeed() {
	s.route("POST /api/v1/proxy/speedtest", 60*time.Second, true, s.speedTest)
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
