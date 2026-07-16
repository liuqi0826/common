//go:build darwin && amd64

package metal

import (
	"runtime"
	"unsafe"
)

func msgSendDrawableSize(msgSend, recv, sel uintptr, w, h float64)

// 在 amd64 上，MTLClearColor（32 字节）通过第 3 个通用寄存器以指针传递。
func msgSendClearColor(msgSend, recv, sel uintptr, r, g, b, a float64) {
	c := [4]float64{r, g, b, a}
	callMsg(msgSend, recv, sel, uintptr(unsafe.Pointer(&c[0])))
	runtime.KeepAlive(c)
}
