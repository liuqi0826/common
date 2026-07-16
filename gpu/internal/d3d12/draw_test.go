//go:build windows

package d3d12

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestDrawTriangle60Frames(t *testing.T) {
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
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w2.2"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)

	pipeline, err := d.createTrianglePipeline(dxgiFormatB8G8R8A8Unorm)
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Destroy()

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

	const frames = 60
	for i := 0; i < frames; i++ {
		if err := s.drawTriangleAndPresent(pipeline, 0.05, 0.05, 0.1, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Logf("W2.2 OK: drew triangle for %d frames; fenceValue=%d", frames, d.fenceValue)
}
