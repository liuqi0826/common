//go:build windows

package d3d12

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestClearAndPresent60Frames(t *testing.T) {
	hwnd, cleanup := createTestHWND(t, 640, 480)
	defer cleanup()
	// 显示窗口，使 Present 针对可见 HWND。
	syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(hwnd, 5) // SW_SHOW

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
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w1.2"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	surface, err := inst.CreateSurface(&hal.SurfaceDescriptor{
		Handle: hal.SurfaceHandle{HWND: hwnd},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*Surface)
	if err := s.Configure(dev, "bgra8unorm", 640, 480, 0x10); err != nil {
		t.Fatal(err)
	}
	defer s.Unconfigure()

	const frames = 60
	for i := 0; i < frames; i++ {
		// 略微动画清除色，使各帧可区分。
		c := float32(i) / float32(frames)
		if err := s.clearAndPresent(0.1, 0.2+c*0.5, 0.3, 1); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	t.Logf("W1.2 OK: cleared+presented %d frames; fenceValue=%d", frames, dev.(*Device).fenceValue)
}
