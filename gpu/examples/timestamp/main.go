package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"time"

	"github.com/liuqi0826/common/gpu/webgpu"
)

// 在 compute dispatch 两侧各写一次 WriteTimestamp；ResolveQuerySet → MAP_READ。
// 需要特性 "timestamp-query"（D3D12 / Vulkan / Metal）。
const shaderWGSL = `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;

@compute @workgroup_size(1)
fn cs_main() { outBuf[0] = 1; }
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

	if !adapter.HasFeature(webgpu.FeatureTimestampQuery) {
		log.Fatal("adapter missing timestamp-query; try another GPU_BACKEND or device")
	}

	device, err := adapter.RequestDevice(ctx, &webgpu.DeviceDescriptor{
		Label:            "timestamp",
		RequiredFeatures: []webgpu.FeatureName{webgpu.FeatureTimestampQuery},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer device.Destroy()

	period := device.Queue().GetTimestampPeriod()
	if period <= 0 {
		log.Fatalf("GetTimestampPeriod=%v, want > 0", period)
	}
	fmt.Printf("timestampPeriod=%g ns/tick\n", period)

	qs, err := device.CreateQuerySet(&webgpu.QuerySetDescriptor{
		Type:  webgpu.QueryTypeTimestamp,
		Count: 2,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer qs.Destroy()

	resolve, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  16,
		Usage: webgpu.BufferUsageMapRead | webgpu.BufferUsageQueryResolve,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer resolve.Destroy()

	storage, err := device.CreateBuffer(&webgpu.BufferDescriptor{
		Size:  4,
		Usage: webgpu.BufferUsageStorage | webgpu.BufferUsageCopySrc,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer storage.Destroy()

	bgl, err := device.CreateBindGroupLayout(&webgpu.BindGroupLayoutDescriptor{
		Entries: []webgpu.BindGroupLayoutEntry{{
			Binding: 0, Visibility: webgpu.ShaderStageCompute,
			Buffer: &webgpu.BufferBindingLayout{Type: webgpu.BufferBindingTypeStorage},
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
	pipe, err := device.CreateComputePipeline(&webgpu.ComputePipelineDescriptor{
		Compute: webgpu.ProgrammableStage{Module: shader, EntryPoint: "cs_main"},
	})
	if err != nil {
		log.Fatal(err)
	}

	enc, err := device.CreateCommandEncoder(nil)
	if err != nil {
		log.Fatal(err)
	}
	enc.WriteTimestamp(qs, 0)
	pass := enc.BeginComputePass(nil)
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, bg, nil)
	pass.DispatchWorkgroups(1, 1, 1)
	pass.End()
	enc.WriteTimestamp(qs, 1)
	enc.ResolveQuerySet(qs, 0, 2, resolve, 0)
	cmd, err := enc.Finish(nil)
	if err != nil {
		log.Fatal(err)
	}
	device.Queue().Submit(cmd)

	if err := resolve.MapAsync(ctx, webgpu.MapModeRead, 0, 16); err != nil {
		log.Fatal(err)
	}
	data, err := resolve.GetMappedRange(0, 16)
	if err != nil {
		log.Fatal(err)
	}
	t0 := binary.LittleEndian.Uint64(data[0:8])
	t1 := binary.LittleEndian.Uint64(data[8:16])
	_ = resolve.Unmap()

	if t1 < t0 {
		log.Fatalf("timestamps t0=%d t1=%d (expected t1 >= t0)", t0, t1)
	}
	deltaNs := float64(t1-t0) * period
	fmt.Printf("timestamp OK: t0=%d t1=%d deltaTicks=%d ~%.3f ns\n", t0, t1, t1-t0, deltaNs)
}
