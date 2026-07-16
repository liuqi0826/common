package window

import "github.com/liuqi0826/common/events"

func (this *Window) onKey(down, repeat bool, keyCode, scanCode int, mods Modifiers) {
	this.mu.Lock()
	this.mods = mods
	code, key := mapKey(keyCode)
	if down {
		this.keys[keyCode] = true
		if code != "" {
			this.codes[code] = true
		}
	} else {
		delete(this.keys, keyCode)
		if code != "" {
			delete(this.codes, code)
		}
	}
	typ := events.KEY_UP
	if down {
		if repeat {
			typ = events.KEY_REPEAT
		} else {
			typ = events.KEY_DOWN
		}
	}
	data := &events.KeyboardEventData{
		KeyCode:  keyCode,
		ScanCode: scanCode,
		Key:      key,
		Code:     code,
		Repeat:   repeat,
		AltKey:   mods.Alt,
		CtrlKey:  mods.Ctrl,
		ShiftKey: mods.Shift,
		MetaKey:  mods.Meta,
	}
	this.mu.Unlock()
	this.emit(typ, data)
}

func (this *Window) onChar(r rune) {
	if r == 0 {
		return
	}
	m := this.modsSnapshot()
	this.emit(events.TEXT_INPUT, &events.TextInputEventData{Text: string(r)})
	this.emit(events.CHAR_MODS, &events.CharModsEventData{
		CharCode: int(r),
		AltKey:   m.Alt,
		CtrlKey:  m.Ctrl,
		ShiftKey: m.Shift,
		MetaKey:  m.Meta,
	})
}

func (this *Window) modsSnapshot() Modifiers {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.mods
}

func (this *Window) onFocus(focused bool) {
	this.mu.Lock()
	this.focus = focused
	this.mu.Unlock()
	if this.manager != nil {
		this.manager.noteFocus(this, focused)
	}
	typ := events.FOCUS_OUT
	if focused {
		typ = events.FOCUS_IN
	}
	this.emit(typ, &events.WindowFocusEventData{Focused: focused})
}
