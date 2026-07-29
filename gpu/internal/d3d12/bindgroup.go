//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	d3d12ShaderVisibilityAll      = 0
	d3d12ShaderVisibilityVertex   = 1
	d3d12ShaderVisibilityHull     = 2
	d3d12ShaderVisibilityDomain   = 3
	d3d12ShaderVisibilityGeometry = 4
	d3d12ShaderVisibilityPixel    = 5
)

// d3d12RootParameter 与 MSVC x64 下 D3D12_ROOT_PARAMETER 布局一致（CBV / table 共用）。
type d3d12RootParameter struct {
	ParameterType    uint32
	_                uint32
	ShaderRegister   uint32 // CBV：register；table：NumDescriptorRanges
	RegisterSpace    uint32 // CBV：space；table：pad
	PDescriptorRanges unsafe.Pointer // table：ranges 指针；CBV：pad
	ShaderVisibility uint32
	_                uint32
}

type bindGroupLayout struct {
	entries []hal.BindGroupLayoutEntry
}

type pipelineLayout struct {
	groups []hal.BindGroupLayout
}

// bindGroup 持有 group 0 的 CBV / SRV / Sampler 绑定。
type bindGroup struct {
	gpuVA      uint64
	size       uint64
	buffer     *Buffer
	srvHeap    unsafe.Pointer
	srvGPU     d3d12GPUDescriptorHandle
	sampHeap   unsafe.Pointer
	sampGPU    d3d12GPUDescriptorHandle
	hasCBV     bool
	hasSRV     bool
	hasSampler bool
	// root 参数索引（与 createRootSignatureFromLayout 一致）
	cbvRoot    uint32
	srvRoot    uint32
	sampRoot   uint32
}

type samplerObj struct {
	heap unsafe.Pointer
	cpu  d3d12CPUDescriptorHandle
	gpu  d3d12GPUDescriptorHandle
}

func (this *Device) CreateBindGroupLayout(entries []hal.BindGroupLayoutEntry) (hal.BindGroupLayout, error) {
	cp := append([]hal.BindGroupLayoutEntry(nil), entries...)
	return &bindGroupLayout{entries: cp}, nil
}

func (this *Device) CreatePipelineLayout(layouts []hal.BindGroupLayout) (hal.PipelineLayout, error) {
	cp := append([]hal.BindGroupLayout(nil), layouts...)
	return &pipelineLayout{groups: cp}, nil
}

func (this *Device) CreateSampler(desc *hal.SamplerDescriptor) (hal.Sampler, error) {
	if this == nil || this.device == nil {
		return nil, fmt.Errorf("d3d12: nil device")
	}
	heapDesc := d3d12DescriptorHeapDesc{
		Type:           int32(d3d12DescriptorHeapTypeSampler),
		NumDescriptors: 1,
		Flags:          d3d12DescriptorHeapFlagShaderVisible,
		NodeMask:       0,
	}
	heap, err := deviceCreateDescriptorHeap(this.device, &heapDesc)
	if err != nil {
		return nil, fmtErr("CreateDescriptorHeap(Sampler)", err)
	}
	cpu := heapGetCPUDescriptorHandleForHeapStart(heap)
	gpu := heapGetGPUDescriptorHandleForHeapStart(heap)
	sd := mapSamplerDesc(desc)
	deviceCreateSampler(this.device, &sd, cpu)
	runtime.KeepAlive(sd)
	return &samplerObj{heap: heap, cpu: cpu, gpu: gpu}, nil
}

func mapSamplerDesc(desc *hal.SamplerDescriptor) d3d12SamplerDesc {
	sd := d3d12SamplerDesc{
		Filter:         d3d12FilterMinMagMipLinear,
		AddressU:       d3d12TextureAddressModeClamp,
		AddressV:       d3d12TextureAddressModeClamp,
		AddressW:       d3d12TextureAddressModeClamp,
		MaxAnisotropy:  1,
		ComparisonFunc: d3d12ComparisonAlways,
		MinLOD:         0,
		MaxLOD:         1000,
	}
	if desc == nil {
		return sd
	}
	mag := desc.MagFilter
	min := desc.MinFilter
	mip := desc.MipmapFilter
	if mag == "" {
		mag = "linear"
	}
	if min == "" {
		min = "linear"
	}
	if mip == "" {
		mip = "nearest"
	}
	switch {
	case mag == "nearest" && min == "nearest" && mip == "nearest":
		sd.Filter = d3d12FilterMinMagMipPoint
	case mag == "linear" && min == "linear" && mip == "linear":
		sd.Filter = d3d12FilterMinMagMipLinear
	case mag == "linear" && min == "linear":
		sd.Filter = d3d12FilterMinMagLinearMipPoint
	default:
		sd.Filter = d3d12FilterMinMagMipLinear
	}
	sd.AddressU = mapAddressMode(desc.AddressModeU)
	sd.AddressV = mapAddressMode(desc.AddressModeV)
	sd.AddressW = mapAddressMode(desc.AddressModeW)
	return sd
}

func mapAddressMode(mode string) uint32 {
	switch mode {
	case "repeat":
		return d3d12TextureAddressModeWrap
	case "mirror-repeat":
		return d3d12TextureAddressModeMirror
	case "clamp-to-edge", "":
		return d3d12TextureAddressModeClamp
	default:
		return d3d12TextureAddressModeClamp
	}
}

func (this *Device) CreateBindGroup(layout hal.BindGroupLayout, entries []hal.BindGroupEntry) (hal.BindGroup, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("d3d12: BindGroup needs at least one entry")
	}
	bg := &bindGroup{}
	var layoutEntries []hal.BindGroupLayoutEntry
	if bgl, ok := layout.(*bindGroupLayout); ok && bgl != nil {
		layoutEntries = bgl.entries
	}
	rootIdx := uint32(0)
	cbvReg, srvReg, sampReg := uint32(0), uint32(0), uint32(0)
	for _, le := range layoutEntries {
		switch {
		case le.BufferType != "":
			bg.cbvRoot = rootIdx
			rootIdx++
			_ = cbvReg
			cbvReg++
		case le.Texture:
			bg.srvRoot = rootIdx
			rootIdx++
			_ = srvReg
			srvReg++
		case le.Sampler:
			bg.sampRoot = rootIdx
			rootIdx++
			_ = sampReg
			sampReg++
		}
	}
	// 无 layout 时按 entry 顺序推断
	if len(layoutEntries) == 0 {
		for i, e := range entries {
			switch {
			case e.Buffer != nil:
				bg.cbvRoot = uint32(i)
			case e.TextureView != nil:
				bg.srvRoot = uint32(i)
			case e.Sampler != nil:
				bg.sampRoot = uint32(i)
			}
		}
	}

	for _, e := range entries {
		switch {
		case e.Buffer != nil:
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
			bg.gpuVA = buf.gpuVA + e.Offset
			bg.size = size
			bg.buffer = buf
			bg.hasCBV = true
		case e.TextureView != nil:
			tv, ok := e.TextureView.(*TextureView)
			if !ok || tv == nil || tv.tex == nil || tv.tex.resource == nil {
				return nil, fmt.Errorf("d3d12: BindGroup entry needs texture view")
			}
			tex := tv.tex
			if tex.srvHeap == nil || tex.srv.Ptr == 0 {
				return nil, fmt.Errorf("d3d12: texture has no SRV (need TextureBinding usage)")
			}
			bg.srvHeap = tex.srvHeap
			bg.srvGPU = tex.srvGPU
			bg.hasSRV = true
		case e.Sampler != nil:
			s, ok := e.Sampler.(*samplerObj)
			if !ok || s == nil || s.heap == nil {
				return nil, fmt.Errorf("d3d12: BindGroup entry needs sampler")
			}
			bg.sampHeap = s.heap
			bg.sampGPU = s.gpu
			bg.hasSampler = true
		}
	}
	if !bg.hasCBV && !bg.hasSRV && !bg.hasSampler {
		return nil, fmt.Errorf("d3d12: BindGroup has no usable entries")
	}
	return bg, nil
}

func mapShaderVisibility(vis uint32) uint32 {
	switch vis {
	case 1: // vertex
		return d3d12ShaderVisibilityVertex
	case 2: // fragment
		return d3d12ShaderVisibilityPixel
	default:
		return d3d12ShaderVisibilityAll
	}
}

func (this *Device) createRootSignatureFromLayout(layout hal.PipelineLayout, withCBVFallback bool) (unsafe.Pointer, error) {
	var entries []hal.BindGroupLayoutEntry
	if pl, ok := layout.(*pipelineLayout); ok && pl != nil && len(pl.groups) > 0 {
		if bgl, ok := pl.groups[0].(*bindGroupLayout); ok && bgl != nil {
			entries = bgl.entries
		}
	}
	if len(entries) == 0 {
		if withCBVFallback {
			return this.createRootSignatureWithCBV()
		}
		return this.createEmptyRootSignature()
	}

	var params []d3d12RootParameter
	// 预分配 ranges，避免 append 时指针失效
	nRanges := 0
	for _, e := range entries {
		if e.Texture || e.Sampler {
			nRanges++
		}
	}
	ranges := make([]d3d12DescriptorRange, 0, nRanges)

	cbvReg, srvReg, sampReg := uint32(0), uint32(0), uint32(0)
	for _, e := range entries {
		vis := mapShaderVisibility(e.Visibility)
		switch {
		case e.BufferType != "":
			params = append(params, d3d12RootParameter{
				ParameterType:    d3d12RootParameterTypeCBV,
				ShaderRegister:   cbvReg,
				RegisterSpace:    0,
				ShaderVisibility: vis,
			})
			cbvReg++
		case e.Texture:
			r := d3d12DescriptorRange{
				RangeType:                         d3d12DescriptorRangeTypeSRV,
				NumDescriptors:                    1,
				BaseShaderRegister:                srvReg,
				RegisterSpace:                     0,
				OffsetInDescriptorsFromTableStart: d3d12DescriptorRangeOffsetAppend,
			}
			ranges = append(ranges, r)
			idx := len(ranges) - 1
			params = append(params, d3d12RootParameter{
				ParameterType:     d3d12RootParameterTypeDescriptorTable,
				ShaderRegister:    1, // NumDescriptorRanges
				PDescriptorRanges: unsafe.Pointer(&ranges[idx]),
				ShaderVisibility:  vis,
			})
			srvReg++
		case e.Sampler:
			r := d3d12DescriptorRange{
				RangeType:                         d3d12DescriptorRangeTypeSampler,
				NumDescriptors:                    1,
				BaseShaderRegister:                sampReg,
				RegisterSpace:                     0,
				OffsetInDescriptorsFromTableStart: d3d12DescriptorRangeOffsetAppend,
			}
			ranges = append(ranges, r)
			idx := len(ranges) - 1
			params = append(params, d3d12RootParameter{
				ParameterType:     d3d12RootParameterTypeDescriptorTable,
				ShaderRegister:    1,
				PDescriptorRanges: unsafe.Pointer(&ranges[idx]),
				ShaderVisibility:  vis,
			})
			sampReg++
		}
	}
	if len(params) == 0 {
		if withCBVFallback {
			return this.createRootSignatureWithCBV()
		}
		return this.createEmptyRootSignature()
	}

	serialize, err := this.inst.d3d12Lib.Sym("D3D12SerializeRootSignature")
	if err != nil {
		return nil, fmt.Errorf("d3d12: D3D12SerializeRootSignature: %w", err)
	}
	desc := d3d12RootSignatureDesc{
		NumParameters: uint32(len(params)),
		PParameters:   unsafe.Pointer(&params[0]),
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
	runtime.KeepAlive(params)
	runtime.KeepAlive(ranges)
	if err := hresult(r); err != nil {
		msg := blobErrorText(errBlob)
		release(errBlob)
		if msg != "" {
			return nil, fmt.Errorf("d3d12: SerializeRootSignature(layout): %w: %s", err, msg)
		}
		return nil, fmtErr("SerializeRootSignature(layout)", err)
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
		return nil, fmtErr("CreateRootSignature(layout)", err)
	}
	if rootSig == nil {
		return nil, fmt.Errorf("d3d12: CreateRootSignature(layout) returned nil")
	}
	return rootSig, nil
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
