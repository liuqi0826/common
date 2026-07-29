//go:build windows

package webgpu_test

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

// TestMultisampleResolveTriangle 绘制到 4x MSAA 颜色目标并 resolve
// 到交换链后缓冲。
func TestMultisampleResolveTriangle(t *testing.T) {
	win := &window.Window{}
	if err := win.Constructor(window.Config{Title: "n17-msaa", Width: 320, Height: 240}); err != nil {
	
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
	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n17-msaa"})
	if err != nil {
		t.Fatal(err)
	}
	defer device.Destroy()

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: `
@vertex
fn vs_main(@builtin(vertex_index) vi: u32) -> @builtin(position) vec4f {
  var pos = array<vec2f, 3>(vec2f(0.0, 0.5), vec2f(-0.5, -0.5), vec2f(0.5, -0.5));
  return vec4f(pos[vi], 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f { return vec4f(0.1, 0.7, 1.0, 1.0); }
`})
	if err != nil {
		t.Fatal(err)
	}
	pipeline, err := device.CreateRenderPipeline(&webgpu.RenderPipelineDescriptor{
		Vertex:    webgpu.VertexState{Module: shader, EntryPoint: "vs_main"},
		Primitive: webgpu.PrimitiveState{Topology: webgpu.PrimitiveTopologyTriangleList},
		Fragment: &webgpu.FragmentState{
			Module: shader, EntryPoint: "fs_main",
			Targets: []webgpu.ColorTargetState{{Format: webgpu.TextureFormatBGRA8Unorm, WriteMask: webgpu.ColorWriteAll}},
		},
		Multisample: webgpu.MultisampleState{Count: 4, Mask: 0xffffffff},
	})
	if err != nil {
		t.Fatal(err)
	}

	surface, err := inst.CreateSurface(win.SurfaceDescriptor())
	if err != nil {
		t.Fatal(err)
	}
	w, h := win.Size()
	uw, uh := uint32(w), uint32(h)
	if err := surface.Configure(&webgpu.SurfaceConfiguration{
		Device: device, Format: webgpu.TextureFormatBGRA8Unorm,
		Usage: webgpu.TextureUsageRenderAttachment, Width: uw, Height: uh,
	}); err != nil {
		t.Fatal(err)
	}

	msaa, err := device.CreateTexture(&webgpu.TextureDescriptor{
		Size:   webgpu.Extent3D{Width: uw, Height: uh, DepthOrArrayLayers: 1},
		Format: webgpu.TextureFormatBGRA8Unorm, Usage: webgpu.TextureUsageRenderAttachment,
		Dimension: webgpu.TextureDimension2D, SampleCount: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer msaa.Destroy()
	if msaa.SampleCount() != 4 {
		t.Fatalf("SampleCount=%d want 4", msaa.SampleCount())
	}
	msaaView, err := msaa.CreateView(nil)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		_ = win.PollEvents(nil)
		st, err := surface.GetCurrentTexture()
		if err != nil {
			t.Fatal(err)
		}
		resolveView, err := st.Texture.CreateView(nil)
		if err != nil {
			t.Fatal(err)
		}
		enc, err := device.CreateCommandEncoder(nil)
		if err != nil {
			t.Fatal(err)
		}
		pass := enc.BeginRenderPass(&webgpu.RenderPassDescriptor{
			ColorAttachments: []webgpu.RenderPassColorAttachment{{
				View: msaaView, ResolveTarget: resolveView,
				LoadOp: webgpu.LoadOpClear, StoreOp: webgpu.StoreOpDiscard,
				ClearValue: webgpu.Color{R: 0.05, G: 0.05, B: 0.12, A: 1},
			}},
		})
		pass.SetPipeline(pipeline)
		pass.Draw(3, 1, 0, 0)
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
	t.Log("N17 OK: MSAA4 resolve triangle x10")
}
