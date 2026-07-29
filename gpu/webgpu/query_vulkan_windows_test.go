//go:build windows

package webgpu_test

import (
	"context"
	"encoding/binary"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

func TestOcclusionQueryResolveVulkan(t *testing.T) {
	prev := os.Getenv("GPU_BACKEND")
	_ = os.Setenv("GPU_BACKEND", "vulkan")
	t.Cleanup(func() { _ = os.Setenv("GPU_BACKEND", prev) })

	win := &window.Window{}
	if err := win.Constructor(window.Config{Title: "n18-vk-query", Width: 320, Height: 240}); err != nil {
	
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
	if info := adapter.Info(); info.BackendType != webgpu.BackendVulkan {
		t.Fatalf("expected vulkan, got %s", info.BackendType)
	}
	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n18-vk-query"})
	if err != nil {
		t.Fatal(err)
	}
	defer device.Destroy()

	qs, err := device.CreateQuerySet(&webgpu.QuerySetDescriptor{
		Type:  webgpu.QueryTypeOcclusion,
		Count: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer qs.Destroy()

	resolve, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  8,
		Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageQueryResolve,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer resolve.Destroy()

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: `
@vertex
fn vs_main(@builtin(vertex_index) vi: u32) -> @builtin(position) vec4f {
  var pos = array<vec2f, 3>(vec2f(0.0, 0.5), vec2f(-0.5, -0.5), vec2f(0.5, -0.5));
  return vec4f(pos[vi], 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f { return vec4f(1.0, 0.2, 0.1, 1.0); }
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
		OcclusionQuerySet: qs,
	})
	pass.SetPipeline(pipeline)
	pass.BeginOcclusionQuery(0)
	pass.Draw(3, 1, 0, 0)
	pass.EndOcclusionQuery()
	pass.End()
	enc.ResolveQuerySet(qs, 0, 1, resolve, 0)
	cmd, err := enc.Finish(nil)
	if err != nil {
		t.Fatal(err)
	}
	device.Queue().Submit(cmd)
	if err := surface.Present(); err != nil {
		t.Fatal(err)
	}

	if err := resolve.MapAsync(ctx, webgpu.MapModeRead, 0, 8); err != nil {
		t.Fatal(err)
	}
	data, err := resolve.GetMappedRange(0, 8)
	if err != nil {
		t.Fatal(err)
	}
	samples := binary.LittleEndian.Uint64(data)
	_ = resolve.Unmap()
	if samples == 0 {
		t.Fatal("occlusion query returned 0 samples; expected visible triangle")
	}
	t.Logf("N18 OK: vulkan occlusion resolve samples=%d", samples)
}
