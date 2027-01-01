package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/contract"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/egress"
)

// registerEgress 注册出口 IP 检测相关路由。
// 检测要发网，预算给到 15 秒；只读缓存命中时会立刻返回，所以不算昂贵操作。
func (s *Server) registerEgress() {
	s.route("GET /api/v1/egress/ip", 15*time.Second, false, s.egressIP)
	s.route("POST /api/v1/egress/ip/refresh", 15*time.Second, false, s.egressRefresh)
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
