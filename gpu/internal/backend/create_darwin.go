//go:build darwin

package backend

import "github.com/liuqi0826/common/gpu/internal/metal"

// Create 返回平台 GPU 实例。
func Create(cfg *InstanceConfig) (Instance, error) {
	return metal.CreateInstance(cfg)
}
