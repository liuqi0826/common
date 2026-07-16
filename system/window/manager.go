package window

import (
	"sync"

	"github.com/liuqi0826/common/events"
)

// Manager 登记已打开窗口，维护焦点，并提供跨窗口派发 / 统一轮询。
type Manager struct {
	*events.EventDispatcher

	mu      sync.Mutex
	list    []*Window
	byID    map[int]*Window
	focused *Window
	nextID  int
}

// CreateManager 创建独立窗口管理器（一般使用包级 DefaultManager / CreateWindow）。
func CreateManager() *Manager {
	m := &Manager{
		byID: make(map[int]*Window),
	}
	m.EventDispatcher = events.CreateEventDispatcher(m)
	return m
}

var defaultManager = CreateManager()

// DefaultManager 返回包级默认管理器。
func DefaultManager() *Manager {
	return defaultManager
}

// CreateWindow 在默认管理器上创建 OS 窗口并登记。
func CreateWindow(cfg Config) (*Window, error) {
	return defaultManager.CreateWindow(cfg)
}

// CreateDetached 在默认管理器上创建无 OS 表面的窗口（Inject / 测试）并登记。
func CreateDetached() *Window {
	return defaultManager.CreateDetached()
}

// CreateWindow 创建窗口，attach 输入，并登记到本管理器。
func (this *Manager) CreateWindow(cfg Config) (*Window, error) {
	if this == nil {
		return nil, errNilManager
	}
	cfg = normalizeConfig(cfg)
	i, err := newImpl(cfg)
	if err != nil {
		return nil, err
	}
	w := newWindow(i)
	i.attach(w)
	this.register(w, cfg.Title)
	return w, nil
}

// CreateDetached 创建仅事件/Inject 的窗口并登记。
func (this *Manager) CreateDetached() *Window {
	if this == nil {
		return nil
	}
	w := newWindow(nil)
	this.register(w, "detached")
	return w
}

var errNilManager = errString("window: nil Manager")

type errString string

func (e errString) Error() string { return string(e) }

func normalizeConfig(cfg Config) Config {
	if cfg.Width <= 0 {
		cfg.Width = 800
	}
	if cfg.Height <= 0 {
		cfg.Height = 600
	}
	if cfg.Title == "" {
		cfg.Title = "gpu"
	}
	return cfg
}

func (this *Manager) register(w *Window, title string) {
	if this == nil || w == nil {
		return
	}
	this.mu.Lock()
	this.nextID++
	id := this.nextID
	w.id = id
	w.title = title
	w.manager = this
	this.list = append(this.list, w)
	this.byID[id] = w
	this.mu.Unlock()
}

func (this *Manager) unregister(w *Window) {
	if this == nil || w == nil {
		return
	}
	this.mu.Lock()
	id := w.id
	for i, x := range this.list {
		if x == w {
			this.list = append(this.list[:i], this.list[i+1:]...)
			break
		}
	}
	delete(this.byID, id)
	if this.focused == w {
		this.focused = nil
	}
	w.manager = nil
	this.mu.Unlock()

	ev := events.CreateEvent(events.WINDOW_CLOSE_REQUEST, &events.WindowEventData{
		WindowTitle: w.title,
	})
	ev.Target = w
	this.DispatchEvent(ev)
}

func (this *Manager) noteFocus(w *Window, focused bool) {
	if this == nil || w == nil {
		return
	}
	this.mu.Lock()
	if focused {
		this.focused = w
	} else if this.focused == w {
		this.focused = nil
	}
	this.mu.Unlock()

	typ := events.WINDOW_BLUR
	if focused {
		typ = events.WINDOW_FOCUS
	}
	ev := events.CreateEvent(typ, &events.WindowFocusEventData{Focused: focused})
	ev.Target = w
	this.DispatchEvent(ev)
}

// Focused 返回当前键盘焦点窗口（无则 nil）。
func (this *Manager) Focused() *Window {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.focused
}

// Windows 返回已登记窗口快照（顺序为创建序）。
func (this *Manager) Windows() []*Window {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	out := make([]*Window, len(this.list))
	copy(out, this.list)
	return out
}

// Len 已登记窗口数量。
func (this *Manager) Len() int {
	if this == nil {
		return 0
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return len(this.list)
}

// WindowByID 按登记 ID 查找。
func (this *Manager) WindowByID(id int) *Window {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.byID[id]
}

// PollAll 抽取所有已登记 OS 窗口的消息（多窗口主循环应每帧调用）。
// 输入事件在泵内直接派发到各 Window；返回值汇总各窗本帧生命周期事件。
func (this *Manager) PollAll() map[*Window][]Event {
	wins := this.Windows()
	out := make(map[*Window][]Event, len(wins))
	for _, w := range wins {
		if w == nil || w.impl == nil {
			continue
		}
		out[w] = w.PollEvents(nil)
	}
	return out
}

// Broadcast 向所有已登记窗口派发同一类型事件。
func (this *Manager) Broadcast(typ string, data any) {
	for _, w := range this.Windows() {
		if w == nil {
			continue
		}
		w.emit(typ, data)
	}
}

// DispatchToFocused 向焦点窗口派发；无焦点则忽略。
func (this *Manager) DispatchToFocused(typ string, data any) {
	f := this.Focused()
	if f == nil {
		return
	}
	f.emit(typ, data)
}

// PollGamepads 在焦点窗口上轮询手柄；无焦点则选第一扇已登记窗。
func (this *Manager) PollGamepads() {
	f := this.Focused()
	if f == nil {
		wins := this.Windows()
		if len(wins) == 0 {
			return
		}
		f = wins[0]
	}
	f.PollGamepads()
}

// —— 包级便捷 ——

// Focused 默认管理器当前焦点窗口。
func Focused() *Window { return defaultManager.Focused() }

// Windows 默认管理器窗口列表。
func Windows() []*Window { return defaultManager.Windows() }

// PollAll 默认管理器统一轮询。
func PollAll() map[*Window][]Event { return defaultManager.PollAll() }
