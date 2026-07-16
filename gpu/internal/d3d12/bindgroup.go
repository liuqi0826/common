//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	d3d12RootParameterTypeCBV   = 2
	d3d12ShaderVisibilityAll    = 0
	d3d12ShaderVisibilityVertex = 1
	d3d12ShaderVisibilityPixel  = 2
)

// d3d12RootParameter 与 MSVC x64 下 CBV 描述符的 D3D12_ROOT_PARAMETER 布局一致。
type d3d12RootParameter struct {
	ParameterType    uint32
	_                uint32
	ShaderRegister   uint32
	RegisterSpace    uint32
	_unionPad        [8]byte
	ShaderVisibility uint32
	_                uint32
}

type bindGroupLayout struct {
	entries []hal.BindGroupLayoutEntry
}

type pipelineLayout struct {
	groups []hal.BindGroupLayout
}

type bindGroup struct {
	gpuVA  uint64
	size   uint64
	buffer *Buffer
}

func (this *Device) CreateBindGroupLayout(entries []hal.BindGroupLayoutEntry) (hal.BindGroupLayout, error) {
	cp := append([]hal.BindGroupLayoutEntry(nil), entries...)
	return &bindGroupLayout{entries: cp}, nil
}

func (this *Device) CreatePipelineLayout(layouts []hal.BindGroupLayout) (hal.PipelineLayout, error) {
	cp := append([]hal.BindGroupLayout(nil), layouts...)
	return &pipelineLayout{groups: cp}, nil
}

func (this *Device) CreateBindGroup(layout hal.BindGroupLayout, entries []hal.BindGroupEntry) (hal.BindGroup, error) {
	_ = layout
	if len(entries) == 0 {
		return nil, fmt.Errorf("d3d12: BindGroup needs at least one entry")
	}
	e := entries[0]
	buf, ok := e.Buffer.(*Buffer)
	if !ok || buf == nil || buf.resource == nil {
		return nil, fmt.Errorf("d3d12: BindGroup entry needs buffer")
	}
	size := e.Size
	if size == 0 {
		if e.Offset >= buf.size {
			return nil, fmt.Errorf("d3d12: BindGroup offset out of range")
		}
		size = buf.size - e.Offset
	}
	return &bindGroup{gpuVA: buf.gpuVA + e.Offset, size: size, buffer: buf}, nil
}

func (this *Device) createRootSignatureWithCBV() (unsafe.Pointer, error) {
	serialize, err := this.inst.d3d12Lib.Sym("D3D12SerializeRootSignature")
	if err != nil {
		return nil, fmt.Errorf("d3d12: D3D12SerializeRootSignature: %w", err)
	}
	param := d3d12RootParameter{
		ParameterType:    d3d12RootParameterTypeCBV,
		ShaderRegister:   0,
		RegisterSpace:    0,
		ShaderVisibility: d3d12ShaderVisibilityAll,
	}
	desc := d3d12RootSignatureDesc{
		NumParameters: 1,
		PParameters:   unsafe.Pointer(&param),
		Flags:         d3d12RootSignatureFlagAllowInputAssemblerInputLayout,
	}
	var blob, errBlob unsafe.Pointer
	r, _ := call(serialize,
		uintptr(unsafe.Pointer(&desc)),
		uintptr(d3dRootSignatureVersion1),
		uintptr(unsafe.Pointer(&blob)),
		uintptr(unsafe.Pointer(&errBlob)),
	)
	runtime.KeepAlive(desc)
	runtime.KeepAlive(param)
	if err := hresult(r); err != nil {
		msg := blobErrorText(errBlob)
		release(errBlob)
		if msg != "" {
			return nil, fmt.Errorf("d3d12: SerializeRootSignature(CBV): %w: %s", err, msg)
		}
		return nil, fmtErr("SerializeRootSignature(CBV)", err)
	}
	release(errBlob)

	ptr := blobPointer(blob)
	size := blobSize(blob)
	var rootSig unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateRootSignature)
	r, _ = call(fn,
		uintptr(this.device),
		0,
		uintptr(ptr),
		size,
		uintptr(unsafe.Pointer(&iidID3D12RootSignature)),
		uintptr(unsafe.Pointer(&rootSig)),
	)
	runtime.KeepAlive(blob)
	release(blob)
	if err := hresult(r); err != nil {
		return nil, fmtErr("CreateRootSignature(CBV)", err)
	}
	if rootSig == nil {
		return nil, fmt.Errorf("d3d12: CreateRootSignature(CBV) returned nil")
	}
	return rootSig, nil
}
