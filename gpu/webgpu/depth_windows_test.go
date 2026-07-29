//go:build windows

package webgpu_test

import (
	"context"
	"encoding/binary"
	"math"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

// TestDepthRejectFarTriangle：清空 depth=1，compare less 并写入。
// 近三角（z=0.25）通过并写入深度；远三角（z=0.75）
// 深度测试失败（遮挡查询 samples == 0）。
func TestDepthRejectFarTriangle(t *testing.T) {
	win := &window.Window{}
	if err := win.Constructor(window.Config{Title: "n15-depth", Width: 320, Height: 240}); err != nil {
	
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
	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n15-depth"})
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

	// 交错 xy + z；先近 z=0.25，后远 z=0.75（相同 xy）。
	verts := []float32{
		0.0, 0.5, 0.25,
		-0.5, -0.5, 0.25,
		0.5, -0.5, 0.25,
		0.0, 0.5, 0.75,
		-0.5, -0.5, 0.75,
		0.5, -0.5, 0.75,
	}
	raw := make([]byte, len(verts)*4)
	for i, v := range verts {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	vbo, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  uint64(len(raw)),
		Usage: webgpu.BufferUsageVertex | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer vbo.Destroy()
	if err := device.Queue().WriteBuffer(vbo, 0, raw); err != nil {
		t.Fatal(err)
	}

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: `
@vertex
fn vs_main(@location(0) pos: vec2f, @location(1) z: f32) -> @builtin(position) vec4f {
  return vec4f(pos, z, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f { return vec4f(1.0, 0.2, 0.1, 1.0); }
`})
	if err != nil {
		t.Fatal(err)
	}
	pipeline, err := device.CreateRenderPipeline(&webgpu.RenderPipelineDescriptor{
		Vertex: webgpu.VertexState{
			Module: shader, EntryPoint: "vs_main",
			Buffers: []webgpu.VertexBufferLayout{{
				ArrayStride: 12,
				StepMode:    webgpu.VertexStepModeVertex,
				Attributes: []webgpu.VertexAttribute{
					{Format: webgpu.VertexFormatFloat32x2, Offset: 0, ShaderLocation: 0},
					{Format: webgpu.VertexFormatFloat32, Offset: 8, ShaderLocation: 1},
				},
			}},
		},
		Primitive: webgpu.PrimitiveState{Topology: webgpu.PrimitiveTopologyTriangleList},
		DepthStencil: &webgpu.DepthStencilState{
			Format:            webgpu.TextureFormatDepth32Float,
			DepthWriteEnabled: true,
			DepthCompare:      webgpu.CompareFunctionLess,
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

	depthTex, err := device.CreateTexture(&webgpu.TextureDescriptor{
		Size:        webgpu.Extent3D{Width: uw, Height: uh, DepthOrArrayLayers: 1},
		Format:      webgpu.TextureFormatDepth32Float,
		Usage:       webgpu.TextureUsageRenderAttachment,
		Dimension:   webgpu.TextureDimension2D,
		SampleCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer depthTex.Destroy()
	depthView, err := depthTex.CreateView(nil)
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
			View:            depthView,
			DepthLoadOp:     webgpu.LoadOpClear,
			DepthStoreOp:    webgpu.StoreOpStore,
			DepthClearValue: 1.0,
		},
		OcclusionQuerySet: qs,
	})
	pass.SetPipeline(pipeline)
	pass.SetVertexBuffer(0, vbo, 0, uint64(len(raw)))
	// 先画近处：写入 depth 0.25。
	pass.Draw(3, 1, 0, 0)
	// 遮挡下画远处：应深度失败（0.75 !< 0.25）。
	pass.BeginOcclusionQuery(0)
	pass.Draw(3, 1, 3, 0)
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
		t.Fatalf("far triangle occlusion samples=%d; want 0 (depth reject)", samples)
	}
	t.Log("N15 OK: depth reject far triangle (occlusion=0)")
}
