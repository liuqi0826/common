//go:build windows

package webgpu_test

import (
	"context"
	"encoding/binary"
	"os"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
)

func TestComputeDispatchVulkan(t *testing.T) {
	prev := os.Getenv("GPU_BACKEND")
	_ = os.Setenv("GPU_BACKEND", "vulkan")
	t.Cleanup(func() { _ = os.Setenv("GPU_BACKEND", prev) })

	inst, err := webgpu.CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &webgpu.RequestAdapterOptions{
		PowerPreference: webgpu.PowerPreferenceHighPerformance,
	})
	if err != nil {
		t.Fatal(err)
	}
	info := adapter.Info()
	if info.BackendType != webgpu.BackendVulkan {
		t.Fatalf("expected vulkan backend, got %s (%s)", info.BackendType, info.Description)
	}
	t.Logf("adapter: %s (%s)", info.Description, info.BackendType)

	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "n10"})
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
	t.Log("N10 OK: Vulkan compute dispatch wrote 42")
}
