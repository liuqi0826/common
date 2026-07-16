//go:build windows && !amd64

package d3d12

import "unsafe"

func listClearDepthStencilView(list unsafe.Pointer, dsv d3d12CPUDescriptorHandle, depth float32, stencil uint8, clearDepth, clearStencil bool) {
	_ = list
	_ = dsv
	_ = depth
	_ = stencil
	_ = clearDepth
	_ = clearStencil
}
