package webgpu_test

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
)

func TestCreateInstanceAndAdapter(t *testing.T) {
	inst, err := webgpu.CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &webgpu.RequestAdapterOptions{
		PowerPreference: webgpu.PowerPreferenceHighPerformance,
	})
	if err != nil {
		t.Fatal(err)
	}
	info := adapter.Info()
	if info.BackendType == "" {
		t.Fatal("empty backend type")
	}
	t.Logf("adapter: %+v", info)
	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "test"})
	if err != nil {
		t.Fatal(err)
	}
	defer device.Destroy()
	if device.Queue() == nil {
		t.Fatal("nil queue")
	}
}
