package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

// 顶点缓冲区三角形：位置来自 @location(0)，而非 vertex_index。
const shaderWGSL = `
@vertex
fn vs_main(@location(0) pos: vec2f) -> @builtin(position) vec4f {
  return vec4f(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(1.0, 0.2, 0.1, 1.0);
}
`

func main() {
	win := &window.Window{}
	if err := win.Constructor(window.Config{Title: "gpu vertex", Width: 800, Height: 600}); err != nil {
	
		log.Fatal(err)
	}
	window.DefaultManager().Attach(win)
	defer win.Close()

	inst, err := webgpu.CreateInstance(nil)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, &webgpu.RequestAdapterOptions{
		PowerPreference: webgpu.PowerPreferenceHighPerformance,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("adapter: %s (%s)\n", adapter.Info().Description, adapter.Info().BackendType)

	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "vertex"})
	if err != nil {
		log.Fatal(err)
	}
	defer device.Destroy()

	positions := []float32{
		0.0, 0.5,
		-0.5, -0.5,
		0.5, -0.5,
	}
	raw := make([]byte, len(positions)*4)
	for i, v := range positions {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(v))
	}
	vbo, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  uint64(len(raw)),
		Usage: webgpu.BufferUsageVertex | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer vbo.Destroy()
	if err := device.Queue().WriteBuffer(vbo, 0, raw); err != nil {
		log.Fatal(err)
	}

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: shaderWGSL})
	if err != nil {
		log.Fatal(err)
	}
	pipeline, err := device.CreateRenderPipeline(&webgpu.RenderPipelineDescriptor{
		Label: "vertex",
		Vertex: webgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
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
			Module:     shader,
			EntryPoint: "fs_main",
			Targets: []webgpu.ColorTargetState{{
				Format:    webgpu.TextureFormatBGRA8Unorm,
				WriteMask: webgpu.ColorWriteAll,
			}},
		},
		Multisample: webgpu.MultisampleState{Count: 1, Mask: 0xffffffff},
	})
	if err != nil {
		log.Fatal(err)
	}

	surface, err := inst.CreateSurface(win.SurfaceDescriptor())
	if err != nil {
		log.Fatal(err)
	}
	w, h := win.Size()
	if err := surface.Configure(&webgpu.SurfaceConfiguration{
		Device: device,
		Format: webgpu.TextureFormatBGRA8Unorm,
		Usage:  webgpu.TextureUsageRenderAttachment,
		Width:  uint32(w),
		Height: uint32(h),
	}); err != nil {
		log.Fatal(err)
	}

	frames := 0
	for frames < 180 {
		for _, ev := range win.PollEvents(nil) {
			switch e := ev.(type) {
			case window.CloseEvent:
				fmt.Println("drew", frames, "frames")
				return
			case window.ResizeEvent:
				_ = surface.Configure(&webgpu.SurfaceConfiguration{
					Device: device,
					Format: webgpu.TextureFormatBGRA8Unorm,
					Usage:  webgpu.TextureUsageRenderAttachment,
					Width:  uint32(e.Width),
					Height: uint32(e.Height),
				})
			}
		}

		st, err := surface.GetCurrentTexture()
		if err != nil {
			log.Fatal(err)
		}
		view, err := st.Texture.CreateView(nil)
		if err != nil {
			log.Fatal(err)
		}
		enc, err := device.CreateCommandEncoder(nil)
		if err != nil {
			log.Fatal(err)
		}
		pass := enc.BeginRenderPass(&webgpu.RenderPassDescriptor{
			ColorAttachments: []webgpu.RenderPassColorAttachment{{
				View:       view,
				LoadOp:     webgpu.LoadOpClear,
				StoreOp:    webgpu.StoreOpStore,
				ClearValue: webgpu.Color{R: 0.05, G: 0.05, B: 0.12, A: 1},
			}},
		})
		pass.SetPipeline(pipeline)
		pass.SetVertexBuffer(0, vbo, 0, uint64(len(raw)))
		pass.Draw(3, 1, 0, 0)
		pass.End()
		cmd, err := enc.Finish(nil)
		if err != nil {
			log.Fatal(err)
		}
		device.Queue().Submit(cmd)
		if err := surface.Present(); err != nil {
			log.Fatal(err)
		}
		frames++
	}
	fmt.Println("drew", frames, "frames")
}
