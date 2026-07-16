package window

// mapKey 将平台虚拟键码映射为 KeyboardEventData.Code / Key（偏 DOM KeyboardEvent.code）。
func mapKey(keyCode int) (code, key string) {
	switch keyCode {
	case 0x08:
		return "Backspace", "Backspace"
	case 0x09:
		return "Tab", "Tab"
	case 0x0D:
		return "Enter", "Enter"
	case 0x10:
		return "ShiftLeft", "Shift"
	case 0x11:
		return "ControlLeft", "Control"
	case 0x12:
		return "AltLeft", "Alt"
	case 0x1B:
		return "Escape", "Escape"
	case 0x20:
		return "Space", " "
	case 0x25:
		return "ArrowLeft", "ArrowLeft"
	case 0x26:
		return "ArrowUp", "ArrowUp"
	case 0x27:
		return "ArrowRight", "ArrowRight"
	case 0x28:
		return "ArrowDown", "ArrowDown"
	case 0x2E:
		return "Delete", "Delete"
	case 0x5B, 0x5C: // Win / Meta
		return "MetaLeft", "Meta"
	}
	if keyCode >= 0x30 && keyCode <= 0x39 {
		ch := byte(keyCode)
		return "Digit" + string(ch), string(ch)
	}
	if keyCode >= 0x41 && keyCode <= 0x5A {
		ch := byte(keyCode)
		return "Key" + string(ch), string(ch + 32) // 小写 key
	}
	if keyCode >= 0x70 && keyCode <= 0x7B { // F1-F12
		n := keyCode - 0x70 + 1
		s := "F"
		if n >= 10 {
			s += string(rune('0'+n/10)) + string(rune('0'+n%10))
		} else {
			s += string(rune('0' + n))
		}
		return s, s
	}
	return "", ""
}
