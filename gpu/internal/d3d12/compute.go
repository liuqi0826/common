//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/gpu/wgsl"
)

const (
	d3d12RootParameterTypeUAV = 4

	computeWriteHLSL = `
RWStructuredBuffer<uint> outBuf : register(u0);

[numthreads(1,1,1)]
void cs_main() {
  outBuf[0] = 42;
}
`
)

type d3d12ComputePipelineStateDesc struct {
	PRootSignature unsafe.Pointer
	CS             d3d12ShaderBytecode
	NodeMask       uint32
	_              uint32
	CachedPSO      struct {
		PBlob    unsafe.Pointer
		BlobSize uintptr
	}
	Flags uint32
	_     uint32
}

// ComputePipeline 封装面向公开 API 的 D3D12 compute PSO。
type ComputePipeline struct {
	rootSig unsafe.Pointer
	pso     unsafe.Pointer
	csBlob  unsafe.Pointer
}

func (this *ComputePipeline) Destroy() {
	if this == nil {
		return
	}
	release(this.pso)
	this.pso = nil
	release(this.rootSig)
	this.rootSig = nil
	release(this.csBlob)
	this.csBlob = nil
}

func (this *Device) createRootSignatureWithUAV() (unsafe.Pointer, error) {
	serialize, err := this.inst.d3d12Lib.Sym("D3D12SerializeRootSignature")
	if err != nil {
		return nil, fmt.Errorf("d3d12: D3D12SerializeRootSignature: %w", err)
	}
	param := d3d12RootParameter{
		ParameterType:    d3d12RootParameterTypeUAV,
		ShaderRegister:   0,
		RegisterSpace:    0,
		ShaderVisibility: d3d12ShaderVisibilityAll,
	}
	desc := d3d12RootSignatureDesc{
		NumParameters: 1,
		PParameters:   unsafe.Pointer(&param),
		Flags:         d3d12RootSignatureFlagNone,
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
			return nil, fmt.Errorf("d3d12: SerializeRootSignature(UAV): %w: %s", err, msg)
		}
		return nil, fmtErr("SerializeRootSignature(UAV)", err)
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
		return nil, fmtErr("CreateRootSignature(UAV)", err)
	}
	if rootSig == nil {
		return nil, fmt.Errorf("d3d12: CreateRootSignature(UAV) returned nil")
	}
	return rootSig, nil
}

func (this *Device) createComputePipelineFromHLSL(source, entry, profile string) (*ComputePipeline, error) {
	if profile == "" {
		profile = "cs_5_0"
	}
	if entry == "" {
		entry = "cs_main"
	}
	csBlob, err := compileHLSL(source, entry, profile)
	if err != nil {
		return nil, err
	}
	rootSig, err := this.createRootSignatureWithUAV()
	if err != nil {
		release(csBlob)
		return nil, err
	}
	desc := d3d12ComputePipelineStateDesc{
		PRootSignature: rootSig,
		CS: d3d12ShaderBytecode{
			PShaderBytecode: blobPointer(csBlob),
			BytecodeLength:  blobSize(csBlob),
		},
	}
	var pso unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateComputePipelineState)
	r, _ := call(fn,
		uintptr(this.device),
		uintptr(unsafe.Pointer(&desc)),
		uintptr(unsafe.Pointer(&iidID3D12PipelineState)),
		uintptr(unsafe.Pointer(&pso)),
	)
	runtime.KeepAlive(desc)
	runtime.KeepAlive(csBlob)
	if err := hresult(r); err != nil {
		release(rootSig)
		release(csBlob)
		return nil, fmtErr("CreateComputePipelineState", err)
	}
	if pso == nil {
		release(rootSig)
		release(csBlob)
		return nil, fmt.Errorf("d3d12: CreateComputePipelineState returned nil")
	}
	return &ComputePipeline{rootSig: rootSig, pso: pso, csBlob: csBlob}, nil
}

// CreateComputePipeline 编译 WGSL→HLSL CS（或回退）并构建 compute PSO。
func (this *Device) CreateComputePipeline(code, entry string, layout hal.PipelineLayout) (hal.ComputePipeline, error) {
	_ = layout
	if code == "" {
		return nil, fmt.Errorf("d3d12: CreateComputePipeline needs shader code")
	}
	mod, err := wgsl.Parse(code)
	if err != nil {
		return nil, fmt.Errorf("d3d12: wgsl parse: %w", err)
	}
	ir, err := mod.LowerIR()
	if err != nil {
		return nil, fmt.Errorf("d3d12: wgsl ir: %w", err)
	}
	hlsl, err := ir.LowerHLSL()
	if err != nil {
		return nil, fmt.Errorf("d3d12: wgsl hlsl: %w", err)
	}
	if hlsl.CSEntry == "" {
		return nil, fmt.Errorf("d3d12: no compute entry in shader")
	}
	csEntry := entry
	if csEntry == "" {
		csEntry = hlsl.CSEntry
	}
	return this.createComputePipelineFromHLSL(hlsl.Source, csEntry, hlsl.CSProfile)
}

// ComputePass 在设备命令列表上录制 compute 命令。
type ComputePass struct {
	enc      *CommandEncoder
	pipeline *ComputePipeline
	ended    bool
}

func (this *CommandEncoder) BeginComputePass() hal.ComputePassEncoder {
	return &ComputePass{enc: this}
}

func (this *ComputePass) SetPipeline(cp hal.ComputePipeline) {
	pipe, ok := cp.(*ComputePipeline)
	if !ok || pipe == nil || pipe.pso == nil || this.enc == nil {
		return
	}
	this.pipeline = pipe
	listSetComputeRootSignature(this.enc.dev.list, pipe.rootSig)
	listSetPipelineState(this.enc.dev.list, pipe.pso)
}

func (this *ComputePass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	_ = dynamicOffsets
	if this.enc == nil || group == nil {
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok || bg == nil || bg.gpuVA == 0 {
		return
	}
	listSetComputeRootUnorderedAccessView(this.enc.dev.list, index, bg.gpuVA)
}

func (this *ComputePass) Dispatch(x, y, z uint32) {
	if this.enc == nil || this.pipeline == nil {
		return
	}
	if x == 0 {
		x = 1
	}
	if y == 0 {
		y = 1
	}
	if z == 0 {
		z = 1
	}
	listDispatch(this.enc.dev.list, x, y, z)
}

func (this *ComputePass) End() {
	this.ended = true
}

func (this *CommandEncoder) CopyBufferToBuffer(src hal.Buffer, srcOffset uint64, dst hal.Buffer, dstOffset, size uint64) error {
	if this == nil || this.dev == nil {
		return fmt.Errorf("d3d12: nil encoder")
	}
	s, ok := src.(*Buffer)
	if !ok || s == nil || s.resource == nil {
		return fmt.Errorf("d3d12: invalid src buffer")
	}
	d, ok := dst.(*Buffer)
	if !ok || d == nil || d.resource == nil {
		return fmt.Errorf("d3d12: invalid dst buffer")
	}
	if size == 0 {
		return nil
	}
	var barriers []d3d12ResourceBarrier
	// Storage 缓冲区以 COMMON 创建，依赖状态提升用于 UAV。
	// 同一列表中 Dispatch 之后，跟踪状态仍为 COMMON，应转换 COMMON→COPY_SOURCE
	// （此路径上 UAV→COPY_SOURCE 会被 Close 拒绝）。
	srcBefore := s.state
	if srcBefore == d3d12ResourceStateUnorderedAccess {
		srcBefore = d3d12ResourceStateCommon
	}
	if srcBefore != d3d12ResourceStateCopySource {
		barriers = append(barriers, d3d12ResourceBarrier{
			Type:        d3d12ResourceBarrierTypeTransition,
			Flags:       d3d12ResourceBarrierFlagNone,
			PResource:   s.resource,
			Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: srcBefore,
			StateAfter:  d3d12ResourceStateCopySource,
		})
		s.state = d3d12ResourceStateCopySource
	}
	if d.state != d3d12ResourceStateCopyDest {
		barriers = append(barriers, d3d12ResourceBarrier{
			Type:        d3d12ResourceBarrierTypeTransition,
			Flags:       d3d12ResourceBarrierFlagNone,
			PResource:   d.resource,
			Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: d.state,
			StateAfter:  d3d12ResourceStateCopyDest,
		})
		d.state = d3d12ResourceStateCopyDest
	}
	if len(barriers) > 0 {
		listResourceBarrier(this.dev.list, barriers)
	}
	listCopyBufferRegion(this.dev.list, d.resource, dstOffset, s.resource, srcOffset, size)
	return nil
}
