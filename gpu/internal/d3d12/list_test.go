//go:build windows

package d3d12

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestEmptyCommandListSubmit(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w0.5"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	d := dev.(*Device)
	before := d.fenceValue

	if err := d.executeEmptyCommandList(); err != nil {
		t.Fatal(err)
	}
	if d.fenceValue != before+1 {
		t.Fatalf("fenceValue=%d want %d", d.fenceValue, before+1)
	}

	// 第二次空提交证明 Reset 路径可复用。
	if err := d.executeEmptyCommandList(); err != nil {
		t.Fatalf("second empty submit: %v", err)
	}
	if d.fenceValue != before+2 {
		t.Fatalf("after 2 submits fenceValue=%d want %d", d.fenceValue, before+2)
	}

	t.Logf("W0.5 OK: empty Execute x2; fenceValue=%d FL=%s", d.fenceValue, featureLevelName(d.featureLevel))
}

func TestCreateClosedCommandList(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	di := inst.(*Instance)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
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
	qaf, err := createQueueAllocatorFence(nd.ptr)
	if err != nil {
		t.Fatal(err)
	}
	defer qaf.releaseAll()

	list, err := createClosedCommandList(nd.ptr, qaf.allocator)
	if err != nil {
		t.Fatal(err)
	}
	defer release(list)
}
