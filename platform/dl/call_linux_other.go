//go:build linux && !android && !amd64

package dl

import "fmt"

// Call 在非 amd64 Linux 上为桩实现（arm64 trampoline 尚未提供）。
func Call(fn uintptr, args ...uintptr) uintptr {
	panic(fmt.Sprintf("dl.Call: unsupported GOARCH (need amd64 ccall trampoline)"))
}
