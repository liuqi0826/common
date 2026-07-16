//go:build windows

package d3d12

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestSurfaceResizeThenClear(t *testing.T) {
	hwnd, cleanup := createTestHWND(t, 640, 480)
	defer cleanup()
	syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(hwnd, 5)

	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w1.3"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{HWND: hwnd},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*Surface)
	if err := s.Configure(dev, "bgra8unorm", 640, 480, 0x10); err != nil {
		t.Fatal(err)
	}
	defer s.Unconfigure()

	swapBefore := s.swapchain
	for i := 0; i < 5; i++ {
		if err := s.clearAndPresent(0.2, 0.1, 0.4, 1); err != nil {
			t.Fatalf("pre-resize frame %d: %v", i, err)
		}
	}

	sizes := [][2]uint32{{800, 600}, {320, 240}, {1024, 768}, {640, 480}}
	for _, sz := range sizes {
		if err := s.Configure(dev, "bgra8unorm", sz[0], sz[1], 0x10); err != nil {
			t.Fatalf("Configure resize %dx%d: %v", sz[0], sz[1], err)
		}
		if s.swapchain != swapBefore {
			t.Fatal("expected ResizeBuffers to keep the same swapchain object")
		}
		if s.width != sz[0] || s.height != sz[1] {
			t.Fatalf("size after resize: %dx%d want %dx%d", s.width, s.height, sz[0], sz[1])
		}
		for i := 0; i < bufferCount; i++ {
			if s.buffers[i] == nil || s.rtvs[i].Ptr == 0 {
				t.Fatalf("missing backbuffer/RTV after resize to %dx%d idx=%d", sz[0], sz[1], i)
			}
		}
		tex, _, err := s.GetCurrentTexture()
		if err != nil {
			t.Fatal(err)
		}
		if tex.Width() != sz[0] || tex.Height() != sz[1] {
			t.Fatalf("GetCurrentTexture size %dx%d", tex.Width(), tex.Height())
		}
		for i := 0; i < 10; i++ {
			if err := s.clearAndPresent(0.1, 0.5, 0.2, 1); err != nil {
				t.Fatalf("post-resize %dx%d frame %d: %v", sz[0], sz[1], i, err)
			}
		}
	}

	// 无操作的 resize 应成功。
	if err := s.Configure(dev, "bgra8unorm", 640, 480, 0x10); err != nil {
		t.Fatal(err)
	}

	t.Logf("W1.3 OK: ResizeBuffers through %d sizes; fenceValue=%d", len(sizes), dev.(*Device).fenceValue)
}
