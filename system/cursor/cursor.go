// Package cursor 标准系统光标资源（应用到窗口见 system/window）。
package cursor

// Shape 标准系统光标形状。
type Shape int

const (
	Arrow Shape = iota
	IBeam
	Crosshair
	Hand
	HResize
	VResize
)

// Mode 光标显示模式（由 window.SetCursorMode 应用）。
type Mode int

const (
	Normal Mode = iota
	Hidden
	Disabled
)

// Cursor 标准或自定义光标资源。
type Cursor struct {
	handle uintptr
	shape  Shape
}

// CreateStandard 创建标准形状光标。
func CreateStandard(shape Shape) (*Cursor, error) {
	h, err := platformCreateStandard(shape)
	if err != nil {
		return nil, err
	}
	return &Cursor{handle: h, shape: shape}, nil
}

// Handle 平台句柄（供 window 绑定）。
func (this *Cursor) Handle() uintptr {
	if this == nil {
		return 0
	}
	return this.handle
}

// Shape 创建时的形状。
func (this *Cursor) Shape() Shape {
	if this == nil {
		return Arrow
	}
	return this.shape
}

// Destroy 释放光标资源（标准系统光标通常无需释放，调用安全）。
func (this *Cursor) Destroy() {
	if this == nil {
		return
	}
	platformDestroy(this.handle)
	this.handle = 0
}
