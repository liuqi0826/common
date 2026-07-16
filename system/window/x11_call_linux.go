//go:build linux && !android

package window

import "github.com/liuqi0826/common/platform/dl"

func call1(fn, a0 uintptr) uintptr {
	return dl.Call(fn, a0)
}
func call2(fn, a0, a1 uintptr) uintptr {
	return dl.Call(fn, a0, a1)
}
func call3(fn, a0, a1, a2 uintptr) uintptr {
	return dl.Call(fn, a0, a1, a2)
}
func call4(fn, a0, a1, a2, a3 uintptr) uintptr {
	return dl.Call(fn, a0, a1, a2, a3)
}
func call9(fn, a0, a1, a2, a3, a4, a5, a6, a7, a8 uintptr) uintptr {
	return dl.Call(fn, a0, a1, a2, a3, a4, a5, a6, a7, a8)
}
