//go:build windows

package d3d12

import (
	"context"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestRequestDeviceBasics(t *testing.T) {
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
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w0.4"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	d := dev.(*Device)
	if d.queueObj == nil {
		t.Fatal("nil CommandQueue")
	}
	if d.allocator == nil {
		t.Fatal("nil CommandAllocator")
	}
	if d.fence == nil {
		t.Fatal("nil Fence")
	}
	if d.fenceEvent == 0 {
		t.Fatal("nil fence event")
	}
	if d.Queue() == nil {
		t.Fatal("nil hal.Queue")
	}

	// Fence 应已在 createQueueAllocatorFence 期间被 Signal 到 >= 1。
	if v := fenceGetCompletedValue(d.fence); v < 1 {
		t.Fatalf("fence completed=%d, want >= 1", v)
	}

	// 设备构造完成后，Allocator Reset 仍须成功。
	if err := allocatorReset(d.allocator); err != nil {
		t.Fatalf("allocator Reset: %v", err)
	}

	// 再经存活 Device 做一轮 Signal 往返。
	next := d.fenceValue + 1
	if err := queueSignal(d.queueObj, d.fence, next); err != nil {
		t.Fatalf("Signal(%d): %v", next, err)
	}
	d.fenceValue = next
	if err := d.waitGPU(); err != nil {
		t.Fatalf("waitGPU: %v", err)
	}
	if v := fenceGetCompletedValue(d.fence); v < next {
		t.Fatalf("after wait completed=%d want >= %d", v, next)
	}

	t.Logf("W0.4 OK: queue/allocator/fence live; fenceValue=%d FL=%s",
		d.fenceValue, featureLevelName(d.featureLevel))
}

func TestCreateQueueAllocatorFence(t *testing.T) {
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

	if qaf.queue == nil || qaf.allocator == nil || qaf.fence == nil || qaf.fenceEvent == 0 {
		t.Fatal("incomplete queueAllocatorFence")
	}
	if v := fenceGetCompletedValue(qaf.fence); v < 1 {
		t.Fatalf("expected Signal smoke to complete, got %d", v)
	}
}
