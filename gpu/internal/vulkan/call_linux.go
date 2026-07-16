//go:build linux && !android

package vulkan

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/liuqi0826/common/platform/dl"
)

func vkCall(fn uintptr, args ...uintptr) (uintptr, syscall.Errno) {
	r := dl.Call(fn, args...)
	return r, 0
}

func vkResult(r uintptr) error {
	if int32(r) == vkSuccess {
		return nil
	}
	return fmt.Errorf("vulkan: VkResult %d (0x%x)", int32(r), uint32(r))
}

func cstr(s string) (*byte, []byte) {
	b := append([]byte(s), 0)
	return &b[0], b
}

func goStringN(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func keep(xs ...any) {
	for _, x := range xs {
		runtime.KeepAlive(x)
	}
}

func ptr(p unsafe.Pointer) uintptr { return uintptr(p) }
