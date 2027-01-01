package host

import (
	"context"
	"time"

	"github.com/NetProxy-Project/NetProxy/src/netproxyd/internal/service"
)

// MeasureNetworkQuality 并发测多个出站的带宽，交给核心的网络质量测试。
func MeasureNetworkQuality(
	ctx context.Context,
	options Options,
	outbounds []string,
	maxConcurrent int,
	maxRuntime time.Duration,
) ([]service.NetworkQualityResult, error) {
	return service.MeasureNetworkQuality(ctx, options.ServiceOptions(), outbounds, maxConcurrent, maxRuntime)
}
