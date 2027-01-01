package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/catalog"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/contract"
	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/egress"
)

// registerFlags 注册节点国家旗帜查询。
// 要发外网查 IP 归属，预算 45 秒；命中缓存时立刻返回。
func (s *Server) registerFlags() {
	s.route("GET /api/v1/nodes/flags", 45*time.Second, false, s.nodeFlags)
}

// nodeFlags 返回各节点的服务器地址与国家旗帜。
//
// 节点列表来自 Catalog（provider.json 里带 server），不是 /policy-groups：
// 后者只有标签和类型，拿不到服务器地址。
func (s *Server) nodeFlags(ctx context.Context, r *http.Request) (contract.Result, error) {
	if _, err := resourceQuery(r); err != nil {
		return contract.Result{}, err
	}
	// RawServers: 需要真实地址才能查归属国家；脱敏地址（140.83.*.*）查不了。
	groups, err := catalog.Scan(ctx, catalog.ScanOptions{
		Root: s.options.CatalogRoot, Type: "all", ProgressDir: s.options.ProgressDir,
		WithNodes: true, RawServers: true,
	})
	if err != nil {
		return contract.Result{}, err
	}
	items := make([]egress.FlagItem, 0, 64)
	for _, group := range groups {
		for _, node := range group.Nodes {
			items = append(items, egress.FlagItem{
				Tag:    group.Group.RuntimeTag + "/" + node.Tag,
				Server: node.Server,
			})
		}
	}
	results := egress.ResolveFlags(ctx, items)
	// 不回传真实服务器地址，保持上游对接口输出的脱敏约定。
	for index := range results {
		results[index].Server = ""
	}
	return contract.Success("node.flags", "节点国家旗帜", results), nil
}
