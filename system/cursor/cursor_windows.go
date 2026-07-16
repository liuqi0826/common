//go:build windows

package cursor

import (
	"fmt"
	"syscall"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procLoadCursorW = user32.NewProc("LoadCursorW")
)

const (
	idcArrow  = 32512
	idcIBeam  = 32513
	idcCross  = 32515
	idcSizeWE = 32644
	idcSizeNS = 32645
	idcHand   = 32649
)

func platformCreateStandard(shape Shape) (uintptr, error) {
	id := uintptr(idcArrow)
	switch shape {
	case IBeam:
		id = idcIBeam
	case Crosshair:
		id = idcCross
	case Hand:
		id = idcHand
	case HResize:
		id = idcSizeWE
	case VResize:
		id = idcSizeNS
	}
	h, _, err := procLoadCursorW.Call(0, id)
	if h == 0 {
		return 0, fmt.Errorf("cursor: LoadCursor: %w", err)
	}
	return h, nil
}

func platformDestroy(handle uintptr) {
	// 系统标准光标不 DestroyCursor。
}
