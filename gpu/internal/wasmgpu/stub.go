//go:build !js

package wasmgpu

import (
	"fmt"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

// CreateInstance 是非 js 平台上的桩，便于编辑器对本包做类型检查。
func CreateInstance(cfg *hal.InstanceConfig) (hal.Instance, error) {
	return nil, fmt.Errorf("wasmgpu: only available on GOOS=js")
}
