//go:build linux && !android

package vulkan

import (
	"context"
	"fmt"
	"testing"
	"time"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/platform/dl"
)

// createTestX11Window 打开最小 X11 窗口，不导入 system/window（避免循环导入）。
func createTestX11Window(t *testing.T, width, height int) (display, window uintptr, cleanup func()) {
	t.Helper()
	lib, err := dl.Open("libX11.so.6")
	if err != nil {
		lib, err = dl.Open("libX11.so")
		if err != nil {
			t.Fatalf("X11: %v", err)
		}
	}
	must := func(name string) uintptr {
		p, e := lib.Sym(name)
		if e != nil {
			t.Fatalf("X11 sym %s: %v", name, e)
		}
		return p
	}
	xOpenDisplay := must("XOpenDisplay")
	xDefaultScreen := must("XDefaultScreen")
	xDefaultRootWindow := must("XDefaultRootWindow")
	xBlackPixel := must("XBlackPixel")
	xCreateSimpleWindow := must("XCreateSimpleWindow")
	xStoreName := must("XStoreName")
	xSelectInput := must("XSelectInput")
	xMapWindow := must("XMapWindow")
	xFlush := must("XFlush")
	xDestroyWindow := must("XDestroyWindow")
	xCloseDisplay := must("XCloseDisplay")

	display, _ = vkCall(xOpenDisplay, 0)
	if display == 0 {
		_ = lib.Close()
		t.Fatal("XOpenDisplay failed (is DISPLAY set?)")
	}
	screen, _ := vkCall(xDefaultScreen, display)
	root, _ := vkCall(xDefaultRootWindow, display)
	black, _ := vkCall(xBlackPixel, display, screen)
	window, _ = vkCall(xCreateSimpleWindow, display, root, 0, 0, uintptr(width), uintptr(height), 1, black, black)
	if window == 0 {
		vkCall(xCloseDisplay, display)
		_ = lib.Close()
		t.Fatal("XCreateSimpleWindow failed")
	}
	title := append([]byte("vulkan-x11-test"), 0)
	vkCall(xStoreName, display, window, ptr(unsafe.Pointer(&title[0])))
	const structureNotifyMask = 1 << 17
	vkCall(xSelectInput, display, window, structureNotifyMask)
	vkCall(xMapWindow, display, window)
	vkCall(xFlush, display)

	cleanup = func() {
		vkCall(xDestroyWindow, display, window)
		vkCall(xCloseDisplay, display)
		_ = lib.Close()
	}
	return display, window, cleanup
}

func TestL1ClearAndPresentX11(t *testing.T) {
	display, window, cleanup := createTestX11Window(t, 640, 480)
	defer cleanup()

	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	vi := inst.(*Instance)
	defer vi.destroy()

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{Display: display, Window: window},
	})
	if err != nil {
		t.Fatal(err)
	}
	surf := surface.(*Surface)
	defer surf.Destroy()
	if surf.vkSurface == 0 {
		t.Fatal("nil VkSurfaceKHR")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &hal.RequestAdapterOptions{
		PowerPreference:   "high-performance",
		CompatibleSurface: surface,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("adapter: %s", adapter.Info().Description)

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "l1-x11"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	if err := surf.Configure(dev, "bgra8unorm", 640, 480, 0); err != nil {
		// 部分驱动在 X11 上更偏好 rgba8unorm。
		if err2 := surf.Configure(dev, "rgba8unorm", 640, 480, 0); err2 != nil {
			t.Fatalf("configure: %v / fallback: %v", err, err2)
		}
	}

	for i := 0; i < 30; i++ {
		c := float32(i) / 30
		if err := surf.ClearAndPresent(0.1, 0.2+c*0.5, 0.35, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Log("L1 OK: cleared+presented 30 frames via Vulkan X11 swapchain")
}

func TestCreateXlibSurfaceRequiresHandles(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer inst.(*Instance).destroy()
	_, err = inst.CreateSurface(&hal.SurfaceDescriptor{})
	if err == nil {
		t.Fatal("expected error for missing Display/Window")
	}
	t.Log(fmt.Sprintf("got expected error: %v", err))
}
