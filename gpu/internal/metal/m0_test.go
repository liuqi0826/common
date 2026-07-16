//go:build darwin

package metal

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestM0SystemDefaultDevice(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	mi := inst.(*Instance)
	defer mi.destroy()

	if mi.createDevice == 0 || mi.msgSend == 0 {
		t.Fatal("symbols not resolved")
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
	if info.BackendType != "metal" {
		t.Fatalf("backend: %s", info.BackendType)
	}
	if info.Description == "" || info.Description == "Metal backend (stub)" {
		t.Fatalf("expected real device name, got %q", info.Description)
	}
	t.Logf("adapter: %s registryID=%s", info.Description, info.Device)

	a := adapter.(*Adapter)
	if a.mtlDevice == 0 {
		t.Fatal("nil MTLDevice")
	}

	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "m0"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)
	if d.mtlDevice == 0 || d.mtlQueue == 0 {
		t.Fatal("nil device or queue")
	}
	if d.Label() != "m0" {
		t.Fatalf("label: %q", d.Label())
	}
	t.Logf("M0 OK: MTLDevice=%#x MTLCommandQueue=%#x name=%q", d.mtlDevice, d.mtlQueue, info.Description)
}
