package window

import "github.com/liuqi0826/common/events"

func (this *Window) applyGamepadConnect(index int, name string, connected bool) {
	this.mu.Lock()
	p := this.pads[index]
	if p == nil {
		p = &padState{}
		this.pads[index] = p
	}
	p.name = name
	p.connected = connected
	if !connected {
		p.buttons = [16]bool{}
		p.axes = [6]float64{}
	}
	this.mu.Unlock()
	typ := events.GAMEPAD_DISCONNECTED
	if connected {
		typ = events.GAMEPAD_CONNECTED
	}
	this.emit(typ, &events.GamepadEventData{
		Index:     index,
		Name:      name,
		Connected: connected,
	})
}

func (this *Window) applyGamepadButton(index, button int, pressed bool, value float64) {
	this.mu.Lock()
	p := this.pads[index]
	if p == nil {
		p = &padState{connected: true, name: "gamepad"}
		this.pads[index] = p
	}
	if button >= 0 && button < len(p.buttons) {
		p.buttons[button] = pressed
	}
	name := p.name
	this.mu.Unlock()
	this.emit(events.GAMEPAD_BUTTON, &events.GamepadEventData{
		Index:     index,
		Name:      name,
		Button:    button,
		Value:     value,
		Pressed:   pressed,
		Connected: true,
	})
}

func (this *Window) applyGamepadAxis(index, axis int, value float64) {
	this.mu.Lock()
	p := this.pads[index]
	if p == nil {
		p = &padState{connected: true, name: "gamepad"}
		this.pads[index] = p
	}
	if axis >= 0 && axis < len(p.axes) {
		p.axes[axis] = value
	}
	name := p.name
	this.mu.Unlock()
	this.emit(events.GAMEPAD_AXIS, &events.GamepadEventData{
		Index:     index,
		Name:      name,
		Axis:      axis,
		Value:     value,
		Connected: true,
	})
}

// PollGamepads 轮询系统手柄并派发连接/按钮/轴变化（平台相关）。
func (this *Window) PollGamepads() {
	if this == nil {
		return
	}
	pollGamepads(this)
}
