//go:build darwin

package window

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/platform/dl"
	"github.com/liuqi0826/common/system/cursor"
)

// ?? libobjc ??objc_msgSend ?? Cocoa ???? CGO???
type cocoaImpl struct {
	objc, appkit *dl.Lib
	msgSend      uintptr
	selGetUid    uintptr
	getClass     uintptr
	nsApp        uintptr
	nsWindow     uintptr
	metalLayer   uintptr
	width        int
	height       int
	events       []Event
	closed       bool
	shouldClose  bool
	win *Window
}

func newImpl(cfg Config) (impl, error) {
	objc, err := dl.Open("/usr/lib/libobjc.A.dylib")
	if err != nil {
		return nil, fmt.Errorf("window: %w", err)
	}
	appkit, err := dl.Open("/System/Library/Frameworks/AppKit.framework/AppKit")
	if err != nil {
		_ = objc.Close()
		return nil, fmt.Errorf("window: %w", err)
	}
	w := &cocoaImpl{objc: objc, appkit: appkit, width: cfg.Width, height: cfg.Height}
	w.msgSend, err = objc.Sym("objc_msgSend")
	if err != nil {
		return nil, err
	}
	w.selGetUid, err = objc.Sym("sel_registerName")
	if err != nil {
		return nil, err
	}
	w.getClass, err = objc.Sym("objc_getClass")
	if err != nil {
		return nil, err
	}

	// ?? NSApplication.sharedApplication
	nsAppClass := w.class("NSApplication")
	w.nsApp = w.msg(nsAppClass, "sharedApplication")
	w.msg(w.nsApp, "setActivationPolicy:", 0) // regular ?????
	// ?? NSWindow?alloc/init??	nsWindowClass := w.class("NSWindow")
	alloc := w.msg(nsWindowClass, "alloc")
	// initWithContentRect:styleMask:backing:defer: ????????? NSRect ????????	// ???????? performSelector ???? NSMakeRect ?? frame??????????	// ?????init ???windowWithContentViewController ?????	// ?????[[NSWindow alloc] init]?? setContentSize / setTitle / makeKeyAndOrderFront
	w.nsWindow = w.msg(alloc, "init")
	if w.nsWindow == 0 {
		return nil, fmt.Errorf("window: NSWindow init failed")
	}
	title := cfString(cfg.Title)
	w.msg(w.nsWindow, "setTitle:", title)
	w.msg(w.nsWindow, "makeKeyAndOrderFront:", 0)
	w.msg(w.nsApp, "activateIgnoringOtherApps:", 1)

	return w, nil
}

func (this *cocoaImpl) class(name string) uintptr {
	b := append([]byte(name), 0)
	r, _, _ := syscallMsg(this.getClass, uintptr(unsafe.Pointer(&b[0])), 0, 0)
	return r
}

func (this *cocoaImpl) sel(name string) uintptr {
	b := append([]byte(name), 0)
	r, _, _ := syscallMsg(this.selGetUid, uintptr(unsafe.Pointer(&b[0])), 0, 0)
	return r
}

func (this *cocoaImpl) msg(self uintptr, selector string, args ...uintptr) uintptr {
	sel := this.sel(selector)
	switch len(args) {
	case 0:
		r, _, _ := syscallMsg(this.msgSend, self, sel, 0)
		return r
	case 1:
		r, _, _ := syscallMsg3(this.msgSend, self, sel, args[0])
		return r
	default:
		r, _, _ := syscallMsg3(this.msgSend, self, sel, args[0])
		return r
	}
}

func (this *cocoaImpl) attach(w *Window) {
	this.win = w
}

func (this *cocoaImpl) poll(dst []Event) []Event {
	// ?? NSApp ? nextEvent ? ??????? poll ???? redraw?
	// darwin ?? nextEvent???????????win ? attach?
	_ = this.win
	if !this.closed {
		this.events = append(this.events, RedrawEvent{})
	}
	if this.shouldClose {
		this.events = append(this.events, CloseEvent{})
		this.shouldClose = false
	}
	dst = append(dst, this.events...)
	this.events = this.events[:0]
	return dst
}

func (this *cocoaImpl) size() (int, int) { return this.width, this.height }

func (this *cocoaImpl) close() error {
	if this.closed {
		return nil
	}
	this.closed = true
	this.msg(this.nsWindow, "close")
	_ = this.appkit.Close()
	return this.objc.Close()
}

func (this *cocoaImpl) surfaceDescriptor() *webgpu.SurfaceDescriptor {
	return &webgpu.SurfaceDescriptor{
		Label: "cocoa",
		Handle: webgpu.SurfaceHandle{
			NSWindow:   this.nsWindow,
			MetalLayer: this.metalLayer,
		},
	}
}

func (this *cocoaImpl) setTitle(title string) {
	if this.nsWindow == 0 {
		return
	}
	this.msg(this.nsWindow, "setTitle:", cfString(title))
}

func (this *cocoaImpl) setSize(width, height int) {
	this.width, this.height = width, height
}

func (this *cocoaImpl) position() (x, y int) { return 0, 0 }

func (this *cocoaImpl) setPosition(x, y int) {}

func (this *cocoaImpl) iconify()  {}
func (this *cocoaImpl) restore()  {}
func (this *cocoaImpl) maximize() {}
func (this *cocoaImpl) show()     {}
func (this *cocoaImpl) hide()     {}
func (this *cocoaImpl) focusWindow()      {}
func (this *cocoaImpl) requestAttention() {}
func (this *cocoaImpl) setCursor(handle uintptr) {}
func (this *cocoaImpl) setCursorMode(mode cursor.Mode) {}

func (this *cocoaImpl) setIMEPosition(x, y, h int) {}

func (this *cocoaImpl) setIMEEnabled(enabled bool) {}


func cfString(s string) uintptr {
	b := append([]byte(s), 0)
	return uintptr(unsafe.Pointer(&b[0]))
}
