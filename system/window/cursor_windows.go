//go:build windows

package window

import (
	"unsafe"

	"github.com/liuqi0826/common/system/cursor"
)

var (
	procSetCursor        = user32.NewProc("SetCursor")
	procShowCursor       = user32.NewProc("ShowCursor")
	procClipCursor       = user32.NewProc("ClipCursor")
	procClientToScreen   = user32.NewProc("ClientToScreen")
	procSetClassLongPtrW = user32.NewProc("SetClassLongPtrW")
)

// GCLP_HCURSOR = -12，以 uintptr 位模式传递。
var gclpHCursor = ^uintptr(11)

func (this *winImpl) setCursor(handle uintptr) {
	if handle == 0 {
		handle, _, _ = procLoadCursorW.Call(0, uintptr(idcArrow))
	}
	this.cursorHandle = handle
	procSetClassLongPtrW.Call(uintptr(this.hwnd), gclpHCursor, handle)
	procSetCursor.Call(handle)
}

func (this *winImpl) setCursorMode(mode cursor.Mode) {
	this.cursorMode = mode
	switch mode {
	case cursor.Hidden, cursor.Disabled:
		for {
			r, _, _ := procShowCursor.Call(0)
			if int32(r) < 0 {
				break
			}
		}
	default:
		for {
			r, _, _ := procShowCursor.Call(1)
			if int32(r) >= 0 {
				break
			}
		}
		procClipCursor.Call(0)
	}
	if mode == cursor.Disabled {
		var rc rect
		procGetClientRect.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&rc)))
		ptTL := point{x: rc.left, y: rc.top}
		ptBR := point{x: rc.right, y: rc.bottom}
		procClientToScreen.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&ptTL)))
		procClientToScreen.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&ptBR)))
		clip := rect{left: ptTL.x, top: ptTL.y, right: ptBR.x, bottom: ptBR.y}
		procClipCursor.Call(uintptr(unsafe.Pointer(&clip)))
	}
}
