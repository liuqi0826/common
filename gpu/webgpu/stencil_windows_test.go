//go:build windows

package webgpu_test

import (
	"context"
	"encoding/binary"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

// TestStencilRejectWrongRef：清空 stencil=0，用 replace 写入 stencil=1，
// 再在遮挡查询下以 stencil equal + ref=0 绘制 → samples==0。
func TestStencilRejectWrongRef(t *testing.T) {
	win := &window.Window{}
	if err := win.Constructor(window.Config{Title: "n16-stencil", Width: 320, Height: 240}); err != nil {
	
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
	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n16-stencil"})
	if err != nil {
		t.Fatal(err)
	}
	defer device.Destroy()

	qs, err := device.CreateQuerySet(&webgpu.QuerySetDescriptor{
		Type: webgpu.QueryTypeOcclusion, Count: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer qs.Destroy()
	resolve, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size: 8, Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageQueryResolve,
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
fn fs_main() -> @location(0) vec4f { return vec4f(0.2, 0.8, 0.3, 1.0); }
`})
	if err != nil {
		t.Fatal(err)
	}

	mkPipe := func(compare webgpu.CompareFunction, passOp webgpu.StencilOperation) webgpu.RenderPipeline {
		face := webgpu.StencilFaceState{
			Compare: compare, FailOp: webgpu.StencilOperationKeep,
			DepthFailOp: webgpu.StencilOperationKeep, PassOp: passOp,
		}
		p, err := device.CreateRenderPipeline(&webgpu.RenderPipelineDescriptor{
			Vertex:    webgpu.VertexState{Module: shader, EntryPoint: "vs_main"},
			Primitive: webgpu.PrimitiveState{Topology: webgpu.PrimitiveTopologyTriangleList},
			DepthStencil: &webgpu.DepthStencilState{
				Format:            webgpu.TextureFormatDepth24PlusStencil8,
				DepthWriteEnabled: false,
				DepthCompare:      webgpu.CompareFunctionAlways,
				StencilFront:      face,
				StencilBack:       face,
				StencilReadMask:   0xff,
				StencilWriteMask:  0xff,
			},
			Fragment: &webgpu.FragmentState{
				Module: shader, EntryPoint: "fs_main",
				Targets: []webgpu.ColorTargetState{{Format: webgpu.TextureFormatBGRA8Unorm, WriteMask: webgpu.ColorWriteAll}},
			},
			Multisample: webgpu.MultisampleState{Count: 1, Mask: 0xffffffff},
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	writePipe := mkPipe(webgpu.CompareFunctionAlways, webgpu.StencilOperationReplace)
	testPipe := mkPipe(webgpu.CompareFunctionEqual, webgpu.StencilOperationKeep)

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

	dsTex, err := device.CreateTexture(&webgpu.TextureDescriptor{
		Size:   webgpu.Extent3D{Width: uw, Height: uh, DepthOrArrayLayers: 1},
		Format: webgpu.TextureFormatDepth24PlusStencil8, Usage: webgpu.TextureUsageRenderAttachment,
		Dimension: webgpu.TextureDimension2D, SampleCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer dsTex.Destroy()
	dsView, err := dsTex.CreateView(nil)
	if err != nil {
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
		DepthStencilAttachment: &webgpu.RenderPassDepthStencilAttachment{
			View:        dsView,
			DepthLoadOp: webgpu.LoadOpClear, DepthStoreOp: webgpu.StoreOpStore, DepthClearValue: 1,
			StencilLoadOp: webgpu.LoadOpClear, StencilStoreOp: webgpu.StoreOpStore, StencilClearValue: 0,
		},
		OcclusionQuerySet: qs,
	})
	// 写入 stencil = 1。
	pass.SetPipeline(writePipe)
	pass.SetStencilReference(1)
	pass.Draw(3, 1, 0, 0)
	// 使用错误 ref=0 测试 → stencil equal 失败。
	pass.SetPipeline(testPipe)
	pass.SetStencilReference(0)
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
	if samples != 0 {
		t.Fatalf("stencil reject samples=%d; want 0", samples)
	}
	t.Log("N16 OK: stencil reject wrong ref (occlusion=0)")
}
