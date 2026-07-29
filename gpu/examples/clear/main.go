package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
	"github.com/liuqi0826/common/system/window"
)

func main() {
	win := &window.Window{}
	if err := win.Constructor(window.Config{
		Title:  "gpu clear",
		Width:  800,
		Height: 600,
	}); err != nil {
	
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
	info := adapter.Info()
	fmt.Printf("adapter: %s / %s (%s)\n", info.Vendor, info.Device, info.BackendType)

	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "clear"})
	if err != nil {
		log.Fatal(err)
	}
	defer device.Destroy()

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
	for frames < 120 {
		for _, ev := range win.PollEvents(nil) {
			switch e := ev.(type) {
			case window.CloseEvent:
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
				ClearValue: webgpu.Color{R: 0.1, G: 0.2, B: 0.3, A: 1},
			}},
		})
		pass.End()
		cmd, err := enc.Finish(nil)
		if err != nil {
			log.Fatal(err)
		}
		device.Queue().Submit(cmd)
		_ = surface.Present()
		frames++
	}
	fmt.Println("cleared", frames, "frames")
}
