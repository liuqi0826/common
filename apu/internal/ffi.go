//go:build (linux || (darwin && !ios) || freebsd || openbsd || netbsd || dragonfly || android) && (amd64 || arm64)

package internal

// C ABI 调用（SysV AMD64 / ARM64）。无 CGO，仅使用 Go 汇编跳板。
func call0(fn uintptr) uintptr
func call1(fn, a1 uintptr) uintptr
func call2(fn, a1, a2 uintptr) uintptr
func call3(fn, a1, a2, a3 uintptr) uintptr
func call4(fn, a1, a2, a3, a4 uintptr) uintptr
func call5(fn, a1, a2, a3, a4, a5 uintptr) uintptr
func call6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr
func call7(fn, a1, a2, a3, a4, a5, a6, a7 uintptr) uintptr
