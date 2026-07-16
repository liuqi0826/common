//go:build js

package backend

import "github.com/liuqi0826/common/gpu/internal/wasmgpu"

// Create 返回平台 GPU 实例。
func Create(cfg *InstanceConfig) (Instance, error) {
	return wasmgpu.CreateInstance(cfg)
}
