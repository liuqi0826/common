//go:build linux && !android

package window

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/platform/dl"
	"github.com/liuqi0826/common/system/cursor"
)

type x11Impl struct {
	lib                *dl.Lib
	display, window    uintptr
	width, height      int
	wmDeleteAtom       uintptr
	events             []Event
	closed             bool
	win *Window
	xOpenDisplay       uintptr
	xCreateSimpleWin   uintptr
	xStoreName         uintptr
	xSelectInput       uintptr
	xMapWindow         uintptr
	xPending           uintptr
	xNextEvent         uintptr
	xDestroyWindow     uintptr
	xCloseDisplay      uintptr
	xInternAtom        uintptr
	xSetWMProtocols    uintptr
	xDefaultRootWindow uintptr
	xDefaultScreen     uintptr
	xBlackPixel        uintptr
}

func newImpl(cfg Config) (impl, error) {
	lib, err := dl.Open("libX11.so.6")
	if err != nil {
		lib, err = dl.Open("libX11.so")
		if err != nil {
			return nil, fmt.Errorf("window: %w", err)
		}
	}
	w := &x11Impl{lib: lib, width: cfg.Width, height: cfg.Height}
	if err := w.resolve(); err != nil {
		_ = lib.Close()
		return nil, err
	}
	display := call1(w.xOpenDisplay, 0)
	if display == 0 {
		return nil, fmt.Errorf("window: XOpenDisplay failed")
	}
	w.display = display
	screen := int32(call1(w.xDefaultScreen, display))
	root := call1(w.xDefaultRootWindow, display)
	black := call2(w.xBlackPixel, display, uintptr(screen))
	win := call9(w.xCreateSimpleWin, display, root, 0, 0, uintptr(cfg.Width), uintptr(cfg.Height), 1, black, black)
	if win == 0 {
		return nil, fmt.Errorf("window: XCreateSimpleWindow failed")
	}
	w.window = win
	title := append([]byte(cfg.Title), 0)
	call3(w.xStoreName, display, win, uintptr(unsafe.Pointer(&title[0])))
	// Exposure|StructureNotify|KeyPress|KeyRelease|ButtonPress|ButtonRelease|PointerMotion|Enter|Leave|FocusChange
	const mask = (1 << 15) | (1 << 17) | (1 << 0) | (1 << 1) | (1 << 2) | (1 << 3) | (1 << 6) | (1 << 4) | (1 << 5) | (1 << 21)
	call3(w.xSelectInput, display, win, mask)
	call2(w.xMapWindow, display, win)

	atomName := append([]byte("WM_DELETE_WINDOW"), 0)
	w.wmDeleteAtom = call3(w.xInternAtom, display, uintptr(unsafe.Pointer(&atomName[0])), 0)
	call4(w.xSetWMProtocols, display, win, uintptr(unsafe.Pointer(&w.wmDeleteAtom)), 1)
	return w, nil
}

func (this *x11Impl) resolve() error {
	var err error
	must := func(name string) uintptr {
		if err != nil {
			return 0
		}
		var p uintptr
		p, err = this.lib.Sym(name)
		return p
	}
	this.xOpenDisplay = must("XOpenDisplay")
	this.xCreateSimpleWin = must("XCreateSimpleWindow")
	this.xStoreName = must("XStoreName")
	this.xSelectInput = must("XSelectInput")
	this.xMapWindow = must("XMapWindow")
	this.xPending = must("XPending")
	this.xNextEvent = must("XNextEvent")
	this.xDestroyWindow = must("XDestroyWindow")
	this.xCloseDisplay = must("XCloseDisplay")
	this.xInternAtom = must("XInternAtom")
	this.xSetWMProtocols = must("XSetWMProtocols")
	this.xDefaultRootWindow = must("XDefaultRootWindow")
	this.xDefaultScreen = must("XDefaultScreen")
	this.xBlackPixel = must("XBlackPixel")
	return err
}

func (this *x11Impl) attach(w *Window) {
	this.win = w
}

func x11Mods(state uint32) Modifiers {
	return Modifiers{
		Shift: state&1 != 0,      // ShiftMask
		Ctrl:  state&(1<<2) != 0, // ControlMask
		Alt:   state&(1<<3) != 0, // Mod1Mask（常见为 Alt�?		Meta:  state&(1<<6) != 0, // Mod4Mask（Super�?	}
}

func (this *x11Impl) poll(dst []Event) []Event {
	// XEvent：固定缓冲；�?64-bit Xlib 常见布局读取关键字段�?	var event [192]byte
	for call1(this.xPending, this.display) != 0 {
		call2(this.xNextEvent, this.display, uintptr(unsafe.Pointer(&event[0])))
		etype := *(*int32)(unsafe.Pointer(&event[0]))
		switch etype {
		case 12: // Expose
			this.events = append(this.events, RedrawEvent{})
		case 22: // ConfigureNotify �?width/height �?x,y 之后
			width := *(*int32)(unsafe.Pointer(&event[64]))
			height := *(*int32)(unsafe.Pointer(&event[68]))
			if width > 0 && height > 0 {
				this.width, this.height = int(width), int(height)
				this.events = append(this.events, ResizeEvent{Width: this.width, Height: this.height})
			}
		case 33: // ClientMessage
			this.events = append(this.events, CloseEvent{})
		case 2, 3: // KeyPress / KeyRelease
			if this.win != nil {
				state := *(*uint32)(unsafe.Pointer(&event[80]))
				keycode := int(*(*uint32)(unsafe.Pointer(&event[84])))
				// X keycode 不是 Win VK；暂�?keycode 本身，Code 映射可能为空�?				this.win.onKey(etype == 2, false, keycode, keycode, x11Mods(state))
			}
		case 4, 5: // ButtonPress / Release
			if this.win != nil {
				x := int(*(*int32)(unsafe.Pointer(&event[64])))
				y := int(*(*int32)(unsafe.Pointer(&event[68])))
				state := *(*uint32)(unsafe.Pointer(&event[80]))
				button := int(*(*uint32)(unsafe.Pointer(&event[84])))
				// X: 1�?2�?3�?4/5 滚轮
				switch button {
				case 4:
					this.win.onMouseWheel(0, 1, x, y, x11Mods(state))
				case 5:
					this.win.onMouseWheel(0, -1, x, y, x11Mods(state))
				case 6:
					this.win.onMouseWheel(-1, 0, x, y, x11Mods(state))
				case 7:
					this.win.onMouseWheel(1, 0, x, y, x11Mods(state))
				default:
					btn := button - 1
					if btn >= 0 && btn <= 2 {
						this.win.onMouseButton(btn, etype == 4, x, y, x11Mods(state))
					}
				}
			}
		case 6: // MotionNotify
			if this.win != nil {
				x := int(*(*int32)(unsafe.Pointer(&event[64])))
				y := int(*(*int32)(unsafe.Pointer(&event[68])))
				state := *(*uint32)(unsafe.Pointer(&event[80]))
				this.win.onMouseMove(x, y, x11Mods(state))
			}
		case 7: // EnterNotify
			if this.win != nil {
				this.win.onCursorEnter(true)
			}
		case 8: // LeaveNotify
			if this.win != nil {
				this.win.onCursorEnter(false)
			}
		case 9: // FocusIn
			if this.win != nil {
				this.win.onFocus(true)
			}
		case 10: // FocusOut
			if this.win != nil {
				this.win.onFocus(false)
			}
		}
	}
	dst = append(dst, this.events...)
	this.events = this.events[:0]
	return dst
}

func (this *x11Impl) size() (int, int) { return this.width, this.height }

func (this *x11Impl) close() error {
	if this.closed {
		return nil
	}
	this.closed = true
	call2(this.xDestroyWindow, this.display, this.window)
	call1(this.xCloseDisplay, this.display)
	return this.lib.Close()
}

func (this *x11Impl) surfaceDescriptor() *webgpu.SurfaceDescriptor {
	return &webgpu.SurfaceDescriptor{
		Label: "x11",
		Handle: webgpu.SurfaceHandle{
			Display: this.display,
			Window:  this.window,
		},
	}
}

func (this *x11Impl) setTitle(title string) {
	if this.display == 0 || this.window == 0 {
		return
	}
	b := append([]byte(title), 0)
	call3(this.xStoreName, this.display, this.window, uintptr(unsafe.Pointer(&b[0])))
}

func (this *x11Impl) setSize(width, height int) {
	this.width, this.height = width, height
}

func (this *x11Impl) position() (x, y int) { return 0, 0 }

func (this *x11Impl) setPosition(x, y int) {}

func (this *x11Impl) iconify()  {}
func (this *x11Impl) restore()  {}
func (this *x11Impl) maximize() {}
func (this *x11Impl) show()     {}
func (this *x11Impl) hide()     {}
func (this *x11Impl) focusWindow()      {}
func (this *x11Impl) requestAttention() {}
func (this *x11Impl) setCursor(handle uintptr) {}
func (this *x11Impl) setCursorMode(mode cursor.Mode) {}

func (this *x11Impl) setIMEPosition(x, y, h int) {}

func (this *x11Impl) setIMEEnabled(enabled bool) {}


// 精简 syscall 辅助函数见 x11_call_linux.go
