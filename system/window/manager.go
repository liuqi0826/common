package window

import (
	"sync"

	"github.com/liuqi0826/common/events"
)

// Manager 登记已打开窗口，维护焦点，并提供跨窗口派发 / 统一轮询。
type Manager struct {
	events.EventDispatcher

	mu      sync.Mutex
	list    []*Window
	byID    map[int]*Window
	focused *Window
	nextID  int
}

// Constructor 初始化窗口管理器。
func (this *Manager) Constructor() {
	this.byID = make(map[int]*Window)
	this.EventDispatcher.Constructor(this)
}

var defaultManager = func() *Manager {
	m := &Manager{}
	m.Constructor()
	return m
}()

// DefaultManager 返回包级默认管理器。
func DefaultManager() *Manager {
	return defaultManager
}

// Attach 将已构造的窗口登记到本管理器。
func (this *Manager) Attach(w *Window) {
	if this == nil || w == nil {
		return
	}
	title := w.title
	if title == "" {
		title = "gpu"
	}
	this.register(w, title)
}

// Register 将窗口登记到本管理器并设置标题。
func (this *Manager) Register(w *Window, title string) {
	this.register(w, title)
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

	ev := &events.Event{Type: events.WINDOW_CLOSE_REQUEST, Data: &events.WindowEventData{
		WindowTitle: w.title,
	}}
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
	ev := &events.Event{Type: typ, Data: &events.WindowFocusEventData{Focused: focused}}
	ev.Target = w
	this.DispatchEvent(ev)
}

// Focused 返回当前焦点窗口，可能为 nil。
func (this *Manager) Focused() *Window {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.focused
}

// Windows 返回已登记窗口快照。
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

// Len 返回已登记窗口数。
func (this *Manager) Len() int {
	if this == nil {
		return 0
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return len(this.list)
}

// WindowByID 按 ID 查找。
func (this *Manager) WindowByID(id int) *Window {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.byID[id]
}

// PollAll 轮询所有带 OS 表面的窗口事件。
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

// Broadcast 向所有已登记窗口派发事件。
func (this *Manager) Broadcast(typ string, data any) {
	for _, w := range this.Windows() {
		if w == nil {
			continue
		}
		w.emit(typ, data)
	}
}

// DispatchToFocused 仅向焦点窗口派发。
func (this *Manager) DispatchToFocused(typ string, data any) {
	f := this.Focused()
	if f == nil {
		return
	}
	f.emit(typ, data)
}

// PollGamepads 在焦点窗口（或首个窗口）上轮询手柄。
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

// Focused 默认管理器的焦点窗口。
func Focused() *Window { return defaultManager.Focused() }

// Windows 默认管理器的窗口列表。
func Windows() []*Window { return defaultManager.Windows() }

// PollAll 默认管理器轮询。
func PollAll() map[*Window][]Event { return defaultManager.PollAll() }
