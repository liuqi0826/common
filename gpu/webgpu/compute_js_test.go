//go:build js

package webgpu_test

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
)

func TestComputeDispatchWASM(t *testing.T) {
	inst, err := webgpu.CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if info := adapter.Info(); info.BackendType != webgpu.BackendWebGPU {
		t.Fatalf("expected webgpu backend, got %s", info.BackendType)
	}
	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n20-wasm-compute"})
	if err != nil {
		t.Fatal(err)
	}
	defer device.Destroy()

	storage, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  4,
		Usage: webgpu.BufferUsageStorage | webgpu.BufferUsageCopySrc,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Destroy()

	readback, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  4,
		Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer readback.Destroy()

	bgl, err := device.CreateBindGroupLayout(&webgpu.BindGroupLayoutDescriptor{
		Entries: []webgpu.BindGroupLayoutEntry{{
			Binding:    0,
			Visibility: webgpu.ShaderStageCompute,
			Buffer:     &webgpu.BufferBindingLayout{Type: webgpu.BufferBindingTypeStorage},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	layout, err := device.CreatePipelineLayout(&webgpu.PipelineLayoutDescriptor{
		BindGroupLayouts: []webgpu.BindGroupLayout{bgl},
	})
	if err != nil {
		t.Fatal(err)
	}
	bg, err := device.CreateBindGroup(&webgpu.BindGroupDescriptor{
		Layout: bgl,
		Entries: []webgpu.BindGroupEntry{{
			Binding: 0, Buffer: storage, Offset: 0, Size: 4,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;

@compute @workgroup_size(1)
fn cs_main() {
  outBuf[0] = 42;
}
`})
	if err != nil {
		t.Fatal(err)
	}
	pipeline, err := device.CreateComputePipeline(&webgpu.ComputePipelineDescriptor{
		Layout:  layout,
		Compute: webgpu.ProgrammableStage{Module: shader, EntryPoint: "cs_main"},
	})
	if err != nil {
		t.Fatal(err)
	}

	enc, err := device.CreateCommandEncoder(nil)
	if err != nil {
		t.Fatal(err)
	}
	pass := enc.BeginComputePass(nil)
	pass.SetPipeline(pipeline)
	pass.SetBindGroup(0, bg, nil)
	pass.DispatchWorkgroups(1, 1, 1)
	pass.End()
	enc.CopyBufferToBuffer(storage, 0, readback, 0, 4)
	cmd, err := enc.Finish(nil)
	if err != nil {
		t.Fatal(err)
	}
	device.Queue().Submit(cmd)

	if err := readback.MapAsync(ctx, webgpu.MapModeRead, 0, 4); err != nil {
		t.Fatal(err)
	}
	data, err := readback.GetMappedRange(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	got := binary.LittleEndian.Uint32(data)
	_ = readback.Unmap()
	if got != 42 {
		t.Fatalf("compute wrote %d, want 42", got)
	}
	t.Log("N20 OK: WASM compute dispatch wrote 42")
}
