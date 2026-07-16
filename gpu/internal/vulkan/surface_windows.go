//go:build windows

package vulkan

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	vkStructureTypeWin32SurfaceCreateInfoKHR = 1000009000
)

type vkWin32SurfaceCreateInfoKHR struct {
	SType     uint32
	_         uint32
	PNext     uintptr
	Flags     uint32
	_         uint32
	Hinstance uintptr
	Hwnd      uintptr
}

func (this *Instance) createWin32Surface(hwnd uintptr) (uintptr, error) {
	if hwnd == 0 {
		return 0, fmt.Errorf("vulkan: nil HWND")
	}
	hinst, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	ci := vkWin32SurfaceCreateInfoKHR{
		SType:     vkStructureTypeWin32SurfaceCreateInfoKHR,
		Hinstance: hinst,
		Hwnd:      hwnd,
	}
	var surf uintptr
	r, _ := vkCall(this.createWin32SurfaceKHR, this.handle, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&surf)))
	keep(ci)
	if err := vkResult(r); err != nil {
		return 0, fmt.Errorf("vkCreateWin32SurfaceKHR: %w", err)
	}
	if surf == 0 {
		return 0, fmt.Errorf("vulkan: null VkSurfaceKHR")
	}
	return surf, nil
}

func (this *Instance) createNativeSurface(desc *hal.SurfaceDescriptor) (uintptr, error) {
	return this.createWin32Surface(desc.Handle.HWND)
}

func platformSurfaceExtensions() []string {
	return []string{"VK_KHR_surface", "VK_KHR_win32_surface"}
}
