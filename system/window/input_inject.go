package window

// InjectKey 注入键盘事件（测试 / 仿真）。
func (this *Window) InjectKey(down, repeat bool, keyCode, scanCode int, mods Modifiers) {
	this.onKey(down, repeat, keyCode, scanCode, mods)
}

// InjectChar 注入已提交字符。
func (this *Window) InjectChar(r rune) {
	this.onChar(r)
}

// InjectMouseButton 注入鼠标按键。
func (this *Window) InjectMouseButton(button int, down bool, x, y int, mods Modifiers) {
	this.onMouseButton(button, down, x, y, mods)
}

// InjectMouseMove 注入鼠标移动。
func (this *Window) InjectMouseMove(x, y int, mods Modifiers) {
	this.onMouseMove(x, y, mods)
}

// InjectMouseWheel 注入滚轮。
func (this *Window) InjectMouseWheel(dx, dy float64, x, y int, mods Modifiers) {
	this.onMouseWheel(dx, dy, x, y, mods)
}

// InjectTouches 注入触控。
func (this *Window) InjectTouches(action TouchAction, touches, changed []RawTouch, mods Modifiers) {
	this.onTouches(action, touches, changed, mods)
}

// InjectIME 注入 IME 组合。
func (this *Window) InjectIME(action IMEAction, text string, start, end int) {
	this.onIME(action, text, start, end)
}

// InjectFocus 注入焦点。
func (this *Window) InjectFocus(focused bool) {
	this.onFocus(focused)
}

// InjectCursorEnter 注入光标进入/离开。
func (this *Window) InjectCursorEnter(entered bool) {
	this.onCursorEnter(entered)
}

// InjectGamepadConnect 注入手柄连接状态。
func (this *Window) InjectGamepadConnect(index int, name string, connected bool) {
	this.applyGamepadConnect(index, name, connected)
}

// InjectGamepadButton 注入手柄按钮。
func (this *Window) InjectGamepadButton(index, button int, pressed bool, value float64) {
	this.applyGamepadButton(index, button, pressed, value)
}

// InjectGamepadAxis 注入手柄轴。
func (this *Window) InjectGamepadAxis(index, axis int, value float64) {
	this.applyGamepadAxis(index, axis, value)
}
