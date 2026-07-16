//go:build windows && amd64

package d3d12

import (
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

func listClearDepthStencilView(list unsafe.Pointer, dsv d3d12CPUDescriptorHandle, depth float32, stencil uint8, clearDepth, clearStencil bool) {
	flags := uint32(0)
	if clearDepth {
		flags |= d3d12ClearFlagDepth
	}
	if clearStencil {
		flags |= d3d12ClearFlagStencil
	}
	if flags == 0 {
		return
	}
	fn := slot(list, idxListClearDepthStencilView)
	// SyscallN 在系统栈上调用；Depth 浮点位放入 R9（与 XMM3 配对槽位）。
	_, _, _ = syscall.SyscallN(fn,
		uintptr(list),
		dsv.Ptr,
		uintptr(flags),
		uintptr(math.Float32bits(depth)),
		uintptr(stencil),
		0, // 矩形数量 NumRects
		0, // 矩形指针 pRects
	)
	runtime.KeepAlive(list)
	runtime.KeepAlive(dsv)
}
