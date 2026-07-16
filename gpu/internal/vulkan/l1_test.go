//go:build windows

package vulkan

import (
	"context"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

// createTestHWND 创建最小的重叠窗口（不引用 window 包，避免循环导入）。
func createTestHWND(t *testing.T, width, height int32) (hwnd uintptr, cleanup func()) {
	t.Helper()
	user32 := syscall.NewLazyDLL("user32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	registerClass := user32.NewProc("RegisterClassExW")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	defWindowProc := user32.NewProc("DefWindowProcW")
	loadCursor := user32.NewProc("LoadCursorW")
	getModule := kernel32.NewProc("GetModuleHandleW")

	wndProc := syscall.NewCallback(func(h syscall.Handle, msg uint32, w, l uintptr) uintptr {
		r, _, _ := defWindowProc.Call(uintptr(h), uintptr(msg), w, l)
		return r
	})

	hInstance, _, _ := getModule.Call(0)
	className, _ := syscall.UTF16PtrFromString("gpu_vulkan_surface_test")
	cursor, _, _ := loadCursor.Call(0, 32512)
	type wndClassExW struct {
		size, style                        uint32
		wndProc                            uintptr
		clsExtra, wndExtra                 int32
		instance, icon, cursor, background syscall.Handle
		menuName, className                *uint16
		iconSm                             syscall.Handle
	}
	wc := wndClassExW{
		size:      uint32(unsafe.Sizeof(wndClassExW{})),
		wndProc:   wndProc,
		instance:  syscall.Handle(hInstance),
		cursor:    syscall.Handle(cursor),
		className: className,
	}
	_, _, _ = registerClass.Call(uintptr(unsafe.Pointer(&wc)))

	title, _ := syscall.UTF16PtrFromString("vulkan-surface-test")
	h, _, err := createWindow.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0x00CF0000,
		100, 100, uintptr(width), uintptr(height),
		0, 0, hInstance, 0,
	)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	return h, func() { destroyWindow.Call(h) }
}

func TestL1ClearAndPresent(t *testing.T) {
	hwnd, cleanup := createTestHWND(t, 640, 480)
	defer cleanup()
	syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(hwnd, 5)

	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	vi := inst.(*Instance)
	defer vi.destroy()

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{HWND: hwnd},
	})
	if err != nil {
		t.Fatal(err)
	}
	surf := surface.(*Surface)
	defer surf.Destroy()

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

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "l1"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	if err := surf.Configure(dev, "bgra8unorm", 640, 480, 0); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 30; i++ {
		c := float32(i) / 30
		if err := surf.ClearAndPresent(0.1, 0.2+c*0.5, 0.35, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Log("L1 OK: cleared+presented 30 frames via Vulkan Win32 swapchain")
}
