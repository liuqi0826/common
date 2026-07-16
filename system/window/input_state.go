package window

import "github.com/liuqi0826/common/events"

// KeyDown 虚拟键是否按下。
func (this *Window) KeyDown(keyCode int) bool {
	if this == nil {
		return false
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.keys[keyCode]
}

// CodeDown DOM KeyboardEvent.code 是否按下。
func (this *Window) CodeDown(code string) bool {
	if this == nil || code == "" {
		return false
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.codes[code]
}

// MousePos 当前鼠标客户区坐标。
func (this *Window) MousePos() (x, y int) {
	if this == nil {
		return 0, 0
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.mouseX, this.mouseY
}

// MouseDown 鼠标按键是否按下（0=左 1=中 2=右）。
func (this *Window) MouseDown(button int) bool {
	if this == nil || button < 0 || button > 2 {
		return false
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.buttons&(1<<button) != 0
}

// Focused 窗口是否拥有键盘焦点。
func (this *Window) Focused() bool {
	if this == nil {
		return false
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.focus
}

// Touches 返回当前接触点快照。
func (this *Window) Touches() []events.TouchPoint {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	out := make([]events.TouchPoint, 0, len(this.touches))
	for _, p := range this.touches {
		out = append(out, p)
	}
	return out
}

// IMEText 当前组合串（未提交）。
func (this *Window) IMEText() string {
	if this == nil {
		return ""
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.imeText
}

// GamepadConnected 手柄槽是否连接。
func (this *Window) GamepadConnected(index int) bool {
	if this == nil {
		return false
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	p := this.pads[index]
	return p != nil && p.connected
}
