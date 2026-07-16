//go:build js

package wasmgpu

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestJ1ClearAndPresent(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{CanvasID: "gpu-j1-canvas"},
	})
	if err != nil {
		t.Fatal(err)
	}
	surf := surface.(*Surface)
	if surf.ctx.IsUndefined() || surf.ctx.IsNull() {
		t.Fatal("nil GPUCanvasContext")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &hal.RequestAdapterOptions{
		PowerPreference: "high-performance",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("adapter: %s / %s", adapter.Info().Vendor, adapter.Info().Description)

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "j1"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	caps := surf.Capabilities()
	format := "bgra8unorm"
	if len(caps.Formats) > 0 {
		format = caps.Formats[0]
	}
	if err := surf.Configure(dev, format, 640, 480, 0x10); err != nil {
		t.Fatal(err)
	}
	if !surf.configured || surf.format == "" {
		t.Fatal("surface not configured")
	}
	t.Logf("configured format=%s size=%dx%d", surf.format, surf.width, surf.height)

	for i := 0; i < 30; i++ {
		c := float32(i) / 30
		if err := surf.ClearAndPresent(0.1, 0.2+c*0.5, 0.35, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Log("J1 OK: cleared+submitted 30 frames via canvas getContext(webgpu)")
}

func TestJ1GetCurrentTextureSize(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{CanvasID: "gpu-j1-size"},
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
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "j1-size"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	if err := surf.Configure(dev, "", 800, 600, 0); err != nil {
		t.Fatal(err)
	}
	tex, status, err := surf.GetCurrentTexture()
	if err != nil {
		t.Fatal(err)
	}
	if status != "success" {
		t.Fatalf("status: %s", status)
	}
	if tex.Width() != 800 || tex.Height() != 600 {
		t.Fatalf("size: %dx%d", tex.Width(), tex.Height())
	}
	if tex.Format() == "" {
		t.Fatal("empty format")
	}
	t.Logf("texture %dx%d format=%s", tex.Width(), tex.Height(), tex.Format())
}
