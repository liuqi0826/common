//go:build darwin

package metal

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestDrawTriangle30Frames(t *testing.T) {
	_, nsWindow, cleanup := createTestCocoaWindow(t, "metal-triangle", 640, 480)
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

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "m2-triangle"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)

	if err := surf.Configure(dev, "bgra8unorm", 640, 480, 0); err != nil {
		t.Fatal(err)
	}
	if surf.layer == 0 {
		t.Fatal("nil CAMetalLayer")
	}

	pipeline, err := d.createTrianglePipeline(surf.format)
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Destroy()
	if pipeline.pso == 0 {
		t.Fatal("nil MTLRenderPipelineState")
	}

	const frames = 30
	for i := 0; i < frames; i++ {
		if err := surf.drawTriangleAndPresent(pipeline, 0.05, 0.05, 0.1, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Logf("M2 OK: drew WGSL→MSL triangle for %d frames", frames)
}
