package window

// ShouldClose 是否应在下一帧退出主循环（对齐 glfwWindowShouldClose）。
func (this *Window) ShouldClose() bool {
	if this == nil {
		return true
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.shouldClose
}

// SetShouldClose 设置关闭标志。
func (this *Window) SetShouldClose(v bool) {
	if this == nil {
		return
	}
	this.mu.Lock()
	this.shouldClose = v
	this.mu.Unlock()
}

// SetTitle 设置窗口标题。
func (this *Window) SetTitle(title string) {
	if this == nil {
		return
	}
	this.title = title
	if this.impl != nil {
		this.impl.setTitle(title)
	}
}

// SetSize 设置客户区尺寸（像素）。
func (this *Window) SetSize(width, height int) {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.setSize(width, height)
}

// Position 窗口左上角屏幕坐标。
func (this *Window) Position() (x, y int) {
	if this == nil || this.impl == nil {
		return 0, 0
	}
	return this.impl.position()
}

// SetPosition 设置窗口左上角屏幕坐标。
func (this *Window) SetPosition(x, y int) {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.setPosition(x, y)
}

// Iconify 最小化。
func (this *Window) Iconify() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.iconify()
}

// Restore 从最小化/最大化恢复。
func (this *Window) Restore() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.restore()
}

// Maximize 最大化。
func (this *Window) Maximize() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.maximize()
}

// Show 显示窗口。
func (this *Window) Show() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.show()
}

// Hide 隐藏窗口。
func (this *Window) Hide() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.hide()
}

// Focus 将键盘焦点置于本窗口。
func (this *Window) Focus() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.focusWindow()
}

// RequestAttention 请求用户注意（任务栏闪烁等）。
func (this *Window) RequestAttention() {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.requestAttention()
}

// FramebufferSize 帧缓冲尺寸；当前与客户区一致。
func (this *Window) FramebufferSize() (width, height int) {
	return this.Size()
}

// GetKey 对齐 glfwGetKey；keyCode 为平台虚拟键。
func (this *Window) GetKey(keyCode int) bool {
	return this.KeyDown(keyCode)
}

// GetMouseButton 对齐 glfwGetMouseButton（0=左 1=中 2=右）。
func (this *Window) GetMouseButton(button int) bool {
	return this.MouseDown(button)
}

// GetCursorPos 对齐 glfwGetCursorPos。
func (this *Window) GetCursorPos() (x, y int) {
	return this.MousePos()
}


// SetIMEPosition 设置 IME 组合窗 / 候选窗锚点（窗口客户区像素，原点左上）。
// x,y 为光标左上角；h 为行高（候选窗通常落在光标下方）。h<=0 时按默认行高。
// 非 Windows 平台为空操作。失焦时可传 (0,0,0) 复位。
func (this *Window) SetIMEPosition(x, y, h int) {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.setIMEPosition(x, y, h)
}

// SetIMEEnabled 启用或禁用本窗口的系统 IME（中文等输入法）。
// 可编辑 TextField 获焦时应传 true，确保可以切换到中文输入法并组字。
func (this *Window) SetIMEEnabled(enabled bool) {
	if this == nil || this.impl == nil {
		return
	}
	this.impl.setIMEEnabled(enabled)
}
