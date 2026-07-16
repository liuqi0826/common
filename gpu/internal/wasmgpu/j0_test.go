//go:build js

package wasmgpu

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestJ0RequestAdapterDevice(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	i := inst.(*Instance)
	if i.gpu.IsUndefined() || i.gpu.IsNull() {
		t.Fatal("nil navigator.gpu")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, &hal.RequestAdapterOptions{
		PowerPreference: "high-performance",
	})
	if err != nil {
		t.Fatal(err)
	}
	info := adapter.Info()
	if info.BackendType != "webgpu" {
		t.Fatalf("backend: %s", info.BackendType)
	}
	t.Logf("adapter: vendor=%q device=%q desc=%q arch=%q",
		info.Vendor, info.Device, info.Description, info.Architecture)

	a := adapter.(*Adapter)
	if a.v.IsUndefined() || a.v.IsNull() {
		t.Fatal("nil GPUAdapter")
	}
	if lim := adapter.Limits(); lim.MaxTextureDimension2D == 0 {
		t.Fatal("expected non-zero MaxTextureDimension2D")
	}

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "j0"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)
	if d.v.IsUndefined() || d.v.IsNull() {
		t.Fatal("nil GPUDevice")
	}
	if d.queue == nil || d.queue.v.IsUndefined() {
		t.Fatal("nil device.queue")
	}
	if d.Label() != "j0" {
		t.Fatalf("label: %q", d.Label())
	}
	t.Logf("J0 OK: GPUDevice label=%q features=%v", d.Label(), adapter.Features())
}
