//go:build windows

package d3d12

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestComputeWriteReadback(t *testing.T) {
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
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "n4-probe"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	d := dev.(*Device)

	pipe, err := d.createComputePipelineFromHLSL(computeWriteHLSL, "cs_main", "cs_5_0")
	if err != nil {
		t.Fatal(err)
	}
	defer pipe.Destroy()

	storage, err := d.CreateBuffer(4, usageStorage|usageCopySrc, false)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Destroy()
	sb := storage.(*Buffer)
	if sb.gpuVA == 0 {
		t.Fatal("storage gpuVA is 0")
	}

	readback, err := d.CreateBuffer(4, usageMapRead|usageCopyDst, false)
	if err != nil {
		t.Fatal(err)
	}
	defer readback.Destroy()
	rb := readback.(*Buffer)

	enc, err := d.CreateCommandEncoder()
	if err != nil {
		t.Fatal(err)
	}
	pass := enc.BeginComputePass().(*ComputePass)
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, &bindGroup{gpuVA: sb.gpuVA, size: 4, buffer: sb}, nil)
	pass.Dispatch(1, 1, 1)
	pass.End()
	// 同一命令列表：COMMON→COPY_SOURCE 后拷贝（N4.1）。
	if err := enc.CopyBufferToBuffer(storage, 0, readback, 0, 4); err != nil {
		t.Fatal(err)
	}
	cb, err := enc.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	d.Queue().Submit(cb)

	data, err := rb.Map(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	got := binary.LittleEndian.Uint32(data)
	rb.Unmap()
	if got != 42 {
		t.Fatalf("got %d want 42 (raw %v)", got, data)
	}
	t.Log("N4.1 OK: same-list compute→copy wrote 42")
}
