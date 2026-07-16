//go:build darwin && (amd64 || arm64)

package dl

func ccall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr
func ccall9(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr

// Call 调用 C ABI 函数指针（dlsym / trampoline）。
func Call(fn uintptr, args ...uintptr) uintptr {
	var a [9]uintptr
	copy(a[:], args)
	if len(args) <= 6 {
		return ccall6(fn, a[0], a[1], a[2], a[3], a[4], a[5])
	}
	if len(args) <= 9 {
		return ccall9(fn, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8])
	}
	panic("dl.Call: too many arguments")
}
