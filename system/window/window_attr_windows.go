//go:build windows

package window

import (
	"syscall"
	"unsafe"
)

var (
	procSetWindowTextW   = user32.NewProc("SetWindowTextW")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procAdjustWindowRect = user32.NewProc("AdjustWindowRect")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procFlashWindow      = user32.NewProc("FlashWindow")
	procBringWindowToTop = user32.NewProc("BringWindowToTop")
)

const (
	swHide     = 0
	swMinimize = 6
	swRestore  = 9
	swMaximize = 3
	swShowNA   = 8
	swpNoZOrder = 0x0004
	swpNoActivate = 0x0010
	swpShowWindow = 0x0040
)

func (this *winImpl) setTitle(title string) {
	p, _ := syscall.UTF16PtrFromString(title)
	procSetWindowTextW.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(p)))
}

func (this *winImpl) setSize(width, height int) {
	var wr rect
	procGetWindowRect.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&wr)))
	var cr rect
	cr.right = int32(width)
	cr.bottom = int32(height)
	style := uintptr(wsOverlappedWindow | wsVisible)
	procAdjustWindowRect.Call(uintptr(unsafe.Pointer(&cr)), style, 0)
	w := int(cr.right - cr.left)
	h := int(cr.bottom - cr.top)
	procSetWindowPos.Call(
		uintptr(this.hwnd), 0,
		uintptr(wr.left), uintptr(wr.top),
		uintptr(w), uintptr(h),
		swpNoZOrder|swpNoActivate|swpShowWindow,
	)
	this.width, this.height = width, height
}

func (this *winImpl) position() (x, y int) {
	var wr rect
	procGetWindowRect.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&wr)))
	return int(wr.left), int(wr.top)
}

func (this *winImpl) setPosition(x, y int) {
	var wr rect
	procGetWindowRect.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&wr)))
	w := int(wr.right - wr.left)
	h := int(wr.bottom - wr.top)
	procSetWindowPos.Call(
		uintptr(this.hwnd), 0,
		uintptr(x), uintptr(y),
		uintptr(w), uintptr(h),
		swpNoZOrder|swpNoActivate|swpShowWindow,
	)
}

func (this *winImpl) iconify() {
	procShowWindow.Call(uintptr(this.hwnd), swMinimize)
}

func (this *winImpl) restore() {
	procShowWindow.Call(uintptr(this.hwnd), swRestore)
}

func (this *winImpl) maximize() {
	procShowWindow.Call(uintptr(this.hwnd), swMaximize)
}

func (this *winImpl) show() {
	procShowWindow.Call(uintptr(this.hwnd), swShow)
}

func (this *winImpl) hide() {
	procShowWindow.Call(uintptr(this.hwnd), swHide)
}

func (this *winImpl) focusWindow() {
	procShowWindow.Call(uintptr(this.hwnd), swRestore)
	procBringWindowToTop.Call(uintptr(this.hwnd))
	procSetForegroundWindow.Call(uintptr(this.hwnd))
}

func (this *winImpl) requestAttention() {
	procFlashWindow.Call(uintptr(this.hwnd), 1)
}
