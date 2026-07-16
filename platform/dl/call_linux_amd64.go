//go:build linux && !android && amd64

package dl

// ccall6 以最多 6 个整数/指针参数调用 C 函数（System V AMD64 ABI）。
func ccall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr

// ccall9 以最多 9 个整数/指针参数调用 C 函数。
func ccall9(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr

// Call 调用经 dlsym/dlopen 加载的 C ABI 函数指针。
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
