//go:build windows

package monitor

import (
	"syscall"
	"unsafe"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	procEnumDisplayMonitors  = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW      = user32.NewProc("GetMonitorInfoW")
	procEnumDisplaySettingsW = user32.NewProc("EnumDisplaySettingsW")
	shcore                   = syscall.NewLazyDLL("shcore.dll")
	procGetDpiForMonitor     = shcore.NewProc("GetDpiForMonitor")
)

const (
	monitorInfoPrimary  = 0x00000001
	enumCurrentSettings = 0xFFFFFFFF
	mdtEffectiveDPI     = 0
)

type rect struct{ left, top, right, bottom int32 }

type monitorInfoExW struct {
	cbSize    uint32
	rcMonitor rect
	rcWork    rect
	dwFlags   uint32
	szDevice  [32]uint16
}

type devModeW struct {
	dmDeviceName         [32]uint16
	dmSpecVersion        uint16
	dmDriverVersion      uint16
	dmSize               uint16
	dmDriverExtra        uint16
	dmFields             uint32
	dmPositionX          int32
	dmPositionY          int32
	dmDisplayOrientation uint32
	dmDisplayFixedOutput uint32
	dmColor              int16
	dmDuplex             int16
	dmYResolution        int16
	dmTTOption           int16
	dmCollate            int16
	dmFormName           [32]uint16
	dmLogPixels          uint16
	dmBitsPerPel         uint32
	dmPelsWidth          uint32
	dmPelsHeight         uint32
	dmDisplayFlags       uint32
	dmDisplayFrequency   uint32
	dmICMMethod          uint32
	dmICMIntent          uint32
	dmMediaType          uint32
	dmDitherType         uint32
	dmReserved1          uint32
	dmReserved2          uint32
	dmPanningWidth       uint32
	dmPanningHeight      uint32
}

func platformGetMonitors() []*Monitor {
	var out []*Monitor
	cb := syscall.NewCallback(func(hMonitor, hdc uintptr, prc uintptr, dwData uintptr) uintptr {
		var info monitorInfoExW
		info.cbSize = uint32(unsafe.Sizeof(info))
		r, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&info)))
		if r == 0 {
			return 1
		}
		name := syscall.UTF16ToString(info.szDevice[:])
		m := &Monitor{
			name:    name,
			x:       int(info.rcMonitor.left),
			y:       int(info.rcMonitor.top),
			workX:   int(info.rcWork.left),
			workY:   int(info.rcWork.top),
			workW:   int(info.rcWork.right - info.rcWork.left),
			workH:   int(info.rcWork.bottom - info.rcWork.top),
			primary: info.dwFlags&monitorInfoPrimary != 0,
			scaleX:  1,
			scaleY:  1,
		}
		m.mode.Width = int(info.rcMonitor.right - info.rcMonitor.left)
		m.mode.Height = int(info.rcMonitor.bottom - info.rcMonitor.top)

		var dm devModeW
		dm.dmSize = uint16(unsafe.Sizeof(dm))
		if r, _, _ := procEnumDisplaySettingsW.Call(
			uintptr(unsafe.Pointer(&info.szDevice[0])),
			uintptr(enumCurrentSettings),
			uintptr(unsafe.Pointer(&dm)),
		); r != 0 {
			if dm.dmPelsWidth > 0 {
				m.mode.Width = int(dm.dmPelsWidth)
			}
			if dm.dmPelsHeight > 0 {
				m.mode.Height = int(dm.dmPelsHeight)
			}
			m.mode.RefreshRate = int(dm.dmDisplayFrequency)
		}

		if procGetDpiForMonitor.Find() == nil {
			var dpiX, dpiY uint32
			if r, _, _ := procGetDpiForMonitor.Call(hMonitor, mdtEffectiveDPI,
				uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY))); r == 0 {
				m.scaleX = float64(dpiX) / 96
				m.scaleY = float64(dpiY) / 96
				if dpiX > 0 && m.mode.Width > 0 {
					m.widthMM = int(float64(m.mode.Width) * 25.4 / float64(dpiX))
					m.heightMM = int(float64(m.mode.Height) * 25.4 / float64(dpiY))
				}
			}
		}

		out = append(out, m)
		return 1
	})
	procEnumDisplayMonitors.Call(0, 0, cb, 0)
	return out
}
