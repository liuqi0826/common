//go:build js

package wasmgpu

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestJ4ComputeDispatch(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, &hal.RequestAdapterOptions{
		PowerPreference: "high-performance",
	})
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "j4"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	storage, err := dev.CreateBuffer(4, 0x84, false) // STORAGE|COPY_SRC
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Destroy()
	readback, err := dev.CreateBuffer(4, 0x09, false) // MAP_READ|COPY_DST
	if err != nil {
		t.Fatal(err)
	}
	defer readback.Destroy()

	bgl, err := dev.CreateBindGroupLayout([]hal.BindGroupLayoutEntry{{
		Binding: 0, Visibility: 4, BufferType: "storage", // COMPUTE=0x4
	}})
	if err != nil {
		t.Fatal(err)
	}
	layout, err := dev.CreatePipelineLayout([]hal.BindGroupLayout{bgl})
	if err != nil {
		t.Fatal(err)
	}
	bg, err := dev.CreateBindGroup(bgl, []hal.BindGroupEntry{{
		Binding: 0, Buffer: storage, Offset: 0, Size: 4,
	}})
	if err != nil {
		t.Fatal(err)
	}

	pipe, err := dev.CreateComputePipeline(`
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;
@compute @workgroup_size(1)
fn cs_main() { outBuf[0] = 42; }
`, "cs_main", layout)
	if err != nil {
		t.Fatal(err)
	}

	enc, err := dev.CreateCommandEncoder()
	if err != nil {
		t.Fatal(err)
	}
	pass := enc.BeginComputePass()
	pass.SetPipeline(pipe)
	pass.SetBindGroup(0, bg, nil)
	pass.Dispatch(1, 1, 1)
	pass.End()
	if err := enc.CopyBufferToBuffer(storage, 0, readback, 0, 4); err != nil {
		t.Fatal(err)
	}
	cmd, err := enc.Finish()
	if err != nil {
		t.Fatal(err)
	}
	dev.Queue().Submit(cmd)

	data, err := readback.Map(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	got := binary.LittleEndian.Uint32(data)
	readback.Unmap()
	if got != 42 {
		t.Fatalf("compute wrote %d, want 42", got)
	}
	t.Log("J4 OK: wasm compute dispatch wrote 42")
}
