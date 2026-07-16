//go:build windows

package window

import (
	"syscall"
	"unsafe"
)

var (
	xinput               = syscall.NewLazyDLL("xinput1_4.dll")
	procXGetState        = xinput.NewProc("XInputGetState")
	procXGetCapabilities = xinput.NewProc("XInputGetCapabilities")
)

const (
	xinputSuccess              = 0
	xinputNotConnected         = 0x0048
	xinputGamepadA             = 0x1000
	xinputGamepadB             = 0x2000
	xinputGamepadX             = 0x4000
	xinputGamepadY             = 0x8000
	xinputGamepadLeftShoulder  = 0x0100
	xinputGamepadRightShoulder = 0x0200
	xinputGamepadBack          = 0x0020
	xinputGamepadStart         = 0x0010
	xinputGamepadLeftThumb     = 0x0040
	xinputGamepadRightThumb    = 0x0080
	xinputGamepadDpadUp        = 0x0001
	xinputGamepadDpadDown      = 0x0002
	xinputGamepadDpadLeft      = 0x0004
	xinputGamepadDpadRight     = 0x0008
)

type xinputGamepad struct {
	wButtons      uint16
	bLeftTrigger  uint8
	bRightTrigger uint8
	sThumbLX      int16
	sThumbLY      int16
	sThumbRX      int16
	sThumbRY      int16
}

type xinputState struct {
	dwPacketNumber uint32
	Gamepad        xinputGamepad
}

type xinputCaps struct {
	Type      uint8
	SubType   uint8
	Flags     uint16
	Gamepad   xinputGamepad
	Vibration struct {
		wLeftMotorSpeed  uint16
		wRightMotorSpeed uint16
	}
}

var xinputButtonMask = []uint16{
	xinputGamepadA, xinputGamepadB, xinputGamepadX, xinputGamepadY,
	xinputGamepadLeftShoulder, xinputGamepadRightShoulder,
	xinputGamepadBack, xinputGamepadStart,
	xinputGamepadLeftThumb, xinputGamepadRightThumb,
	xinputGamepadDpadUp, xinputGamepadDpadDown, xinputGamepadDpadLeft, xinputGamepadDpadRight,
}

func pollGamepads(this *Window) {
	if procXGetState == nil || procXGetState.Addr() == 0 {
		return
	}
	for i := 0; i < 4; i++ {
		var state xinputState
		r, _, _ := procXGetState.Call(uintptr(i), uintptr(unsafe.Pointer(&state)))
		if r == xinputNotConnected {
			if this.GamepadConnected(i) {
				this.applyGamepadConnect(i, "", false)
			}
			continue
		}
		if r != xinputSuccess {
			continue
		}
		name := "XInput Gamepad"
		if procXGetCapabilities != nil && procXGetCapabilities.Addr() != 0 {
			var caps xinputCaps
			if r2, _, _ := procXGetCapabilities.Call(uintptr(i), 0, uintptr(unsafe.Pointer(&caps))); r2 == xinputSuccess {
				name = "XInput Controller"
			}
		}
		if !this.GamepadConnected(i) {
			this.applyGamepadConnect(i, name, true)
		}
		gp := state.Gamepad
		for bi, mask := range xinputButtonMask {
			pressed := gp.wButtons&mask != 0
			this.applyGamepadButton(i, bi, pressed, boolToFloat(pressed))
		}
		this.applyGamepadAxis(i, 0, normAxis(gp.sThumbLX))
		this.applyGamepadAxis(i, 1, normAxis(-gp.sThumbLY))
		this.applyGamepadAxis(i, 2, normAxis(gp.sThumbRX))
		this.applyGamepadAxis(i, 3, normAxis(-gp.sThumbRY))
		this.applyGamepadAxis(i, 4, float64(gp.bLeftTrigger)/255)
		this.applyGamepadAxis(i, 5, float64(gp.bRightTrigger)/255)
	}
}

func normAxis(v int16) float64 {
	const dead = 7849 // XINPUT_GAMEPAD_LEFT_THUMB_DEADZONE
	f := float64(v)
	if f > dead {
		f -= dead
	} else if f < -dead {
		f += dead
	} else {
		return 0
	}
	return f / (32767 - dead)
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
