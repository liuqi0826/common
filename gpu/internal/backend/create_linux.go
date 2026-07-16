//go:build linux && !android

package backend

import "github.com/liuqi0826/common/gpu/internal/vulkan"

// Create 返回平台 GPU 实例。
func Create(cfg *InstanceConfig) (Instance, error) {
	return vulkan.CreateInstance(cfg)
}
