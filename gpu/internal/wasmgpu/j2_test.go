//go:build js

package wasmgpu

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const triangleWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) vi: u32) -> @builtin(position) vec4f {
  var pos = array<vec2f, 3>(vec2f(0.0, 0.5), vec2f(-0.5, -0.5), vec2f(0.5, -0.5));
  return vec4f(pos[vi], 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f { return vec4f(1.0, 0.2, 0.1, 1.0); }
`

func TestJ2DrawTriangle30Frames(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{CanvasID: "gpu-j2-canvas"},
	})
	if err != nil {
		t.Fatal(err)
	}
	surf := surface.(*Surface)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &hal.RequestAdapterOptions{
		PowerPreference: "high-performance",
	})
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "j2"})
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

	shader, err := dev.CreateShaderModule(triangleWGSL)
	if err != nil {
		t.Fatal(err)
	}
	pipeline, err := dev.CreateRenderPipeline(&hal.RenderPipelineDescriptor{
		VertexModule:   shader,
		VertexEntry:    "vs_main",
		FragmentModule: shader,
		FragmentEntry:  "fs_main",
		Topology:       "triangle-list",
		TargetFormat:   format,
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 30; i++ {
		if err := surf.DrawTriangleAndPresent(pipeline, 0.05, 0.05, 0.12, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Log("J2 OK: drew triangle x30 via createRenderPipeline + draw")
}
