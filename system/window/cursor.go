package window

import "github.com/liuqi0826/common/system/cursor"

// SetCursor 设置窗口光标；c 为 nil 时恢复默认箭头。
func (this *Window) SetCursor(c *cursor.Cursor) {
	if this == nil || this.impl == nil {
		return
	}
	var h uintptr
	if c != nil {
		h = c.Handle()
	}
	this.impl.setCursor(h)
}

// SetCursorMode 设置光标模式。
func (this *Window) SetCursorMode(mode cursor.Mode) {
	if this == nil {
		return
	}
	this.mu.Lock()
	this.cursorMode = mode
	this.mu.Unlock()
	if this.impl != nil {
		this.impl.setCursorMode(mode)
	}
}

// CursorMode 当前光标模式。
func (this *Window) CursorMode() cursor.Mode {
	if this == nil {
		return cursor.Normal
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.cursorMode
}
