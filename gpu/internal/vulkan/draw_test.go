//go:build windows

package vulkan

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestDrawTriangle30Frames(t *testing.T) {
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

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "l2-triangle"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)

	if err := surf.Configure(dev, "bgra8unorm", 640, 480, 0); err != nil {
		t.Fatal(err)
	}

	pipeline, err := d.createTrianglePipeline(surf.renderPass)
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Destroy()
	if pipeline.pipeline == 0 {
		t.Fatal("nil VkPipeline")
	}

	const frames = 30
	for i := 0; i < frames; i++ {
		if err := surf.drawTriangleAndPresent(pipeline, 0.05, 0.05, 0.1, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Logf("L2 OK: drew WGSL→SPIR-V triangle for %d frames", frames)
}
