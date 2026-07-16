//go:build windows

package d3d12

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestDepthTextureClear(t *testing.T) {
	hwnd, cleanup := createTestHWND(t, 320, 240)
	defer cleanup()
	syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(hwnd, 5)

	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	devH, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "n15-hal"})
	if err != nil {
		t.Fatal(err)
	}
	defer devH.Destroy()
	dev := devH.(*Device)

	depth, err := dev.CreateTexture(320, 240, 1, 1, 1, "2d", "depth32float", 0x10)
	if err != nil {
		t.Fatal(err)
	}
	defer depth.Destroy()
	dt := depth.(*Texture)
	if dt.resource == nil || dt.dsv.Ptr == 0 || dt.dsvHeap == nil {
		t.Fatalf("depth texture incomplete: res=%v dsv=%#x heap=%v", dt.resource, dt.dsv.Ptr, dt.dsvHeap)
	}
	t.Logf("step1 create depth OK dsv=%#x", dt.dsv.Ptr)

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{HWND: hwnd},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*Surface)
	if err := s.Configure(devH, "bgra8unorm", 320, 240, 0x10); err != nil {
		t.Fatal(err)
	}
	defer s.Unconfigure()

	pipeline, err := dev.createTrianglePipeline(dxgiFormatB8G8R8A8Unorm)
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Destroy()

	tex, _, err := s.GetCurrentTexture()
	if err != nil {
		t.Fatal(err)
	}
	view, err := tex.CreateView()
	if err != nil {
		t.Fatal(err)
	}
	dview, err := depth.CreateView()
	if err != nil {
		t.Fatal(err)
	}

	enc, err := dev.CreateCommandEncoder()
	if err != nil {
		t.Fatal(err)
	}
	t.Log("step2 begin pass with depth clear")
	pass := enc.BeginRenderPass([]hal.TextureView{view}, 0.1, 0.2, 0.3, 1, true, dview, 1.0, true, 0, false, nil)
	t.Log("step3 set pipeline + draw")
	pass.SetPipeline(&RenderPipeline{pipeline: pipeline})
	pass.Draw(3, 1, 0, 0)
	pass.End()
	cmd, err := enc.Finish()
	if err != nil {
		t.Fatal(err)
	}
	t.Log("step4 submit")
	dev.Queue().Submit(cmd)
	if err := s.Present(); err != nil {
		t.Fatal(err)
	}
	t.Log("N15 HAL OK: depth clear + triangle")
}
