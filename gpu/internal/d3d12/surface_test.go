//go:build windows

package d3d12

import (
	"context"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

// createTestHWND 为 swapchain 测试创建最小重叠窗口（不依赖 window 包）。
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
	className, _ := syscall.UTF16PtrFromString("gpu_d3d12_surface_test")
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

	title, _ := syscall.UTF16PtrFromString("d3d12-surface-test")
	h, _, err := createWindow.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0x00CF0000, // WS_OVERLAPPEDWINDOW
		100, 100, uintptr(width), uintptr(height),
		0, 0, hInstance, 0,
	)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	return h, func() { destroyWindow.Call(h) }
}

func TestSurfaceSwapchainBackbuffer(t *testing.T) {
	hwnd, cleanup := createTestHWND(t, 640, 480)
	defer cleanup()

	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w1.1"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Label:  "test",
		Handle: hal.SurfaceHandle{HWND: hwnd},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*Surface)
	if err := s.Configure(dev, "bgra8unorm", 640, 480, 0x10); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	defer s.Unconfigure()

	if !s.configured || s.swapchain == nil {
		t.Fatal("swapchain not configured")
	}
	if s.rtvHeap == nil {
		t.Fatal("nil RTV heap")
	}
	for i := 0; i < bufferCount; i++ {
		if s.buffers[i] == nil {
			t.Fatalf("nil backbuffer %d", i)
		}
		if s.rtvs[i].Ptr == 0 {
			t.Fatalf("nil RTV handle %d", i)
		}
	}

	tex, status, err := s.GetCurrentTexture()
	if err != nil {
		t.Fatal(err)
	}
	if status != "success" {
		t.Fatalf("status=%s", status)
	}
	bt := tex.(*Texture)
	if bt.resource == nil {
		t.Fatal("GetCurrentTexture resource is nil")
	}
	if bt.rtv.Ptr == 0 {
		t.Fatal("GetCurrentTexture RTV is nil")
	}
	if bt.Width() != 640 || bt.Height() != 480 {
		t.Fatalf("size %dx%d", bt.Width(), bt.Height())
	}
	if bt.Format() != "bgra8unorm" {
		t.Fatalf("format=%s", bt.Format())
	}
	idx := swapGetCurrentBackBufferIndex(s.swapchain)
	if bt.index != idx {
		t.Fatalf("texture index %d != swap index %d", bt.index, idx)
	}

	t.Logf("W1.1 OK: swapchain+RTV; frameIndex=%d buffers=%d", idx, bufferCount)
}
