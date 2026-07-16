//go:build js

package wasmgpu

import (
	"context"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestJ3UniformBindGroupTriangle(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{CanvasID: "gpu-j3-canvas"},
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
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "j3"})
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

	positions := []float32{0.0, 0.5, -0.5, -0.5, 0.5, -0.5}
	raw := make([]byte, len(positions)*4)
	for i, v := range positions {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	vbo, err := dev.CreateBuffer(uint64(len(raw)), 0x0020|0x0008, false) // VERTEX|COPY_DST
	if err != nil {
		t.Fatal(err)
	}
	if err := dev.Queue().WriteBuffer(vbo, 0, raw); err != nil {
		t.Fatal(err)
	}

	color := []float32{0.1, 0.75, 0.65, 1.0}
	ubRaw := make([]byte, 16)
	for i, v := range color {
		binary.LittleEndian.PutUint32(ubRaw[i*4:], math.Float32bits(v))
	}
	ubo, err := dev.CreateBuffer(16, 0x0040|0x0008, false) // UNIFORM|COPY_DST
	if err != nil {
		t.Fatal(err)
	}
	if err := dev.Queue().WriteBuffer(ubo, 0, ubRaw); err != nil {
		t.Fatal(err)
	}

	bgl, err := dev.CreateBindGroupLayout([]hal.BindGroupLayoutEntry{{
		Binding: 0, Visibility: 0x2, BufferType: "uniform", // FRAGMENT
	}})
	if err != nil {
		t.Fatal(err)
	}
	pl, err := dev.CreatePipelineLayout([]hal.BindGroupLayout{bgl})
	if err != nil {
		t.Fatal(err)
	}
	bg, err := dev.CreateBindGroup(bgl, []hal.BindGroupEntry{{
		Binding: 0, Buffer: ubo, Offset: 0, Size: 16,
	}})
	if err != nil {
		t.Fatal(err)
	}

	shader, err := dev.CreateShaderModule(`
@group(0) @binding(0) var<uniform> color: vec4f;
@vertex
fn vs_main(@location(0) pos: vec2f) -> @builtin(position) vec4f {
  return vec4f(pos, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f { return color; }
`)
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
		Layout:         pl,
		VertexBuffers: []hal.VertexBufferLayout{{
			ArrayStride: 8,
			StepMode:    "vertex",
			Attributes: []hal.VertexAttribute{{
				Format: "float32x2", Offset: 0, ShaderLocation: 0,
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 30; i++ {
		tex, _, err := surf.GetCurrentTexture()
		if err != nil {
			t.Fatalf("frame %d get texture: %v", i, err)
		}
		view, err := tex.CreateView()
		if err != nil {
			t.Fatal(err)
		}
		enc, err := dev.CreateCommandEncoder()
		if err != nil {
			t.Fatal(err)
		}
		pass := enc.BeginRenderPass([]hal.TextureView{view}, 0.05, 0.05, 0.12, 1, true, nil, 0, false, 0, false, nil)
		pass.SetPipeline(pipeline)
		pass.SetBindGroup(0, bg, nil)
		pass.SetVertexBuffer(0, vbo, 0, 0)
		pass.Draw(3, 1, 0, 0)
		pass.End()
		cmd, err := enc.Finish()
		if err != nil {
			t.Fatal(err)
		}
		dev.Queue().Submit(cmd)
		if err := surf.Present(); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("J3 OK: uniform bind group triangle x30")
}
