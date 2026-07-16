//go:build windows

package d3d12

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestCreateNativeDevice(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	di := inst.(*Instance)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	adapter, err := di.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := adapter.(*Adapter)

	nd, err := createNativeDevice(di.createDevice, a.adapter)
	if err != nil {
		t.Fatal(err)
	}
	defer release(nd.ptr)

	t.Logf("featureLevel=%s (0x%X) nodeCount=%d rtvInc=%d",
		featureLevelName(nd.featureLevel), nd.featureLevel, nd.nodeCount, nd.rtvInc)

	if nd.nodeCount < 1 {
		t.Fatalf("nodeCount=%d", nd.nodeCount)
	}
	if nd.rtvInc == 0 {
		t.Fatal("rtvInc=0")
	}
	if nd.featureLevel < d3dFeatureLevel11_0 {
		t.Fatalf("feature level too low: 0x%X", nd.featureLevel)
	}

	// 存活 device 上 QI 必须成功。
	qi, err := queryInterface(nd.ptr, &iidID3D12Device)
	if err != nil {
		t.Fatalf("QI(ID3D12Device): %v", err)
	}
	release(qi)
}

func TestRequestDeviceExposesUsableDevice(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w0.3"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	d := dev.(*Device)
	if d.device == nil {
		t.Fatal("nil native device")
	}
	if d.nodeCount < 1 {
		t.Fatalf("nodeCount=%d", d.nodeCount)
	}
	if d.rtvInc == 0 {
		t.Fatal("rtvInc=0 — GetDescriptorHandleIncrementSize(RTV) failed")
	}
	if d.featureLevel < d3dFeatureLevel11_0 {
		t.Fatalf("featureLevel=0x%X", d.featureLevel)
	}
	t.Logf("device OK: FL=%s nodes=%d rtvInc=%d label=%q",
		featureLevelName(d.featureLevel), d.nodeCount, d.rtvInc, d.Label())
}
