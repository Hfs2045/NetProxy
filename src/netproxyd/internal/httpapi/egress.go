package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/contract"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/egress"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/host"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/service"
)

// registerEgress 注册出口 IP 检测相关路由。
// 检测要发网，预算给到 15 秒；只读缓存命中时会立刻返回，所以不算昂贵操作。
func (s *Server) registerEgress() {
	s.route("GET /api/v1/egress/ip", 15*time.Second, false, s.egressIP)
	s.route("POST /api/v1/egress/ip/refresh", 15*time.Second, false, s.egressRefresh)
	// 测速是串行的重活：预算 30 秒，占一个 expensive 槽位。
	s.route("POST /api/v1/egress/speedtest", 30*time.Second, true, s.egressSpeedTest)
}

// egressIP 查询当前出口 IP。带 ?force=1 时绕过 10 分钟内存缓存强制重新检测。
func (s *Server) egressIP(ctx context.Context, r *http.Request) (contract.Result, error) {
	force := false
	switch r.URL.Query().Get("force") {
	case "", "0", "false":
	default:
		force = true
	}
	info, err := egress.Query(ctx, force)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Success("egress.ip", "出口 IP", info), nil
}

// egressRefresh 强制刷新出口 IP：效果等价于 GET /api/v1/egress/ip?force=1。
func (s *Server) egressRefresh(ctx context.Context, r *http.Request) (contract.Result, error) {
	// 请求体忽略：这个接口不需要任何参数，避免空体触发 415 之类的前置校验。
	info, err := egress.Query(ctx, true)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Success("egress.ip", "出口 IP", info), nil
}

// egressSpeedTest 对单个节点测带宽（Mbps）。
//
// 带宽无法并发测（会互相抢带宽），所以串行：临时把 Proxy 策略组切到目标成员 →
// 经本地 mixed 入站 127.0.0.1:7080 拉大文件 → 算 Mbps → 切回原成员。
// 请求体：{"core_started_at_millis":N,"member_tag":"..."}
//
// 注意：member_tag 可以是 Auto（urltest）里的成员，但 urltest 组不能手动选择，
// 所以实际是在 selector 组（默认 Proxy）里选中同名成员，因为两者 use_all_providers
// 共享同一批节点。若调用方传了 group_tag 且该组就是 selector，则直接用。
func (s *Server) egressSpeedTest(ctx context.Context, r *http.Request) (contract.Result, error) {
	var input struct {
		CoreStartedAtMillis *int64 `json:"core_started_at_millis"`
		GroupTag            string `json:"group_tag"`
		MemberTag           string `json:"member_tag"`
	}
	if err := resourceDecode(r, &input); err != nil {
		return contract.Result{}, err
	}
	if input.CoreStartedAtMillis == nil || strings.TrimSpace(input.MemberTag) == "" {
		return contract.Result{}, &service.Error{Code: "policy.invalid", Message: "必须提供核心实例标识与成员标签"}
	}

	before, err := host.ReadPolicyGroups(ctx, s.options)
	if err != nil {
		return contract.Result{}, err
	}
	// 找出能手动选择、且包含该成员的 selector 组；优先用调用方指定的组。
	selector, member, ok := pickSelector(before, input.GroupTag, input.MemberTag)
	if !ok {
		return contract.Result{}, &service.Error{Code: "policy.not_selectable", Message: "找不到包含该节点且可手动选择的策略组"}
	}
	original := ""
	for _, group := range before.Groups {
		if group.Tag == selector {
			original = group.Selected
			break
		}
	}
	target := service.PolicyTarget{CoreStartedAtMillis: *input.CoreStartedAtMillis, GroupTag: selector}

	result, err := egress.Measure(ctx,
		func(ctx context.Context) error {
			_, err := host.SelectPolicyGroup(ctx, s.options, target, member)
			return err
		},
		func(ctx context.Context) error {
			if original == "" || original == member {
				return nil
			}
			_, err := host.SelectPolicyGroup(ctx, s.options, target, original)
			return err
		},
	)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Success("egress.speed", "节点测速结果", result), nil
}

// pickSelector 在快照里找一个「可手动选择、且成员里有这个 tag」的 selector 组。
// preferred 是调用方建议的组名，能命中就优先用它。
func pickSelector(snapshot service.PolicySnapshot, preferred, member string) (string, string, bool) {
	for _, group := range snapshot.Groups {
		if group.Type != "selector" || !group.Selectable {
			continue
		}
		if preferred != "" && group.Tag != preferred {
			continue
		}
		for _, item := range group.Items {
			if item.Tag == member {
				return group.Tag, item.Tag, true
			}
		}
	}
	// 指定的组没有就退一步，任意 selector 都行。
	if preferred != "" {
		return pickSelector(snapshot, "", member)
	}
	return "", "", false
}
