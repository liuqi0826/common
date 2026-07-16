package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
)

// 无头 compute：向 storage 写入 42，拷贝到 MAP_READ 后打印。
const shaderWGSL = `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;

@compute @workgroup_size(1)
fn cs_main() {
  outBuf[0] = 42;
}
`

func main() {
	inst, err := webgpu.CreateInstance(nil)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, &webgpu.RequestAdapterOptions{
		PowerPreference: webgpu.PowerPreferenceHighPerformance,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("adapter: %s (%s)\n", adapter.Info().Description, adapter.Info().BackendType)

	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{Label: "compute"})
	if err != nil {
		log.Fatal(err)
	}
	defer device.Destroy()

	storage, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  4,
		Usage: webgpu.BufferUsageStorage | webgpu.BufferUsageCopySrc,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer storage.Destroy()

	readback, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  4,
		Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageCopyDst,
	})
	if err != nil {
		log.Fatal(err)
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
		log.Fatal(err)
	}
	bg, err := device.CreateBindGroup(&webgpu.BindGroupDescriptor{
		Layout: bgl,
		Entries: []webgpu.BindGroupEntry{{
			Binding: 0, Buffer: storage, Offset: 0, Size: 4,
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	shader, err := device.CreateShaderModule(&webgpu.ShaderModuleDescriptor{Code: shaderWGSL})
	if err != nil {
		log.Fatal(err)
	}
	pipeline, err := device.CreateComputePipeline(&webgpu.ComputePipelineDescriptor{
		Compute: webgpu.ProgrammableStage{Module: shader, EntryPoint: "cs_main"},
	})
	if err != nil {
		log.Fatal(err)
	}

	enc, err := device.CreateCommandEncoder(nil)
	if err != nil {
		log.Fatal(err)
	}
	pass := enc.BeginComputePass(nil)
	pass.SetPipeline(pipeline)
	pass.SetBindGroup(0, bg, nil)
	pass.DispatchWorkgroups(1, 1, 1)
	pass.End()
	enc.CopyBufferToBuffer(storage, 0, readback, 0, 4)
	cmd, err := enc.Finish(nil)
	if err != nil {
		log.Fatal(err)
	}
	device.Queue().Submit(cmd)

	if err := readback.MapAsync(ctx, webgpu.MapModeRead, 0, 4); err != nil {
		log.Fatal(err)
	}
	data, err := readback.GetMappedRange(0, 4)
	if err != nil {
		log.Fatal(err)
	}
	got := binary.LittleEndian.Uint32(data)
	_ = readback.Unmap()

	if got != 42 {
		log.Fatalf("compute wrote %d, want 42", got)
	}
	fmt.Println("compute OK: wrote", got)
}
