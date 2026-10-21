// Package window 提供跨平台操作系统窗口，并可为 GPU 表面生成描述符。
// 窗口本体嵌入 events.EventDispatcher，消息泵内直接派发输入事件。
// 多窗口由 Manager 登记：Window.Constructor + Manager.Attach / Focused / PollAll / Broadcast。
// 显示器 / 剪贴板 / 光标资源见 system/monitor、clipboard、cursor。
package window

import (
	"sync"

	"github.com/liuqi0826/common/events"
	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/cursor"
)

// Config 配置新窗口。
type Config struct {
	Title  string
	Width  int
	Height int
}

// Event 表示窗口生命周期事件（与 events 输入事件并列；由 PollEvents 返回）。
type Event interface{ event() }

// CloseEvent 在用户请求关闭窗口时发送。
type CloseEvent struct{}

func (CloseEvent) event() {}

// ResizeEvent 在窗口大小改变时发送。
type ResizeEvent struct {
	Width  int
	Height int
}

func (ResizeEvent) event() {}

// RedrawEvent 请求绘制一帧。
type RedrawEvent struct{}

func (RedrawEvent) event() {}

// Window 表示原生操作系统窗口；同时是输入事件源（AddEventListener）。
type Window struct {
	events.EventDispatcher

	impl    impl
	manager *Manager
	id      int
	title   string

	mu sync.Mutex

	keys        map[int]bool
	codes       map[string]bool
	mouseX      int
	mouseY      int
	buttons     int
	mods        Modifiers
	focus       bool
	shouldClose bool
	cursorMode  cursor.Mode
	touches     map[int]events.TouchPoint
	imeText     string
	pads        map[int]*padState
}

type padState struct {
	name      string
	connected bool
	buttons   [16]bool
	axes      [6]float64
}

func (this *Window) initFields(i impl) {
	this.impl = i
	this.keys = make(map[int]bool)
	this.codes = make(map[string]bool)
	this.touches = make(map[int]events.TouchPoint)
	this.pads = make(map[int]*padState)
	this.EventDispatcher.Constructor(this)
}

// Constructor 打开 OS 窗口并初始化输入状态（不自动登记到 Manager）。
func (this *Window) Constructor(cfg Config) error {
	if this == nil {
		return errString("window: nil Window")
	}
	cfg = normalizeConfig(cfg)
	i, err := newImpl(cfg)
	if err != nil {
		return err
	}
	this.initFields(i)
	this.title = cfg.Title
	i.attach(this)
	return nil
}

// ConstructorDetached 初始化无 OS 表面的窗口（Inject / 测试用）。
func (this *Window) ConstructorDetached() {
	if this == nil {
		return
	}
	this.initFields(nil)
	this.title = "detached"
}

// ID 返回在 Manager 中的登记编号（从 1 起）。
func (this *Window) ID() int {
	if this == nil {
		return 0
	}
	return this.id
}

// Title 创建时标题。
func (this *Window) Title() string {
	if this == nil {
		return ""
	}
	return this.title
}

// Manager 所属管理器（未登记则为 nil）。
func (this *Window) Manager() *Manager {
	if this == nil {
		return nil
	}
	return this.manager
}

// PollEvents 处理挂起的事件并将它们追加到 dst。
// 多窗口时建议用 Manager.PollAll，或对本进程每扇窗都调用。
// 若本帧含 CloseEvent，会自动 SetShouldClose(true)。
func (this *Window) PollEvents(dst []Event) []Event {
	if this == nil || this.impl == nil {
		return dst
	}
	out := this.impl.poll(dst)
	for _, e := range out {
		if _, ok := e.(CloseEvent); ok {
			this.SetShouldClose(true)
			break
		}
	}
	return out
}

// Size 返回客户区以像素计的尺寸。
func (this *Window) Size() (width, height int) {
	if this == nil || this.impl == nil {
		return 0, 0
	}
	return this.impl.size()
}

// Close 销毁窗口并从所属 Manager 注销。
func (this *Window) Close() error {
	if this == nil {
		return nil
	}
	if m := this.manager; m != nil {
		m.unregister(this)
	}
	if this.impl == nil {
		return nil
	}
	return this.impl.close()
}

// SurfaceDescriptor 返回此窗口的 WebGPU 表面描述符。
func (this *Window) SurfaceDescriptor() *webgpu.SurfaceDescriptor {
	if this == nil || this.impl == nil {
		return nil
	}
	return this.impl.surfaceDescriptor()
}

func (this *Window) emit(typ string, data any) {
	if this == nil {
		return
	}
	this.DispatchEvent(&events.Event{Type: typ, Data: data})
}

type impl interface {
	poll(dst []Event) []Event
	size() (int, int)
	close() error
	surfaceDescriptor() *webgpu.SurfaceDescriptor
	attach(w *Window)

	setTitle(title string)
	setSize(width, height int)
	position() (x, y int)
	setPosition(x, y int)
	iconify()
	restore()
	maximize()
	show()
	hide()
	focusWindow()
	requestAttention()
	setCursor(handle uintptr)
	setCursorMode(mode cursor.Mode)
	setIMEPosition(x, y, h int)
	setIMEEnabled(enabled bool)
}
