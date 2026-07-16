package window

import "github.com/liuqi0826/common/events"

const mousePointerID = 1

func (this *Window) onMouseButton(button int, down bool, x, y int, mods Modifiers) {
	this.mu.Lock()
	this.mods = mods
	this.mouseX, this.mouseY = x, y
	if button >= 0 && button <= 2 {
		if down {
			this.buttons |= 1 << button
		} else {
			this.buttons &^= 1 << button
		}
	}
	typ := events.MOUSE_UP
	ptrTyp := events.POINTER_UP
	if down {
		typ = events.MOUSE_DOWN
		ptrTyp = events.POINTER_DOWN
	}
	mouse := this.mouseData(button, 0, 0, mods)
	ptr := this.pointerData(mousePointerID, events.PointerKindMouse, x, y, 0, 0, button, true, mods)
	this.mu.Unlock()
	this.emit(typ, mouse)
	this.emit(ptrTyp, ptr)
}

func (this *Window) onMouseMove(x, y int, mods Modifiers) {
	this.mu.Lock()
	dx, dy := x-this.mouseX, y-this.mouseY
	this.mods = mods
	this.mouseX, this.mouseY = x, y
	mouse := this.mouseData(-1, dx, dy, mods)
	ptr := this.pointerData(mousePointerID, events.PointerKindMouse, x, y, dx, dy, -1, true, mods)
	this.mu.Unlock()
	this.emit(events.MOUSE_MOVE, mouse)
	this.emit(events.POINTER_MOVE, ptr)
}

func (this *Window) onMouseWheel(deltaX, deltaY float64, x, y int, mods Modifiers) {
	this.mu.Lock()
	this.mods = mods
	this.mouseX, this.mouseY = x, y
	data := this.mouseData(-1, 0, 0, mods)
	data.DeltaX = deltaX
	data.DeltaY = deltaY
	data.Delta = int(deltaY)
	this.mu.Unlock()
	this.emit(events.MOUSE_WHEEL, data)
}

func (this *Window) onCursorEnter(entered bool) {
	this.mu.Lock()
	typ := events.CURSOR_LEAVE
	ptrTyp := events.POINTER_LEAVE
	if entered {
		typ = events.CURSOR_ENTER
		ptrTyp = events.POINTER_ENTER
	}
	ptr := this.pointerData(mousePointerID, events.PointerKindMouse, this.mouseX, this.mouseY, 0, 0, -1, true, this.mods)
	this.mu.Unlock()
	this.emit(typ, &events.CursorEnterEventData{Entered: entered})
	this.emit(ptrTyp, ptr)
}

func (this *Window) onTouches(action TouchAction, touches, changed []RawTouch, mods Modifiers) {
	this.mu.Lock()
	this.mods = mods
	switch action {
	case TouchStart, TouchMove:
		for _, t := range touches {
			this.touches[t.ID] = events.TouchPoint{ID: t.ID, X: t.X, Y: t.Y, Force: t.Force}
		}
	case TouchEnd, TouchCancel:
		for _, t := range changed {
			delete(this.touches, t.ID)
		}
	}
	all := make([]events.TouchPoint, 0, len(this.touches))
	for _, p := range this.touches {
		all = append(all, p)
	}
	chg := make([]events.TouchPoint, 0, len(changed))
	for _, t := range changed {
		chg = append(chg, events.TouchPoint{ID: t.ID, X: t.X, Y: t.Y, Force: t.Force})
	}
	touchData := &events.TouchEventData{
		Touches:        all,
		ChangedTouches: chg,
		AltKey:         mods.Alt,
		CtrlKey:        mods.Ctrl,
		ShiftKey:       mods.Shift,
		MetaKey:        mods.Meta,
	}
	var touchTyp, ptrTyp string
	switch action {
	case TouchStart:
		touchTyp, ptrTyp = events.TOUCH_START, events.POINTER_DOWN
	case TouchMove:
		touchTyp, ptrTyp = events.TOUCH_MOVE, events.POINTER_MOVE
	case TouchEnd:
		touchTyp, ptrTyp = events.TOUCH_END, events.POINTER_UP
	default:
		touchTyp, ptrTyp = events.TOUCH_CANCEL, events.POINTER_CANCEL
	}
	ptrEvents := make([]*events.PointerEventData, 0, len(changed))
	for _, t := range changed {
		ptrEvents = append(ptrEvents, this.pointerData(t.ID+100, events.PointerKindTouch, t.X, t.Y, 0, 0, 0, true, mods))
	}
	this.mu.Unlock()

	this.emit(touchTyp, touchData)
	for _, p := range ptrEvents {
		this.emit(ptrTyp, p)
	}
}

func (this *Window) mouseData(button, movX, movY int, mods Modifiers) *events.MouseEventData {
	return &events.MouseEventData{
		X:                this.mouseX,
		Y:                this.mouseY,
		MovementX:        movX,
		MovementY:        movY,
		StageX:           this.mouseX,
		StageY:           this.mouseY,
		Button:           button,
		Buttons:          this.buttons,
		AltKey:           mods.Alt,
		CtrlKey:          mods.Ctrl,
		ShiftKey:         mods.Shift,
		MetaKey:          mods.Meta,
		LeftButtonDown:   this.buttons&1 != 0,
		MiddleButtonDown: this.buttons&2 != 0,
		RightButtonDown:  this.buttons&4 != 0,
	}
}

func (this *Window) pointerData(id int, kind events.PointerKind, x, y, movX, movY, button int, primary bool, mods Modifiers) *events.PointerEventData {
	return &events.PointerEventData{
		PointerID: id,
		Kind:      kind,
		X:         x,
		Y:         y,
		MovementX: movX,
		MovementY: movY,
		StageX:    x,
		StageY:    y,
		Pressure:  1,
		Button:    button,
		Buttons:   this.buttons,
		AltKey:    mods.Alt,
		CtrlKey:   mods.Ctrl,
		ShiftKey:  mods.Shift,
		MetaKey:   mods.Meta,
		IsPrimary: primary,
	}
}
