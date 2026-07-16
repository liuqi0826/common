//go:build darwin

package metal

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/platform/dl"
)

// createTestCocoaWindow 构建最小化的 NSWindow，不依赖 system/window。
func createTestCocoaWindow(t *testing.T, title string, width, height int) (nsApp, nsWindow uintptr, cleanup func()) {
	t.Helper()
	objc, err := dl.Open("/usr/lib/libobjc.A.dylib")
	if err != nil {
		t.Fatal(err)
	}
	appkit, err := dl.Open("/System/Library/Frameworks/AppKit.framework/AppKit")
	if err != nil {
		_ = objc.Close()
		t.Fatal(err)
	}
	msgSend, err := objc.Sym("objc_msgSend")
	if err != nil {
		t.Fatal(err)
	}
	selReg, err := objc.Sym("sel_registerName")
	if err != nil {
		t.Fatal(err)
	}
	getClass, err := objc.Sym("objc_getClass")
	if err != nil {
		t.Fatal(err)
	}
	sel := func(name string) uintptr {
		b := append([]byte(name), 0)
		r := dl.Call(selReg, uintptr(unsafe.Pointer(&b[0])))
		runtime.KeepAlive(b)
		return r
	}
	class := func(name string) uintptr {
		b := append([]byte(name), 0)
		r := dl.Call(getClass, uintptr(unsafe.Pointer(&b[0])))
		runtime.KeepAlive(b)
		return r
	}
	msg := func(recv, s uintptr, args ...uintptr) uintptr {
		a := append([]uintptr{recv, s}, args...)
		return dl.Call(msgSend, a...)
	}

	nsApp = msg(class("NSApplication"), sel("sharedApplication"))
	msg(nsApp, sel("setActivationPolicy:"), 0)
	alloc := msg(class("NSWindow"), sel("alloc"))
	nsWindow = msg(alloc, sel("init"))
	if nsWindow == 0 {
		t.Fatal("NSWindow init failed")
	}
	// 在假窗口上通过 drawable-size 风格辅助设置 setContentSize — 省略 setFrame:；
	// layer 的 drawableSize 在 Configure 中设置。
	_ = title
	_ = width
	_ = height
	msg(nsWindow, sel("makeKeyAndOrderFront:"), 0)
	msg(nsApp, sel("activateIgnoringOtherApps:"), 1)

	cleanup = func() {
		msg(nsWindow, sel("close"))
		_ = appkit.Close()
		_ = objc.Close()
	}
	return nsApp, nsWindow, cleanup
}

func TestM1ClearAndPresent(t *testing.T) {
	_, nsWindow, cleanup := createTestCocoaWindow(t, "metal-m1", 640, 480)
	defer cleanup()

	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	mi := inst.(*Instance)
	defer mi.destroy()

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{NSWindow: nsWindow},
	})
	if err != nil {
		t.Fatal(err)
	}
	surf := surface.(*Surface)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("adapter: %s", adapter.Info().Description)

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "m1"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	if err := surf.Configure(dev, "bgra8unorm", 640, 480, 0); err != nil {
		t.Fatal(err)
	}
	if surf.layer == 0 {
		t.Fatal("nil CAMetalLayer")
	}

	for i := 0; i < 30; i++ {
		c := float32(i) / 30
		if err := surf.ClearAndPresent(0.1, 0.2+c*0.5, 0.35, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Log("M1 OK: cleared+presented 30 frames via CAMetalLayer")
}

func TestM1NeedsWindowOrLayer(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer inst.(*Instance).destroy()
	_, err = inst.CreateSurface(&hal.SurfaceDescriptor{})
	if err == nil {
		t.Fatal("expected error")
	}
	t.Log(fmt.Sprintf("expected: %v", err))
}
