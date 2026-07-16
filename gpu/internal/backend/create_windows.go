//go:build windows

package backend

import (
	"os"
	"strings"

	"github.com/liuqi0826/common/gpu/internal/d3d12"
	"github.com/liuqi0826/common/gpu/internal/vulkan"
)

// Create 返回平台 GPU 实例。
// 默认使用 D3D12；将 Backends 设为 ["vulkan"] 或设置环境变量 GPU_BACKEND=vulkan 以使用 Vulkan。
func Create(cfg *InstanceConfig) (Instance, error) {
	if wantVulkan(cfg) {
		return vulkan.CreateInstance(cfg)
	}
	return d3d12.CreateInstance(cfg)
}

func wantVulkan(cfg *InstanceConfig) bool {
	if cfg != nil {
		for _, b := range cfg.Backends {
			if strings.EqualFold(b, "vulkan") {
				return true
			}
		}
	}
	return strings.EqualFold(strings.TrimSpace(os.Getenv("GPU_BACKEND")), "vulkan")
}
