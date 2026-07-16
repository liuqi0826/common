//go:build ((linux && !android) || windows) && !android

package vulkan

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestL0InstanceAdapterDevice(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	vi := inst.(*Instance)
	defer vi.destroy()

	if vi.handle == 0 {
		t.Fatal("nil VkInstance")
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
	if info.BackendType != "vulkan" {
		t.Fatalf("backend: %s", info.BackendType)
	}
	if info.Description == "" {
		t.Fatal("empty device name")
	}
	t.Logf("adapter: %s vendor=%s device=%s arch=%s", info.Description, info.Vendor, info.Device, info.Architecture)

	a := adapter.(*Adapter)
	if a.physical == 0 {
		t.Fatal("nil physical device")
	}

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "l0"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)
	if d.device == 0 {
		t.Fatal("nil VkDevice")
	}
	if d.queueObj == 0 {
		t.Fatal("nil VkQueue")
	}
	if d.Label() != "l0" {
		t.Fatalf("label: %q", d.Label())
	}
	t.Logf("L0 OK: VkDevice=%#x VkQueue=%#x family=%d", d.device, d.queueObj, d.gfxFamily)
}
