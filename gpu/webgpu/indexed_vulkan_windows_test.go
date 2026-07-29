//go:build windows

package webgpu_test

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

func TestIndexedTriangleVulkan(t *testing.T) {
	prev := os.Getenv("GPU_BACKEND")
	_ = os.Setenv("GPU_BACKEND", "vulkan")
	t.Cleanup(func() { _ = os.Setenv("GPU_BACKEND", prev) })

	win := &window.Window{}
	if err := win.Constructor(window.Config{Title: "n9-indexed-vulkan", Width: 640, Height: 480}); err != nil {
	
		t.Fatal(err)
	}
	window.DefaultManager().Attach(win)
	defer win.Close()
	if desc := win.SurfaceDescriptor(); desc != nil && desc.Handle.HWND != 0 {
		syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(desc.Handle.HWND, 5)
	}

	inst, err := webgpu.CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &webgpu.RequestAdapterOptions{
		PowerPreference: webgpu.PowerPreferenceHighPerformance,
	})
	if err != nil {
		t.Fatal(err)
	}
	info := adapter.Info()
	if info.BackendType != webgpu.BackendVulkan {
		t.Fatalf("expected vulkan backend, got %s (%s)", info.BackendType, info.Description)
	}
	t.Logf("adapter: %s (%s)", info.Description, info.BackendType)

	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n9"})
	if err != nil {
		t.Fatal(err)
	}
	defer device.Destroy()

	positions := []float32{
		-0.5, 0.5,
		0.5, 0.5,
		-0.5, -0.5,
		0.5, -0.5,
	}
	vraw := make([]byte, len(positions)*4)
	for i, v := range positions {
		binary.LittleEndian.PutUint32(vraw[i*4:], math.Float32bits(v))
	}
	vbo, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  uint64(len(vraw)),
		Usage: webgpu.BufferUsageVertex | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer vbo.Destroy()
	if err := device.Queue().WriteBuffer(vbo, 0, vraw); err != nil {
		t.Fatal(err)
	}

	indices := []uint16{0, 2, 1, 1, 2, 3}
	iraw := make([]byte, len(indices)*2)
	for i, v := range indices {
		binary.LittleEndian.PutUint16(iraw[i*2:], v)
	}
	ibo, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  uint64(len(iraw)),
		Usage: webgpu.BufferUsageIndex | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ibo.Destroy()
	if err := device.Queue().WriteBuffer(ibo, 0, iraw); err != nil {
		t.Fatal(err)
	}

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: `
@vertex
fn vs_main(@location(0) pos: vec2f) -> @builtin(position) vec4f {
  return vec4f(pos, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(0.2, 0.55, 0.95, 1.0);
}
`})
	if err != nil {
		t.Fatal(err)
	}
	pipeline, err := device.CreateRenderPipeline(&webgpu.RenderPipelineDescriptor{
		Vertex: webgpu.VertexState{
			Module: shader, EntryPoint: "vs_main",
			Buffers: []webgpu.VertexBufferLayout{{
				ArrayStride: 8,
				StepMode:    webgpu.VertexStepModeVertex,
				Attributes: []webgpu.VertexAttribute{{
					Format: webgpu.VertexFormatFloat32x2, Offset: 0, ShaderLocation: 0,
				}},
			}},
		},
		Primitive: webgpu.PrimitiveState{Topology: webgpu.PrimitiveTopologyTriangleList},
		Fragment: &webgpu.FragmentState{
			Module: shader, EntryPoint: "fs_main",
			Targets: []webgpu.ColorTargetState{{Format: webgpu.TextureFormatBGRA8Unorm, WriteMask: webgpu.ColorWriteAll}},
		},
		Multisample: webgpu.MultisampleState{Count: 1, Mask: 0xffffffff},
	})
	if err != nil {
		t.Fatal(err)
	}

	surface, err := inst.CreateSurface(win.SurfaceDescriptor())
	if err != nil {
		t.Fatal(err)
	}
	w, h := win.Size()
	if err := surface.Configure(&webgpu.SurfaceConfiguration{
		Device: device, Format: webgpu.TextureFormatBGRA8Unorm,
		Usage: webgpu.TextureUsageRenderAttachment, Width: uint32(w), Height: uint32(h),
	}); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 30; i++ {
		_ = win.PollEvents(nil)
		st, err := surface.GetCurrentTexture()
		if err != nil {
			t.Fatal(err)
		}
		view, err := st.Texture.CreateView(nil)
		if err != nil {
			t.Fatal(err)
		}
		enc, err := device.CreateCommandEncoder(nil)
		if err != nil {
			t.Fatal(err)
		}
		pass := enc.BeginRenderPass(&webgpu.RenderPassDescriptor{
			ColorAttachments: []webgpu.RenderPassColorAttachment{{
				View: view, LoadOp: webgpu.LoadOpClear, StoreOp: webgpu.StoreOpStore,
				ClearValue: webgpu.Color{R: 0.05, G: 0.05, B: 0.12, A: 1},
			}},
		})
		pass.SetPipeline(pipeline)
		pass.SetVertexBuffer(0, vbo, 0, uint64(len(vraw)))
		pass.SetIndexBuffer(ibo, webgpu.IndexFormatUint16, 0, uint64(len(iraw)))
		pass.DrawIndexed(6, 1, 0, 0, 0)
		pass.End()
		cmd, err := enc.Finish(nil)
		if err != nil {
			t.Fatal(err)
		}
		device.Queue().Submit(cmd)
		if err := surface.Present(); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("N9 OK: Vulkan indexed quad x30")
}
