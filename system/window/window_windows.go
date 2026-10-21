//go:build windows

package window

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/cursor"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procPeekMessageW     = user32.NewProc("PeekMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procGetClientRect    = user32.NewProc("GetClientRect")
	procLoadCursorW      = user32.NewProc("LoadCursorW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procGetKeyState      = user32.NewProc("GetKeyState")
	procTrackMouseEvent  = user32.NewProc("TrackMouseEvent")
	procRegisterTouchWindow   = user32.NewProc("RegisterTouchWindow")
	procGetTouchInputInfo     = user32.NewProc("GetTouchInputInfo")
	procCloseTouchInputHandle = user32.NewProc("CloseTouchInputHandle")
	imm32                     = syscall.NewLazyDLL("imm32.dll")
	procImmGetContext            = imm32.NewProc("ImmGetContext")
	procImmGetCompositionStringW = imm32.NewProc("ImmGetCompositionStringW")
	procImmReleaseContext        = imm32.NewProc("ImmReleaseContext")
	procImmSetCompositionWindow  = imm32.NewProc("ImmSetCompositionWindow")
	procImmSetCandidateWindow    = imm32.NewProc("ImmSetCandidateWindow")
	procImmAssociateContextEx    = imm32.NewProc("ImmAssociateContextEx")
)

const (
	csHRedraw          = 0x0002
	csVRedraw          = 0x0001
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	swShow             = 5
	wmDestroy          = 0x0002
	wmSize             = 0x0005
	wmSetFocus         = 0x0007
	wmKillFocus        = 0x0008
	wmClose            = 0x0010
	wmPaint            = 0x000F
	wmKeyDown          = 0x0100
	wmKeyUp            = 0x0101
	wmChar             = 0x0102
	wmSysKeyDown       = 0x0104
	wmSysKeyUp         = 0x0105
	wmMouseMove        = 0x0200
	wmLButtonDown      = 0x0201
	wmLButtonUp        = 0x0202
	wmRButtonDown      = 0x0204
	wmRButtonUp        = 0x0205
	wmMButtonDown      = 0x0207
	wmMButtonUp        = 0x0208
	wmMouseWheel       = 0x020A
	wmMouseHWheel      = 0x020E
	wmMouseLeave       = 0x02A3
	wmTouch            = 0x0240
	wmImeStartComposition = 0x010D
	wmImeEndComposition   = 0x010E
	wmImeComposition      = 0x010F
	wmImeSetContext       = 0x0281
	gcsCompStr         = 0x0008
	gcsResultStr       = 0x0800
	gcsCursorPos       = 0x0080
	cfsForcePosition   = 0x0020
	cfsPoint           = 0x0002
	cfsCandidatePos    = 0x0040
	iaceDefault        = 0x0010 // ImmAssociateContextEx: restore default IMC
	touchEventDown     = 0x0001
	touchEventUp       = 0x0002
	touchEventMove     = 0x0004
	pmRemove           = 0x0001
	idcArrow           = 32512
	tmeLeave           = 0x00000002
	vkShift            = 0x10
	vkControl          = 0x11
	vkMenu             = 0x12
	vkLWin             = 0x5B
	vkRWin             = 0x5C
)

type wndClassExW struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   syscall.Handle
	icon       syscall.Handle
	cursor     syscall.Handle
	background syscall.Handle
	menuName   *uint16
	className  *uint16
	iconSm     syscall.Handle
}

type point struct{ x, y int32 }
type rect struct{ left, top, right, bottom int32 }
type msg struct {
	hwnd    syscall.Handle
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type trackMouseEvent struct {
	cbSize      uint32
	dwFlags     uint32
	hwndTrack   syscall.Handle
	dwHoverTime uint32
}

type touchInput struct {
	x, y        int32
	hSource     syscall.Handle
	dwID        uint32
	dwFlags     uint32
	dwMask      uint32
	dwTime      uint32
	dwExtraInfo uintptr
	cxContact   uint32
	cyContact   uint32
}

type compositionForm struct {
	style   uint32
	current point
	area    rect
}

type candidateForm struct {
	index   uint32
	style   uint32
	current point
	area    rect
}

type winImpl struct {
	hwnd         syscall.Handle
	width        int
	height       int
	events       []Event
	closed       bool
	win          *Window
	tracking     bool
	mouseInside  bool
	cursorHandle uintptr
	cursorMode   cursor.Mode
	pendingUTF16 uint16 // WM_CHAR 高代理暂存（0=无）
}

var (
	classRegistered bool
	className       = syscall.StringToUTF16Ptr("gpu_window_class")
	wndProcCB       = syscall.NewCallback(wndProc)
	hwndToImpl      = map[syscall.Handle]*winImpl{}
)

func newImpl(cfg Config) (impl, error) {
	runtime.LockOSThread()
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	if !classRegistered {
		cursor, _, _ := procLoadCursorW.Call(0, uintptr(idcArrow))
		wc := wndClassExW{
			size:      uint32(unsafe.Sizeof(wndClassExW{})),
			style:     csHRedraw | csVRedraw,
			wndProc:   wndProcCB,
			instance:  syscall.Handle(hInstance),
			cursor:    syscall.Handle(cursor),
			className: className,
		}
		r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if r == 0 {
			return nil, fmt.Errorf("window: RegisterClassExW: %w", err)
		}
		classRegistered = true
	}
	title, _ := syscall.UTF16PtrFromString(cfg.Title)
	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		uintptr(wsOverlappedWindow|wsVisible),
		uintptr(0x80000000),
		uintptr(0x80000000),
		uintptr(cfg.Width),
		uintptr(cfg.Height),
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("window: CreateWindowExW: %w", err)
	}
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)
	_, _, _ = procRegisterTouchWindow.Call(hwnd, 0)
	w := &winImpl{hwnd: syscall.Handle(hwnd), width: cfg.Width, height: cfg.Height}
	hwndToImpl[w.hwnd] = w
	return w, nil
}

func (this *winImpl) attach(w *Window) {
	this.win = w
}

func currentMods() Modifiers {
	return Modifiers{
		Shift: keyPressed(vkShift),
		Ctrl:  keyPressed(vkControl),
		Alt:   keyPressed(vkMenu),
		Meta:  keyPressed(vkLWin) || keyPressed(vkRWin),
	}
}

func keyPressed(vk int) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func clientXY(lParam uintptr) (int, int) {
	x := int(int16(lParam & 0xFFFF))
	y := int(int16((lParam >> 16) & 0xFFFF))
	return x, y
}

func (this *winImpl) ensureTrackLeave() {
	if this.tracking {
		return
	}
	tme := trackMouseEvent{
		cbSize:    uint32(unsafe.Sizeof(trackMouseEvent{})),
		dwFlags:   tmeLeave,
		hwndTrack: this.hwnd,
	}
	procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
	this.tracking = true
}

func wndProc(hwnd syscall.Handle, msgID uint32, wParam, lParam uintptr) uintptr {
	w := hwndToImpl[hwnd]
	switch msgID {
	case wmSize:
		if w != nil {
			w.width = int(lParam & 0xFFFF)
			w.height = int((lParam >> 16) & 0xFFFF)
			w.events = append(w.events, ResizeEvent{Width: w.width, Height: w.height})
		}
	case wmPaint:
		if w != nil {
			w.events = append(w.events, RedrawEvent{})
		}
	case wmClose:
		if w != nil {
			w.events = append(w.events, CloseEvent{})
		}
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	case wmSetFocus:
		if w != nil && w.win != nil {
			w.win.onFocus(true)
		}
	case wmKillFocus:
		if w != nil {
			w.pendingUTF16 = 0
			if w.win != nil {
				w.win.onFocus(false)
			}
		}
	case wmKeyDown, wmSysKeyDown:
		if w != nil && w.win != nil {
			repeat := (lParam & (1 << 30)) != 0
			scan := int((lParam >> 16) & 0xFF)
			w.win.onKey(true, repeat, int(wParam), scan, currentMods())
		}
	case wmKeyUp, wmSysKeyUp:
		if w != nil && w.win != nil {
			scan := int((lParam >> 16) & 0xFF)
			w.win.onKey(false, false, int(wParam), scan, currentMods())
		}
	case wmChar:
		if w != nil && w.win != nil {
			unit := uint16(wParam)
			runes, pend := feedUTF16Unit(w.pendingUTF16, unit)
			w.pendingUTF16 = pend
			for _, r := range runes {
				if r >= 32 || r == '\t' || r == '\r' || r == '\n' {
					if r == '\r' {
						r = '\n'
					}
					w.win.onChar(r)
				}
			}
		}
	case wmMouseMove:
		if w != nil {
			x, y := clientXY(lParam)
			if !w.mouseInside {
				w.mouseInside = true
				if w.win != nil {
					w.win.onCursorEnter(true)
				}
			}
			w.ensureTrackLeave()
			if w.win != nil {
				w.win.onMouseMove(x, y, currentMods())
			}
		}
	case wmMouseLeave:
		if w != nil {
			w.tracking = false
			w.mouseInside = false
			if w.win != nil {
				w.win.onCursorEnter(false)
			}
		}
	case wmLButtonDown:
		if w != nil && w.win != nil {
			x, y := clientXY(lParam)
			w.win.onMouseButton(0, true, x, y, currentMods())
		}
	case wmLButtonUp:
		if w != nil && w.win != nil {
			x, y := clientXY(lParam)
			w.win.onMouseButton(0, false, x, y, currentMods())
		}
	case wmMButtonDown:
		if w != nil && w.win != nil {
			x, y := clientXY(lParam)
			w.win.onMouseButton(1, true, x, y, currentMods())
		}
	case wmMButtonUp:
		if w != nil && w.win != nil {
			x, y := clientXY(lParam)
			w.win.onMouseButton(1, false, x, y, currentMods())
		}
	case wmRButtonDown:
		if w != nil && w.win != nil {
			x, y := clientXY(lParam)
			w.win.onMouseButton(2, true, x, y, currentMods())
		}
	case wmRButtonUp:
		if w != nil && w.win != nil {
			x, y := clientXY(lParam)
			w.win.onMouseButton(2, false, x, y, currentMods())
		}
	case wmMouseWheel:
		if w != nil && w.win != nil {
			delta := float64(int16(wParam>>16)) / 120.0
			x, y := clientXY(lParam)
			w.win.onMouseWheel(0, delta, x, y, currentMods())
		}
	case wmMouseHWheel:
		if w != nil && w.win != nil {
			delta := float64(int16(wParam>>16)) / 120.0
			x, y := clientXY(lParam)
			w.win.onMouseWheel(delta, 0, x, y, currentMods())
		}
	case wmTouch:
		if w != nil && w.win != nil {
			handleWMTouch(w, wParam, lParam)
		}
	case wmImeSetContext:
		// 必须交给 DefWindowProc，否则系统不会激活 IME 上下文
		break
	case wmImeStartComposition:
		if w != nil && w.win != nil {
			w.win.onIME(IMEStart, readIMECompString(hwnd, lParam), 0, 0)
		}
	case wmImeComposition:
		if w != nil && w.win != nil {
			// 结果串：自行按 UTF-16 完整解码派发，避免 DefWindowProc 再拆成 WM_CHAR（代理对友好）
			if lParam&gcsResultStr != 0 {
				if s := readIMEResultString(hwnd); s != "" {
					for _, r := range s {
						w.win.onChar(r)
					}
				}
				return 0
			}
			text := readIMECompString(hwnd, lParam)
			start, end := imeCursorPos(hwnd, lParam)
			w.win.onIME(IMEUpdate, text, start, end)
		}
	case wmImeEndComposition:
		if w != nil && w.win != nil {
			w.pendingUTF16 = 0
			w.win.onIME(IMEEnd, "", 0, 0)
		}
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msgID), wParam, lParam)
	return r
}

func (this *winImpl) poll(dst []Event) []Event {
	var m msg
	// hwnd 必须传 0：IME 候选/组合窗是同线程其它 HWND，按本窗过滤会导致无法切中文输入法与组字。
	// 多窗时各 HWND 仍走自己的 WndProc，事件按 hwndToImpl 入队。
	for {
		r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
		if r == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	dst = append(dst, this.events...)
	this.events = this.events[:0]
	return dst
}

func (this *winImpl) size() (int, int) {
	var rc rect
	procGetClientRect.Call(uintptr(this.hwnd), uintptr(unsafe.Pointer(&rc)))
	return int(rc.right - rc.left), int(rc.bottom - rc.top)
}

func (this *winImpl) close() error {
	if this.closed {
		return nil
	}
	this.closed = true
	delete(hwndToImpl, this.hwnd)
	procDestroyWindow.Call(uintptr(this.hwnd))
	return nil
}

func (this *winImpl) surfaceDescriptor() *webgpu.SurfaceDescriptor {
	return &webgpu.SurfaceDescriptor{
		Label:  "win32",
		Handle: webgpu.SurfaceHandle{HWND: uintptr(this.hwnd)},
	}
}

func handleWMTouch(w *winImpl, wParam, lParam uintptr) {
	count := int(wParam)
	if count <= 0 {
		return
	}
	inputs := make([]touchInput, count)
	size := uint32(unsafe.Sizeof(touchInput{}))
	r, _, _ := procGetTouchInputInfo.Call(lParam, uintptr(count), uintptr(unsafe.Pointer(&inputs[0])), uintptr(size))
	if r == 0 {
		return
	}
	defer procCloseTouchInputHandle.Call(lParam)

	var all, changed []RawTouch
	mods := currentMods()
	var action TouchAction
	for _, ti := range inputs {
		rt := RawTouch{
			ID:    int(ti.dwID),
			X:     int(ti.x / 100),
			Y:     int(ti.y / 100),
			Force: 1,
		}
		all = append(all, rt)
		switch {
		case ti.dwFlags&touchEventDown != 0:
			action = TouchStart
			changed = append(changed, rt)
		case ti.dwFlags&touchEventUp != 0:
			action = TouchEnd
			changed = append(changed, rt)
		case ti.dwFlags&touchEventMove != 0:
			action = TouchMove
			changed = append(changed, rt)
		}
	}
	if len(changed) > 0 && w.win != nil {
		w.win.onTouches(action, all, changed, mods)
	}
}

func readIMECompString(hwnd syscall.Handle, lParam uintptr) string {
	if lParam&gcsCompStr == 0 {
		return ""
	}
	return readIMEComposition(hwnd, gcsCompStr)
}

func readIMEResultString(hwnd syscall.Handle) string {
	return readIMEComposition(hwnd, gcsResultStr)
}

// readIMEComposition 读取 ImmGetCompositionStringW；返回值字节数为 UTF-16，syscall.UTF16ToString 会合并代理对。
func readIMEComposition(hwnd syscall.Handle, flag uintptr) string {
	if procImmGetContext == nil || procImmGetContext.Addr() == 0 {
		return ""
	}
	hIMC, _, _ := procImmGetContext.Call(uintptr(hwnd))
	if hIMC == 0 {
		return ""
	}
	defer procImmReleaseContext.Call(uintptr(hwnd), hIMC)
	n, _, _ := procImmGetCompositionStringW.Call(hIMC, flag, 0, 0)
	if int32(n) <= 0 {
		return ""
	}
	buf := make([]uint16, n/2+1)
	procImmGetCompositionStringW.Call(hIMC, flag, uintptr(unsafe.Pointer(&buf[0])), n)
	return syscall.UTF16ToString(buf)
}

func (this *winImpl) setIMEPosition(x, y, h int) {
	if this == nil || this.hwnd == 0 {
		return
	}
	if procImmGetContext == nil || procImmGetContext.Addr() == 0 {
		return
	}
	hIMC, _, _ := procImmGetContext.Call(uintptr(this.hwnd))
	if hIMC == 0 {
		return
	}
	defer procImmReleaseContext.Call(uintptr(this.hwnd), hIMC)
	if h <= 0 {
		h = 16
	}
	form := compositionForm{
		style:   cfsForcePosition, // 与 GLFW/Chromium 一致；勿与 CFS_POINT 混用
		current: point{x: int32(x), y: int32(y)},
	}
	procImmSetCompositionWindow.Call(hIMC, uintptr(unsafe.Pointer(&form)))
	cand := candidateForm{
		index:   0,
		style:   cfsCandidatePos,
		current: point{x: int32(x), y: int32(y + h)},
	}
	procImmSetCandidateWindow.Call(hIMC, uintptr(unsafe.Pointer(&cand)))
}

// setIMEEnabled 关联/解除窗口默认 IME 上下文。可编辑控件获焦时应启用。
func (this *winImpl) setIMEEnabled(enabled bool) {
	if this == nil || this.hwnd == 0 {
		return
	}
	if procImmAssociateContextEx == nil || procImmAssociateContextEx.Addr() == 0 {
		return
	}
	if enabled {
		procImmAssociateContextEx.Call(uintptr(this.hwnd), 0, uintptr(iaceDefault))
		return
	}
	procImmAssociateContextEx.Call(uintptr(this.hwnd), 0, 0)
}

func imeCursorPos(hwnd syscall.Handle, lParam uintptr) (start, end int) {
	if lParam&gcsCursorPos == 0 {
		return 0, 0
	}
	hIMC, _, _ := procImmGetContext.Call(uintptr(hwnd))
	if hIMC == 0 {
		return 0, 0
	}
	defer procImmReleaseContext.Call(uintptr(hwnd), hIMC)
	pos, _, _ := procImmGetCompositionStringW.Call(hIMC, gcsCursorPos, 0, 0)
	start = int(pos)
	end = start
	return start, end
}
