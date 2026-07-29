//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func (this *Device) CreateTexture(w, h, depth, mips, samples uint32, dimension, format string, usage uint32) (hal.Texture, error) {
	_ = dimension
	if w == 0 {
		w = 1
	}
	if h == 0 {
		h = 1
	}
	if mips == 0 {
		mips = 1
	}
	if samples == 0 {
		samples = 1
	}
	if depth == 0 {
		depth = 1
	}

	switch format {
	case "depth32float":
		return this.createDepthTexture(w, h, mips, samples, dxgiFormatD32Float, "depth32float")
	case "depth24plus-stencil8":
		return this.createDepthTexture(w, h, mips, samples, dxgiFormatD24UnormS8Uint, "depth24plus-stencil8")
	case "bgra8unorm", "rgba8unorm":
		if usage&texUsageTextureBinding != 0 && usage&texUsageRenderAttachment == 0 {
			return this.createSampledTexture(w, h, mips, samples, format, usage)
		}
		tex, err := this.createColorTexture(w, h, mips, samples, format)
		if err != nil {
			return nil, err
		}
		if t, ok := tex.(*Texture); ok {
			t.usage = usage
			if usage&texUsageTextureBinding != 0 {
				if err := this.attachSRV(t); err != nil {
					t.Destroy()
					return nil, err
				}
			}
		}
		return tex, nil
	default:
		return &Texture{width: w, height: h, format: format, samples: samples, usage: usage}, nil
	}
}

func mapColorFormat(format string) (uint32, error) {
	switch format {
	case "bgra8unorm":
		return dxgiFormatB8G8R8A8Unorm, nil
	case "rgba8unorm":
		return dxgiFormatR8G8B8A8Unorm, nil
	default:
		return 0, fmt.Errorf("d3d12: unsupported color format %q", format)
	}
}

func (this *Device) attachSRV(tex *Texture) error {
	if tex == nil || tex.resource == nil {
		return fmt.Errorf("d3d12: attachSRV nil texture")
	}
	if tex.srvHeap != nil {
		return nil
	}
	heapDesc := d3d12DescriptorHeapDesc{
		Type:           int32(d3d12DescriptorHeapTypeCBVSRVUAV),
		NumDescriptors: 1,
		Flags:          d3d12DescriptorHeapFlagShaderVisible,
		NodeMask:       0,
	}
	heap, err := deviceCreateDescriptorHeap(this.device, &heapDesc)
	if err != nil {
		return fmtErr("CreateDescriptorHeap(SRV)", err)
	}
	cpu := heapGetCPUDescriptorHandleForHeapStart(heap)
	gpu := heapGetGPUDescriptorHandleForHeapStart(heap)
	deviceCreateShaderResourceView(this.device, tex.resource, cpu)
	tex.srv = cpu
	tex.srvGPU = gpu
	tex.srvHeap = heap
	return nil
}

func (this *Device) createSampledTexture(w, h, mips, samples uint32, format string, usage uint32) (hal.Texture, error) {
	dxgiFmt, err := mapColorFormat(format)
	if err != nil {
		return nil, err
	}
	heap := d3d12HeapProperties{Type: d3d12HeapTypeDefault, CreationNodeMask: 1, VisibleNodeMask: 1}
	desc := d3d12ResourceDesc{
		Dimension:        d3d12ResourceDimensionTexture2D,
		Width:            uint64(w),
		Height:           h,
		DepthOrArraySize: 1,
		MipLevels:        uint16(mips),
		Format:           dxgiFmt,
		SampleDesc:       dxgiSampleDesc{Count: samples},
		Layout:           0,
		Flags:            0, // 纯采样纹理，无 RTV
	}
	initState := uint32(d3d12ResourceStateCopyDest)
	if usage&texUsageCopyDst == 0 {
		initState = d3d12ResourceStateShaderResource
	}
	var res unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateCommittedResource)
	r, _ := call(fn,
		uintptr(this.device),
		uintptr(unsafe.Pointer(&heap)),
		uintptr(d3d12HeapFlagNone),
		uintptr(unsafe.Pointer(&desc)),
		uintptr(initState),
		0,
		uintptr(unsafe.Pointer(&iidID3D12Resource)),
		uintptr(unsafe.Pointer(&res)),
	)
	runtime.KeepAlive(heap)
	runtime.KeepAlive(desc)
	if err := hresult(r); err != nil {
		return nil, fmtErr("CreateCommittedResource(sampled)", err)
	}
	if res == nil {
		return nil, fmt.Errorf("d3d12: CreateCommittedResource(sampled) returned nil")
	}
	tex := &Texture{
		width:      w,
		height:     h,
		format:     format,
		samples:    samples,
		resource:   res,
		state:      initState,
		dxgiFormat: dxgiFmt,
		usage:      usage,
	}
	if err := this.attachSRV(tex); err != nil {
		tex.Destroy()
		return nil, err
	}
	return tex, nil
}

func (this *Device) createColorTexture(w, h, mips, samples uint32, format string) (hal.Texture, error) {
	dxgiFmt, err := mapColorFormat(format)
	if err != nil {
		return nil, err
	}
	if this.rtvInc == 0 {
		this.rtvInc = deviceGetDescriptorHandleIncrementSize(this.device, d3d12DescriptorHeapTypeRTV)
		if this.rtvInc == 0 {
			return nil, fmt.Errorf("d3d12: RTV increment size is 0")
		}
	}
	heapDesc := d3d12DescriptorHeapDesc{
		Type:           int32(d3d12DescriptorHeapTypeRTV),
		NumDescriptors: 1,
		Flags:          0,
		NodeMask:       0,
	}
	rtvHeap, err := deviceCreateDescriptorHeap(this.device, &heapDesc)
	if err != nil {
		return nil, fmtErr("CreateDescriptorHeap(RTV)", err)
	}
	rtv := heapGetCPUDescriptorHandleForHeapStart(rtvHeap)

	heap := d3d12HeapProperties{Type: d3d12HeapTypeDefault, CreationNodeMask: 1, VisibleNodeMask: 1}
	desc := d3d12ResourceDesc{
		Dimension:        d3d12ResourceDimensionTexture2D,
		Width:            uint64(w),
		Height:           h,
		DepthOrArraySize: 1,
		MipLevels:        uint16(mips),
		Format:           dxgiFmt,
		SampleDesc:       dxgiSampleDesc{Count: samples},
		Layout:           0,
		Flags:            d3d12ResourceFlagAllowRenderTarget,
	}
	var res unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateCommittedResource)
	r, _ := call(fn,
		uintptr(this.device),
		uintptr(unsafe.Pointer(&heap)),
		uintptr(d3d12HeapFlagNone),
		uintptr(unsafe.Pointer(&desc)),
		uintptr(d3d12ResourceStateRenderTarget),
		0,
		uintptr(unsafe.Pointer(&iidID3D12Resource)),
		uintptr(unsafe.Pointer(&res)),
	)
	runtime.KeepAlive(heap)
	runtime.KeepAlive(desc)
	if err := hresult(r); err != nil {
		release(rtvHeap)
		return nil, fmtErr("CreateCommittedResource(color)", err)
	}
	if res == nil {
		release(rtvHeap)
		return nil, fmt.Errorf("d3d12: CreateCommittedResource(color) returned nil")
	}
	deviceCreateRenderTargetView(this.device, res, rtv)
	return &Texture{
		width:      w,
		height:     h,
		format:     format,
		samples:    samples,
		resource:   res,
		rtv:        rtv,
		rtvHeap:    rtvHeap,
		state:      d3d12ResourceStateRenderTarget,
		dxgiFormat: dxgiFmt,
	}, nil
}

func (this *Device) createDepthTexture(w, h, mips, samples, dxgiFormat uint32, formatName string) (hal.Texture, error) {
	if this.dsvInc == 0 {
		this.dsvInc = deviceGetDescriptorHandleIncrementSize(this.device, d3d12DescriptorHeapTypeDSV)
		if this.dsvInc == 0 {
			return nil, fmt.Errorf("d3d12: DSV increment size is 0")
		}
	}
	heapDesc := d3d12DescriptorHeapDesc{
		Type:           int32(d3d12DescriptorHeapTypeDSV),
		NumDescriptors: 1,
		Flags:          0,
		NodeMask:       0,
	}
	dsvHeap, err := deviceCreateDescriptorHeap(this.device, &heapDesc)
	if err != nil {
		return nil, fmtErr("CreateDescriptorHeap(DSV)", err)
	}
	dsv := heapGetCPUDescriptorHandleForHeapStart(dsvHeap)

	heap := d3d12HeapProperties{Type: d3d12HeapTypeDefault, CreationNodeMask: 1, VisibleNodeMask: 1}
	desc := d3d12ResourceDesc{
		Dimension:        d3d12ResourceDimensionTexture2D,
		Width:            uint64(w),
		Height:           h,
		DepthOrArraySize: 1,
		MipLevels:        uint16(mips),
		Format:           dxgiFormat,
		SampleDesc:       dxgiSampleDesc{Count: samples},
		Layout:           0,
		Flags:            d3d12ResourceFlagAllowDepthStencil,
	}
	var res unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateCommittedResource)
	r, _ := call(fn,
		uintptr(this.device),
		uintptr(unsafe.Pointer(&heap)),
		uintptr(d3d12HeapFlagNone),
		uintptr(unsafe.Pointer(&desc)),
		uintptr(d3d12ResourceStateDepthWrite),
		0,
		uintptr(unsafe.Pointer(&iidID3D12Resource)),
		uintptr(unsafe.Pointer(&res)),
	)
	runtime.KeepAlive(heap)
	runtime.KeepAlive(desc)
	if err := hresult(r); err != nil {
		release(dsvHeap)
		return nil, fmtErr("CreateCommittedResource(depth)", err)
	}
	if res == nil {
		release(dsvHeap)
		return nil, fmt.Errorf("d3d12: CreateCommittedResource(depth) returned nil")
	}
	deviceCreateDepthStencilView(this.device, res, dsv)
	return &Texture{
		width:      w,
		height:     h,
		format:     formatName,
		samples:    samples,
		resource:   res,
		dsv:        dsv,
		dsvHeap:    dsvHeap,
		state:      d3d12ResourceStateDepthWrite,
		dxgiFormat: dxgiFormat,
	}, nil
}
