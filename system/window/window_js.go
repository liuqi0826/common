//go:build js

package window

import (
	"fmt"
	"syscall/js"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/cursor"
)

type jsImpl struct {
	canvas  js.Value
	id      string
	width   int
	height  int
	events  []Event
	closed  bool
	win *Window
	funcs   []js.Func
}

func newImpl(cfg Config) (impl, error) {
	doc := js.Global().Get("document")
	if doc.IsUndefined() {
		return nil, fmt.Errorf("window: document unavailable")
	}
	id := "gpu-canvas"
	canvas := doc.Call("getElementById", id)
	if canvas.IsNull() || canvas.IsUndefined() {
		canvas = doc.Call("createElement", "canvas")
		canvas.Set("id", id)
		body := doc.Get("body")
		if body.IsNull() || body.IsUndefined() {
			return nil, fmt.Errorf("window: document.body unavailable")
		}
		body.Call("appendChild", canvas)
	}
	canvas.Set("width", cfg.Width)
	canvas.Set("height", cfg.Height)
	canvas.Call("setAttribute", "tabindex", "0")
	w := &jsImpl{canvas: canvas, id: id, width: cfg.Width, height: cfg.Height}
	w.bindInput()
	return w, nil
}

func (w *jsImpl) attach(win *Window) {
	w.win = win
}

func jsMods(ev js.Value) Modifiers {
	return Modifiers{
		Alt:   ev.Get("altKey").Truthy(),
		Ctrl:  ev.Get("ctrlKey").Truthy(),
		Shift: ev.Get("shiftKey").Truthy(),
		Meta:  ev.Get("metaKey").Truthy(),
	}
}

func (w *jsImpl) bindInput() {
	add := func(typ string, fn func(js.Value)) {
		cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) > 0 {
				fn(args[0])
			}
			return nil
		})
		w.funcs = append(w.funcs, cb)
		w.canvas.Call("addEventListener", typ, cb)
	}

	add("keydown", func(ev js.Value) {
		if w.win == nil {
			return
		}
		kc := ev.Get("keyCode").Int()
		if kc == 0 {
			kc = ev.Get("which").Int()
		}
		w.win.onKey(true, ev.Get("repeat").Truthy(), kc, 0, jsMods(ev))
	})
	add("keyup", func(ev js.Value) {
		if w.win == nil {
			return
		}
		kc := ev.Get("keyCode").Int()
		if kc == 0 {
			kc = ev.Get("which").Int()
		}
		w.win.onKey(false, false, kc, 0, jsMods(ev))
	})
	add("keypress", func(ev js.Value) {
		if w.win == nil {
			return
		}
		key := ev.Get("key").String()
		if len(key) > 0 {
			w.win.onChar([]rune(key)[0])
		}
	})
	add("mousedown", func(ev js.Value) {
		if w.win == nil {
			return
		}
		w.win.onMouseButton(ev.Get("button").Int(), true, ev.Get("offsetX").Int(), ev.Get("offsetY").Int(), jsMods(ev))
	})
	add("mouseup", func(ev js.Value) {
		if w.win == nil {
			return
		}
		w.win.onMouseButton(ev.Get("button").Int(), false, ev.Get("offsetX").Int(), ev.Get("offsetY").Int(), jsMods(ev))
	})
	add("mousemove", func(ev js.Value) {
		if w.win == nil {
			return
		}
		w.win.onMouseMove(ev.Get("offsetX").Int(), ev.Get("offsetY").Int(), jsMods(ev))
	})
	add("wheel", func(ev js.Value) {
		if w.win == nil {
			return
		}
		dx := ev.Get("deltaX").Float()
		dy := -ev.Get("deltaY").Float() / 100
		w.win.onMouseWheel(dx, dy, ev.Get("offsetX").Int(), ev.Get("offsetY").Int(), jsMods(ev))
	})
	add("mouseenter", func(js.Value) {
		if w.win != nil {
			w.win.onCursorEnter(true)
		}
	})
	add("mouseleave", func(js.Value) {
		if w.win != nil {
			w.win.onCursorEnter(false)
		}
	})
	add("focus", func(js.Value) {
		if w.win != nil {
			w.win.onFocus(true)
		}
	})
	add("blur", func(js.Value) {
		if w.win != nil {
			w.win.onFocus(false)
		}
	})
	add("touchstart", func(ev js.Value) { w.dispatchJSTouch(ev, TouchStart) })
	add("touchmove", func(ev js.Value) { w.dispatchJSTouch(ev, TouchMove) })
	add("touchend", func(ev js.Value) { w.dispatchJSTouch(ev, TouchEnd) })
	add("touchcancel", func(ev js.Value) { w.dispatchJSTouch(ev, TouchCancel) })
	add("compositionstart", func(ev js.Value) {
		if w.win != nil {
			w.win.onIME(IMEStart, ev.Get("data").String(), 0, 0)
		}
	})
	add("compositionupdate", func(ev js.Value) {
		if w.win != nil {
			text := ev.Get("data").String()
			w.win.onIME(IMEUpdate, text, len(text), len(text))
		}
	})
	add("compositionend", func(ev js.Value) {
		if w.win != nil {
			text := ev.Get("data").String()
			w.win.onIME(IMEEnd, text, 0, 0)
			for _, r := range text {
				w.win.onChar(r)
			}
		}
	})
}

func (w *jsImpl) jsTouchList(list js.Value) []RawTouch {
	if list.IsUndefined() || list.IsNull() {
		return nil
	}
	rect := w.canvas.Call("getBoundingClientRect")
	left := rect.Get("left").Float()
	top := rect.Get("top").Float()
	n := list.Get("length").Int()
	out := make([]RawTouch, 0, n)
	for i := 0; i < n; i++ {
		t := list.Call("item", i)
		if t.IsUndefined() || t.IsNull() {
			continue
		}
		out = append(out, RawTouch{
			ID:    t.Get("identifier").Int(),
			X:     int(t.Get("clientX").Float() - left),
			Y:     int(t.Get("clientY").Float() - top),
			Force: t.Get("force").Float(),
		})
	}
	return out
}

func (w *jsImpl) dispatchJSTouch(ev js.Value, action TouchAction) {
	if w.win == nil {
		return
	}
	all := w.jsTouchList(ev.Get("touches"))
	changed := w.jsTouchList(ev.Get("changedTouches"))
	w.win.onTouches(action, all, changed, jsMods(ev))
}

func (w *jsImpl) poll(dst []Event) []Event {
	if !w.closed {
		dst = append(dst, RedrawEvent{})
	}
	dst = append(dst, w.events...)
	w.events = w.events[:0]
	return dst
}

func (w *jsImpl) size() (int, int) { return w.width, w.height }

func (w *jsImpl) close() error {
	w.closed = true
	for _, f := range w.funcs {
		f.Release()
	}
	w.funcs = nil
	return nil
}

func (w *jsImpl) surfaceDescriptor() *webgpu.SurfaceDescriptor {
	return &webgpu.SurfaceDescriptor{
		Label:  "canvas",
		Handle: webgpu.SurfaceHandle{CanvasID: w.id},
	}
}

func (w *jsImpl) setTitle(title string) {
	js.Global().Get("document").Set("title", title)
}

func (w *jsImpl) setSize(width, height int) {
	w.width, w.height = width, height
	w.canvas.Set("width", width)
	w.canvas.Set("height", height)
}

func (w *jsImpl) position() (x, y int) { return 0, 0 }

func (w *jsImpl) setPosition(x, y int) {}

func (w *jsImpl) iconify()  {}
func (w *jsImpl) restore()  {}
func (w *jsImpl) maximize() {}
func (w *jsImpl) show()     {}
func (w *jsImpl) hide()     {}
func (w *jsImpl) focusWindow() {
	w.canvas.Call("focus")
}
func (w *jsImpl) requestAttention() {}
func (w *jsImpl) setCursor(handle uintptr) {}
func (w *jsImpl) setCursorMode(mode cursor.Mode) {
	style := w.canvas.Get("style")
	switch mode {
	case cursor.Hidden, cursor.Disabled:
		style.Set("cursor", "none")
	default:
		style.Set("cursor", "default")
	}
}

func (w *jsImpl) setIMEPosition(x, y, h int) {}

func (w *jsImpl) setIMEEnabled(enabled bool) {}

