//go:build windows

package vulkan

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

func vkCall(fn uintptr, args ...uintptr) (uintptr, syscall.Errno) {
	r1, _, e := syscall.SyscallN(fn, args...)
	return r1, e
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
