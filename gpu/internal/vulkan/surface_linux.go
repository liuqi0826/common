//go:build linux && !android

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	vkStructureTypeXlibSurfaceCreateInfoKHR = 1000004000
)

// VkXlibSurfaceCreateInfoKHR 布局（x64）。
type vkXlibSurfaceCreateInfoKHR struct {
	SType  uint32
	_      uint32
	PNext  uintptr
	Flags  uint32
	_      uint32
	Dpy    uintptr // Display*
	Window uintptr // Window（XID）
}

func (this *Instance) createXlibSurface(display, window uintptr) (uintptr, error) {
	if display == 0 || window == 0 {
		return 0, fmt.Errorf("vulkan: X11 surface requires Display and Window")
	}
	if this.createXlibSurfaceKHR == 0 {
		return 0, fmt.Errorf("vulkan: vkCreateXlibSurfaceKHR not loaded")
	}
	ci := vkXlibSurfaceCreateInfoKHR{
		SType:  vkStructureTypeXlibSurfaceCreateInfoKHR,
		Dpy:    display,
		Window: window,
	}
	var surf uintptr
	r, _ := vkCall(this.createXlibSurfaceKHR, this.handle, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&surf)))
	keep(ci)
	if err := vkResult(r); err != nil {
		return 0, fmt.Errorf("vkCreateXlibSurfaceKHR: %w", err)
	}
	if surf == 0 {
		return 0, fmt.Errorf("vulkan: null VkSurfaceKHR")
	}
	return surf, nil
}

func (this *Instance) createNativeSurface(desc *hal.SurfaceDescriptor) (uintptr, error) {
	return this.createXlibSurface(desc.Handle.Display, desc.Handle.Window)
}

func platformSurfaceExtensions() []string {
	return []string{"VK_KHR_surface", "VK_KHR_xlib_surface"}
}
