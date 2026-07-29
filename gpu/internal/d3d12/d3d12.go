//go:build windows

package d3d12

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/gpu/wgsl"
	"github.com/liuqi0826/common/platform/dl"
)

type Instance struct {
	d3d12Lib *dl.Lib
	dxgiLib  *dl.Lib

	createFactory2 uintptr
	createDevice   uintptr

	factory unsafe.Pointer
}

func CreateInstance(cfg *hal.InstanceConfig) (hal.Instance, error) {
	d3d, err := dl.Open("d3d12.dll")
	if err != nil {
		return nil, fmt.Errorf("d3d12: %w", err)
	}
	dxgi, err := dl.Open("dxgi.dll")
	if err != nil {
		_ = d3d.Close()
		return nil, fmt.Errorf("d3d12: %w", err)
	}
	createFactory2, err := dxgi.Sym("CreateDXGIFactory2")
	if err != nil {
		_ = d3d.Close()
		_ = dxgi.Close()
		return nil, fmt.Errorf("d3d12: CreateDXGIFactory2: %w", err)
	}
	createDevice, err := d3d.Sym("D3D12CreateDevice")
	if err != nil {
		_ = d3d.Close()
		_ = dxgi.Close()
		return nil, fmt.Errorf("d3d12: D3D12CreateDevice: %w", err)
	}

	factory, err := createDXGIFactory(createFactory2, dxgi)
	if err != nil {
		_ = d3d.Close()
		_ = dxgi.Close()
		return nil, err
	}

	return &Instance{
		d3d12Lib:       d3d,
		dxgiLib:        dxgi,
		createFactory2: createFactory2,
		createDevice:   createDevice,
		factory:        factory,
	}, nil
}

func createDXGIFactory(createFactory2 uintptr, dxgi *dl.Lib) (unsafe.Pointer, error) {
	var errs []string
	tryCreate2 := func(iid *guid, name string) (unsafe.Pointer, bool) {
		var factory unsafe.Pointer
		r, _, _ := syscall.Syscall6(createFactory2, 3, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)), 0, 0, 0)
		if err := hresult(r); err != nil {
			errs = append(errs, name+": "+err.Error())
			return nil, false
		}
		return factory, true
	}

	if f, ok := tryCreate2(&iidIDXGIFactory2, "Factory2"); ok {
		return f, nil
	}
	if f, ok := tryCreate2(&iidIDXGIFactory4, "Factory4"); ok {
		return f, nil
	}

	// 回退：CreateDXGIFactory1 + QI
	createFactory1, err := dxgi.Sym("CreateDXGIFactory1")
	if err != nil {
		return nil, fmt.Errorf("d3d12: create factory failed (%v); also no CreateDXGIFactory1: %w", errs, err)
	}
	var base unsafe.Pointer
	r, _, _ := syscall.Syscall(createFactory1, 2, uintptr(unsafe.Pointer(&iidIDXGIFactory1)), uintptr(unsafe.Pointer(&base)), 0)
	if err := hresult(r); err != nil {
		return nil, fmt.Errorf("d3d12: create factory failed (%v); CreateDXGIFactory1: %w", errs, err)
	}
	for _, iid := range []*guid{&iidIDXGIFactory2, &iidIDXGIFactory4} {
		if f, qerr := queryInterface(base, iid); qerr == nil {
			release(base)
			return f, nil
		}
	}
	// Factory1 仍有 EnumAdapters1（索引 13），但没有 CreateSwapChainForHwnd。
	// 仅当日后补充遗留 CreateSwapChain 路径时才保留 Factory1；目前失败。
	release(base)
	return nil, fmt.Errorf("d3d12: IDXGIFactory2 unavailable (%v)", errs)
}

func (this *Instance) RequestAdapter(ctx context.Context, opts *hal.RequestAdapterOptions) (hal.Adapter, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	for idx := uint32(0); ; idx++ {
		adapter, err := factoryEnumAdapters1(this.factory, idx)
		if err != nil {
			break
		}
		var desc dxgiAdapterDesc1
		_ = adapterGetDesc1(adapter, &desc)

		var device unsafe.Pointer
		r, _, _ := syscall.Syscall6(this.createDevice, 4,
			uintptr(adapter),
			uintptr(d3dFeatureLevel11_0),
			uintptr(unsafe.Pointer(&iidID3D12Device)),
			uintptr(unsafe.Pointer(&device)),
			0, 0,
		)
		if hresult(r) != nil || device == nil {
			release(adapter)
			continue
		}
		// 仅探测 —— 随后释放 device；RequestDevice 会新建。
		release(device)

		name := utf16ToString(desc.Description[:])
		return &Adapter{
			inst:        this,
			adapter:     adapter,
			description: name,
			vendorID:    desc.VendorId,
			deviceID:    desc.DeviceId,
		}, nil
	}
	return nil, fmt.Errorf("d3d12: no D3D12-capable adapter")
}

func (this *Instance) CreateSurface(desc *hal.SurfaceDescriptor) (hal.Surface, error) {
	if desc == nil || desc.Handle.HWND == 0 {
		return nil, fmt.Errorf("d3d12: surface requires HWND")
	}
	return &Surface{inst: this, hwnd: desc.Handle.HWND}, nil
}

func (this *Instance) HasWGSLLanguageFeature(string) bool { return false }
func (this *Instance) WGSLLanguageFeatures() []string     { return nil }

type Adapter struct {
	inst        *Instance
	adapter     unsafe.Pointer
	description string
	vendorID    uint32
	deviceID    uint32
}

func (this *Adapter) RequestDevice(ctx context.Context, desc *hal.DeviceDescriptor) (hal.Device, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	label := ""
	if desc != nil {
		label = desc.Label
	}

	nd, err := createNativeDevice(this.inst.createDevice, this.adapter)
	if err != nil {
		return nil, err
	}
	device := nd.ptr

	qaf, err := createQueueAllocatorFence(device)
	if err != nil {
		release(device)
		return nil, err
	}

	list, err := createClosedCommandList(device, qaf.allocator)
	if err != nil {
		qaf.releaseAll()
		release(device)
		return nil, err
	}

	d := &Device{
		label:        label,
		inst:         this.inst,
		device:       device,
		featureLevel: nd.featureLevel,
		nodeCount:    nd.nodeCount,
		queueObj:     qaf.queue,
		allocator:    qaf.allocator,
		list:         list,
		fence:        qaf.fence,
		fenceEvent:   qaf.fenceEvent,
		fenceValue:   1, // createQueueAllocatorFence 已 Signal(1)
		rtvInc:       nd.rtvInc,
	}
	uploadAlloc, err := deviceCreateCommandAllocator(device, d3d12CommandListTypeDirect)
	if err != nil {
		d.Destroy()
		return nil, fmtErr("CreateCommandAllocator(upload)", err)
	}
	uploadList, err := createClosedCommandList(device, uploadAlloc)
	if err != nil {
		release(uploadAlloc)
		d.Destroy()
		return nil, err
	}
	d.uploadAllocator = uploadAlloc
	d.uploadList = uploadList
	d.queue = &Queue{dev: d}
	return d, nil
}

func (this *Adapter) Features() []string {
	return []string{"timestamp-query"}
}
func (this *Adapter) Limits() hal.Limits {
	return hal.Limits{
		MaxTextureDimension2D: 16384,
		MaxBufferSize:         1 << 30,
		MaxBindGroups:         4,
		MaxColorAttachments:   8,
	}
}
func (this *Adapter) Info() hal.AdapterInfo {
	return hal.AdapterInfo{
		Vendor:      fmt.Sprintf("PCI:%04X", this.vendorID),
		Device:      fmt.Sprintf("%04X", this.deviceID),
		Description: this.description,
		BackendType: "d3d12",
	}
}
func (this *Adapter) IsFallbackAdapter() bool { return false }

type Device struct {
	label           string
	inst            *Instance
	device          unsafe.Pointer
	featureLevel    uint32
	nodeCount       uint32
	queueObj        unsafe.Pointer
	allocator       unsafe.Pointer
	list            unsafe.Pointer
	uploadAllocator unsafe.Pointer // 与帧 list 分离，供 WriteTexture 等中途上传
	uploadList      unsafe.Pointer
	fence           unsafe.Pointer
	fenceEvent      uintptr
	fenceValue      uint64
	rtvInc          uint32
	dsvInc          uint32
	queue           *Queue
}

func (this *Device) Queue() hal.Queue { return this.queue }

func (this *Device) waitGPU() error {
	if fenceGetCompletedValue(this.fence) >= this.fenceValue {
		return nil
	}
	if err := fenceSetEventOnCompletion(this.fence, this.fenceValue, this.fenceEvent); err != nil {
		return err
	}
	wait := syscall.NewLazyDLL("kernel32.dll").NewProc("WaitForSingleObject")
	wait.Call(this.fenceEvent, 0xFFFFFFFF)
	return nil
}

func (this *Device) CreateShaderModule(code string) (hal.ShaderModule, error) {
	return &ShaderModule{code: code}, nil
}
func (this *Device) CreateCommandEncoder() (hal.CommandEncoder, error) {
	if err := this.waitGPU(); err != nil {
		return nil, err
	}
	if err := allocatorReset(this.allocator); err != nil {
		return nil, fmtErr("Reset(allocator)", err)
	}
	if err := listReset(this.list, this.allocator, nil); err != nil {
		return nil, fmtErr("Reset(list)", err)
	}
	return &CommandEncoder{dev: this}, nil
}
func (this *Device) CreateRenderPipeline(desc *hal.RenderPipelineDescriptor) (hal.RenderPipeline, error) {
	if desc == nil {
		return nil, fmt.Errorf("d3d12: nil RenderPipelineDescriptor")
	}
	code, err := shaderModuleWGSL(desc.VertexModule, desc.FragmentModule)
	if err != nil {
		return nil, err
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
	vsEntry := desc.VertexEntry
	if vsEntry == "" {
		vsEntry = hlsl.VSEntry
	}
	psEntry := desc.FragmentEntry
	if psEntry == "" {
		psEntry = hlsl.PSEntry
	}

	format := uint32(dxgiFormatB8G8R8A8Unorm)
	switch desc.TargetFormat {
	case "rgba8unorm":
		format = uint32(dxgiFormatR8G8B8A8Unorm)
	case "bgra8unorm", "":
		format = uint32(dxgiFormatB8G8R8A8Unorm)
	default:
		format = uint32(dxgiFormatB8G8R8A8Unorm)
	}

	p, err := this.createPipelineFromHLSL(hlsl.Source, vsEntry, psEntry, hlsl.VSProfile, hlsl.PSProfile, format, desc.VertexBuffers, len(ir.Uniforms) > 0 || len(ir.Textures) > 0 || len(ir.Samplers) > 0, desc)
	if err != nil {
		return nil, err
	}
	strides := make([]uint32, len(desc.VertexBuffers))
	for i, vb := range desc.VertexBuffers {
		strides[i] = uint32(vb.ArrayStride)
	}
	return &RenderPipeline{pipeline: p, strides: strides}, nil
}

func shaderModuleWGSL(vertex, fragment hal.ShaderModule) (string, error) {
	var vCode, fCode string
	if vertex != nil {
		sm, ok := vertex.(*ShaderModule)
		if !ok {
			return "", fmt.Errorf("d3d12: vertex module type %T", vertex)
		}
		vCode = sm.code
	}
	if fragment != nil {
		sm, ok := fragment.(*ShaderModule)
		if !ok {
			return "", fmt.Errorf("d3d12: fragment module type %T", fragment)
		}
		fCode = sm.code
	}
	switch {
	case vCode != "" && fCode != "" && vCode != fCode:
		return vCode + "\n" + fCode, nil
	case vCode != "":
		return vCode, nil
	case fCode != "":
		return fCode, nil
	default:
		return "", fmt.Errorf("d3d12: CreateRenderPipeline needs WGSL shader module code")
	}
}
func (this *Device) Destroy() {
	_ = this.waitGPU()
	if this.fenceEvent != 0 {
		syscall.CloseHandle(syscall.Handle(this.fenceEvent))
		this.fenceEvent = 0
	}
	release(this.fence)
	release(this.uploadList)
	this.uploadList = nil
	release(this.uploadAllocator)
	this.uploadAllocator = nil
	release(this.list)
	release(this.allocator)
	release(this.queueObj)
	release(this.device)
}
func (this *Device) Label() string { return this.label }

type Queue struct{ dev *Device }

func (this *Queue) Submit(bufs ...hal.CommandBuffer) {
	lists := make([]unsafe.Pointer, 0, len(bufs))
	for _, b := range bufs {
		if cb, ok := b.(*CommandBuffer); ok && cb.list != nil {
			lists = append(lists, cb.list)
		}
	}
	if len(lists) == 0 {
		return
	}
	queueExecuteCommandLists(this.dev.queueObj, lists)
	this.dev.fenceValue++
	_ = queueSignal(this.dev.queueObj, this.dev.fence, this.dev.fenceValue)
	_ = this.dev.waitGPU()
}

// submitAndPresent 执行已录制的命令列表、Signal fence、等待，然后 Present。
func (this *Device) submitAndPresent(surface *Surface, lists ...unsafe.Pointer) error {
	if len(lists) == 0 {
		return fmt.Errorf("d3d12: no command lists")
	}
	queueExecuteCommandLists(this.queueObj, lists)
	this.fenceValue++
	if err := queueSignal(this.queueObj, this.fence, this.fenceValue); err != nil {
		return fmtErr("Signal", err)
	}
	if err := this.waitGPU(); err != nil {
		return fmtErr("waitGPU", err)
	}
	if surface != nil {
		if err := surface.Present(); err != nil {
			return err
		}
	}
	return nil
}

// clearAndPresent 录制对当前后台缓冲的清除并 Present（W1.2）。
func (this *Surface) clearAndPresent(r, g, b, a float32) error {
	if !this.configured || this.device == nil {
		return fmt.Errorf("d3d12: surface not configured")
	}
	d := this.device
	tex, _, err := this.GetCurrentTexture()
	if err != nil {
		return err
	}
	bt := tex.(*Texture)
	if bt.resource == nil || bt.rtv.Ptr == 0 {
		return fmt.Errorf("d3d12: invalid backbuffer")
	}

	if err := d.waitGPU(); err != nil {
		return err
	}
	if err := allocatorReset(d.allocator); err != nil {
		return fmtErr("Reset(allocator)", err)
	}
	if err := listReset(d.list, d.allocator, nil); err != nil {
		return fmtErr("Reset(list)", err)
	}

	toRT := d3d12ResourceBarrier{
		Type:        d3d12ResourceBarrierTypeTransition,
		Flags:       d3d12ResourceBarrierFlagNone,
		PResource:   bt.resource,
		Subresource: d3d12ResourceBarrierAllSubresources,
		StateBefore: d3d12ResourceStatePresent,
		StateAfter:  d3d12ResourceStateRenderTarget,
	}
	listResourceBarrier(d.list, []d3d12ResourceBarrier{toRT})
	listOMSetRenderTargets(d.list, bt.rtv)
	listClearRenderTargetView(d.list, bt.rtv, [4]float32{r, g, b, a})

	toPresent := d3d12ResourceBarrier{
		Type:        d3d12ResourceBarrierTypeTransition,
		Flags:       d3d12ResourceBarrierFlagNone,
		PResource:   bt.resource,
		Subresource: d3d12ResourceBarrierAllSubresources,
		StateBefore: d3d12ResourceStateRenderTarget,
		StateAfter:  d3d12ResourceStatePresent,
	}
	listResourceBarrier(d.list, []d3d12ResourceBarrier{toPresent})

	if err := listClose(d.list); err != nil {
		return fmtErr("Close", err)
	}
	return d.submitAndPresent(this, d.list)
}

func (this *Queue) WriteBuffer(buffer hal.Buffer, offset uint64, data []byte) error {
	return writeUploadBuffer(this, buffer, offset, data)
}

func (this *Queue) WriteTexture(tex hal.Texture, mipLevel, originX, originY, originZ uint32, data []byte, offset uint64, bytesPerRow, rowsPerImage, width, height, depth uint32) error {
	return writeTexture(this, tex, mipLevel, originX, originY, originZ, data, offset, bytesPerRow, rowsPerImage, width, height, depth)
}

type Buffer struct {
	size     uint64
	resource unsafe.Pointer
	gpuVA    uint64
	stride   uint32 // 最近一次绑定的 stride 提示；SetVertexBuffer 可按 size 覆盖
	state    uint32
	usage    uint32
	mapped   bool
}

func (this *Buffer) Size() uint64 { return this.size }
func (this *Buffer) Destroy() {
	if this == nil {
		return
	}
	release(this.resource)
	this.resource = nil
	this.gpuVA = 0
}

type Texture struct {
	width, height uint32
	format        string
	samples       uint32
	resource      unsafe.Pointer
	rtv           d3d12CPUDescriptorHandle
	rtvHeap       unsafe.Pointer // 离屏颜色 RTV 堆（swapchain 使用 Surface.rtvHeap）
	dsv           d3d12CPUDescriptorHandle
	dsvHeap       unsafe.Pointer
	srv           d3d12CPUDescriptorHandle
	srvGPU        d3d12GPUDescriptorHandle
	srvHeap       unsafe.Pointer
	state         uint32
	surface       *Surface
	index         uint32
	dxgiFormat    uint32
	usage         uint32
}

func (this *Texture) CreateView() (hal.TextureView, error) {
	return &TextureView{tex: this}, nil
}
func (this *Texture) Width() uint32  { return this.width }
func (this *Texture) Height() uint32 { return this.height }
func (this *Texture) Format() string { return this.format }
func (this *Texture) SampleCount() uint32 {
	if this.samples == 0 {
		return 1
	}
	return this.samples
}
func (this *Texture) Destroy() {
	if this == nil {
		return
	}
	// Swapchain 纹理由 Surface 持有；此处不要释放其资源。
	if this.surface != nil {
		return
	}
	release(this.resource)
	this.resource = nil
	release(this.rtvHeap)
	this.rtvHeap = nil
	release(this.dsvHeap)
	this.dsvHeap = nil
	release(this.srvHeap)
	this.srvHeap = nil
}

type TextureView struct{ tex *Texture }
type ShaderModule struct{ code string }

// RenderPipeline 封装面向 webgpu 公开 API 的 D3D12 图形管线。
type RenderPipeline struct {
	pipeline *Pipeline
	strides  []uint32 // 各顶点缓冲槽位的数组 stride（来自 pipeline desc）
}

type CommandBuffer struct {
	dev  *Device
	list unsafe.Pointer
}

type CommandEncoder struct {
	dev    *Device
	closed bool
}

func (this *CommandEncoder) BeginRenderPass(colorViews []hal.TextureView, clearR, clearG, clearB, clearA float64, loadClear bool, depthView hal.TextureView, depthClear float64, depthLoadClear bool, stencilClear uint32, stencilLoadClear bool, resolveView hal.TextureView) hal.RenderPassEncoder {
	pass := &RenderPass{enc: this}
	if len(colorViews) == 0 {
		return pass
	}
	tv, ok := colorViews[0].(*TextureView)
	if !ok || tv.tex == nil || tv.tex.resource == nil {
		return pass
	}
	tex := tv.tex
	pass.tex = tex

	before := tex.state
	if tex.surface != nil {
		before = d3d12ResourceStatePresent
	}
	if before != d3d12ResourceStateRenderTarget {
		barrier := d3d12ResourceBarrier{
			Type:        d3d12ResourceBarrierTypeTransition,
			Flags:       d3d12ResourceBarrierFlagNone,
			PResource:   tex.resource,
			Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: before,
			StateAfter:  d3d12ResourceStateRenderTarget,
		}
		listResourceBarrier(this.dev.list, []d3d12ResourceBarrier{barrier})
	}
	tex.state = d3d12ResourceStateRenderTarget

	if resolveView != nil {
		if rv, ok := resolveView.(*TextureView); ok && rv.tex != nil && rv.tex.resource != nil {
			pass.resolve = rv.tex
		}
	}

	var depthTex *Texture
	if depthView != nil {
		if dv, ok := depthView.(*TextureView); ok && dv.tex != nil && dv.tex.dsv.Ptr != 0 {
			depthTex = dv.tex
			pass.depth = depthTex
		}
	}

	if depthTex != nil {
		listOMSetRenderTargetsDSV(this.dev.list, tex.rtv, depthTex.dsv)
	} else {
		listOMSetRenderTargets(this.dev.list, tex.rtv)
	}
	listRSSetViewports(this.dev.list, []d3d12Viewport{{
		Width: float32(tex.width), Height: float32(tex.height), MinDepth: 0, MaxDepth: 1,
	}})
	listRSSetScissorRects(this.dev.list, []d3d12Rect{{
		Right: int32(tex.width), Bottom: int32(tex.height),
	}})
	if loadClear {
		color := [4]float32{float32(clearR), float32(clearG), float32(clearB), float32(clearA)}
		listClearRenderTargetView(this.dev.list, tex.rtv, color)
	}
	if depthTex != nil && (depthLoadClear || stencilLoadClear) {
		listClearDepthStencilView(this.dev.list, depthTex.dsv, float32(depthClear), uint8(stencilClear), depthLoadClear, stencilLoadClear)
	}
	return pass
}

func (this *CommandEncoder) Finish() (hal.CommandBuffer, error) {
	if this.closed {
		return nil, fmt.Errorf("d3d12: command encoder already finished")
	}
	this.closed = true
	if err := listClose(this.dev.list); err != nil {
		return nil, fmtErr("Close", err)
	}
	return &CommandBuffer{dev: this.dev, list: this.dev.list}, nil
}

type RenderPass struct {
	enc             *CommandEncoder
	tex             *Texture
	depth           *Texture
	resolve         *Texture
	pipeline        *RenderPipeline
	ended           bool
	occlusionQS     *QuerySet
	activeOcclusion uint32
}

func (this *RenderPass) SetPipeline(rp hal.RenderPipeline) {
	pipe, ok := rp.(*RenderPipeline)
	if !ok || pipe == nil || pipe.pipeline == nil || this.enc == nil {
		return
	}
	this.pipeline = pipe
	listSetGraphicsRootSignature(this.enc.dev.list, pipe.pipeline.rootSig)
	listSetPipelineState(this.enc.dev.list, pipe.pipeline.pso)
	listIASetPrimitiveTopology(this.enc.dev.list, d3dPrimitiveTopologyTriangleList)
}

func (this *RenderPass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	_ = dynamicOffsets
	_ = index
	if this.enc == nil || group == nil {
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok || bg == nil {
		return
	}
	var heaps []unsafe.Pointer
	if bg.hasSRV && bg.srvHeap != nil {
		heaps = append(heaps, bg.srvHeap)
	}
	if bg.hasSampler && bg.sampHeap != nil {
		heaps = append(heaps, bg.sampHeap)
	}
	if len(heaps) > 0 {
		listSetDescriptorHeaps(this.enc.dev.list, heaps)
	}
	if bg.hasCBV && bg.gpuVA != 0 {
		listSetGraphicsRootConstantBufferView(this.enc.dev.list, bg.cbvRoot, bg.gpuVA)
	}
	if bg.hasSRV {
		listSetGraphicsRootDescriptorTable(this.enc.dev.list, bg.srvRoot, bg.srvGPU)
	}
	if bg.hasSampler {
		listSetGraphicsRootDescriptorTable(this.enc.dev.list, bg.sampRoot, bg.sampGPU)
	}
}

func (this *RenderPass) SetVertexBuffer(slot uint32, buffer hal.Buffer, offset, size uint64) {
	if this.enc == nil {
		return
	}
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.resource == nil {
		return
	}
	stride := uint32(0)
	if this.pipeline != nil && int(slot) < len(this.pipeline.strides) {
		stride = this.pipeline.strides[slot]
	}
	if stride == 0 {
		stride = buf.stride
	}
	if stride == 0 {
		stride = 8 // N1 里程碑默认 float32x2
	}
	if size == 0 {
		if offset >= buf.size {
			return
		}
		size = buf.size - offset
	}
	view := d3d12VertexBufferView{
		BufferLocation: buf.gpuVA + offset,
		SizeInBytes:    uint32(size),
		StrideInBytes:  stride,
	}
	listIASetVertexBuffers(this.enc.dev.list, slot, []d3d12VertexBufferView{view})
}

func (this *RenderPass) SetIndexBuffer(buffer hal.Buffer, format string, offset, size uint64) {
	if this.enc == nil {
		return
	}
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.resource == nil {
		return
	}
	dxgi := uint32(dxgiFormatR16Uint)
	switch format {
	case "uint32":
		dxgi = dxgiFormatR32Uint
	case "uint16", "":
		dxgi = dxgiFormatR16Uint
	default:
		return
	}
	if size == 0 {
		if offset >= buf.size {
			return
		}
		size = buf.size - offset
	}
	view := d3d12IndexBufferView{
		BufferLocation: buf.gpuVA + offset,
		SizeInBytes:    uint32(size),
		Format:         dxgi,
	}
	listIASetIndexBuffer(this.enc.dev.list, &view)
}

func (this *RenderPass) SetStencilReference(ref uint32) {
	if this.enc == nil {
		return
	}
	listOMSetStencilRef(this.enc.dev.list, ref)
}

func (this *RenderPass) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	if this.enc == nil || this.pipeline == nil {
		return
	}
	if instanceCount == 0 {
		instanceCount = 1
	}
	listDrawInstanced(this.enc.dev.list, vertexCount, instanceCount, firstVertex, firstInstance)
}

func (this *RenderPass) DrawIndexed(indexCount, instanceCount, firstIndex uint32, baseVertex int32, firstInstance uint32) {
	if this.enc == nil || this.pipeline == nil {
		return
	}
	if instanceCount == 0 {
		instanceCount = 1
	}
	listDrawIndexedInstanced(this.enc.dev.list, indexCount, instanceCount, firstIndex, baseVertex, firstInstance)
}

func (this *RenderPass) End() {
	if this.ended || this.enc == nil || this.tex == nil || this.tex.resource == nil {
		this.ended = true
		return
	}
	this.ended = true
	list := this.enc.dev.list
	if this.resolve != nil && this.resolve.resource != nil && this.tex.samples > 1 {
		// MSAA 颜色 → RESOLVE_SOURCE；resolve 目标 → RESOLVE_DEST；Resolve；若为 swapchain 则 Present。
		src := d3d12ResourceBarrier{
			Type: d3d12ResourceBarrierTypeTransition, Flags: d3d12ResourceBarrierFlagNone,
			PResource: this.tex.resource, Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: d3d12ResourceStateRenderTarget, StateAfter: d3d12ResourceStateResolveSource,
		}
		dstBefore := this.resolve.state
		if this.resolve.surface != nil {
			dstBefore = d3d12ResourceStatePresent
		}
		dst := d3d12ResourceBarrier{
			Type: d3d12ResourceBarrierTypeTransition, Flags: d3d12ResourceBarrierFlagNone,
			PResource: this.resolve.resource, Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: dstBefore, StateAfter: d3d12ResourceStateResolveDest,
		}
		listResourceBarrier(list, []d3d12ResourceBarrier{src, dst})
		dxgiFmt := this.tex.dxgiFormat
		if dxgiFmt == 0 {
			dxgiFmt = this.resolve.dxgiFormat
		}
		if dxgiFmt == 0 {
			dxgiFmt = dxgiFormatB8G8R8A8Unorm
		}
		listResolveSubresource(list, this.resolve.resource, 0, this.tex.resource, 0, dxgiFmt)
		this.tex.state = d3d12ResourceStateResolveSource
		after := uint32(d3d12ResourceStateRenderTarget)
		if this.resolve.surface != nil {
			after = d3d12ResourceStatePresent
		}
		done := d3d12ResourceBarrier{
			Type: d3d12ResourceBarrierTypeTransition, Flags: d3d12ResourceBarrierFlagNone,
			PResource: this.resolve.resource, Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: d3d12ResourceStateResolveDest, StateAfter: after,
		}
		listResourceBarrier(list, []d3d12ResourceBarrier{done})
		this.resolve.state = after
		return
	}
	if this.tex.surface != nil {
		barrier := d3d12ResourceBarrier{
			Type: d3d12ResourceBarrierTypeTransition, Flags: d3d12ResourceBarrierFlagNone,
			PResource: this.tex.resource, Subresource: d3d12ResourceBarrierAllSubresources,
			StateBefore: d3d12ResourceStateRenderTarget, StateAfter: d3d12ResourceStatePresent,
		}
		listResourceBarrier(list, []d3d12ResourceBarrier{barrier})
		this.tex.state = d3d12ResourceStatePresent
	}
}

type Surface struct {
	inst          *Instance
	hwnd          uintptr
	device        *Device
	swapchain     unsafe.Pointer
	rtvHeap       unsafe.Pointer
	buffers       [bufferCount]unsafe.Pointer
	rtvs          [bufferCount]d3d12CPUDescriptorHandle
	width, height uint32
	format        string
	dxgiFormat    uint32
	configured    bool
	frameIndex    uint32
}

func (this *Surface) Configure(device hal.Device, format string, width, height, usage uint32) error {
	d, ok := device.(*Device)
	if !ok {
		return fmt.Errorf("d3d12: invalid device")
	}
	if d.queueObj == nil {
		return fmt.Errorf("d3d12: device has no command queue")
	}
	if this.hwnd == 0 {
		return fmt.Errorf("d3d12: surface HWND is nil")
	}
	if width == 0 {
		width = 1
	}
	if height == 0 {
		height = 1
	}

	wantFormat := format
	if wantFormat == "" {
		wantFormat = "bgra8unorm"
	}
	dxgiFmt := uint32(dxgiFormatB8G8R8A8Unorm)
	if wantFormat == "rgba8unorm" {
		dxgiFmt = dxgiFormatR8G8B8A8Unorm
	}

	// 同一 device + format + 已有 swapchain → ResizeBuffers 路径（W1.3）。
	if this.configured && this.swapchain != nil && this.device == d && this.dxgiFormat == dxgiFmt {
		return this.resize(width, height)
	}

	this.device = d
	this.format = wantFormat
	this.dxgiFormat = dxgiFmt
	this.width = width
	this.height = height

	if err := d.waitGPU(); err != nil {
		return err
	}
	this.releaseSwapchain()

	desc := dxgiSwapChainDesc1{
		Width:       width,
		Height:      height,
		Format:      this.dxgiFormat,
		SampleDesc:  dxgiSampleDesc{Count: 1},
		BufferUsage: dxgiUsageRenderTargetOutput,
		BufferCount: bufferCount,
		Scaling:     dxgiScalingStretch,
		SwapEffect:  dxgiSwapEffectFlipDiscard,
		AlphaMode:   dxgiAlphaModeUnspecified,
	}
	// D3D12 需要直接命令队列，而非 device。
	swap1, err := factoryCreateSwapChainForHwnd(this.inst.factory, d.queueObj, this.hwnd, &desc)
	if err != nil {
		return fmtErr("CreateSwapChainForHwnd", err)
	}
	swap3, err := queryInterface(swap1, &iidIDXGISwapChain3)
	release(swap1)
	if err != nil {
		return fmtErr("QueryInterface(IDXGISwapChain3)", err)
	}
	this.swapchain = swap3

	_ = factoryMakeWindowAssociation(this.inst.factory, this.hwnd, dxgiMwaNoAltEnter)

	heapDesc := d3d12DescriptorHeapDesc{
		Type:           d3d12DescriptorHeapTypeRTV,
		NumDescriptors: bufferCount,
	}
	heap, err := deviceCreateDescriptorHeap(d.device, &heapDesc)
	if err != nil {
		this.releaseSwapchain()
		return fmtErr("CreateDescriptorHeap(RTV)", err)
	}
	this.rtvHeap = heap

	if err := this.acquireBackbuffers(); err != nil {
		this.releaseSwapchain()
		return err
	}
	this.configured = true
	return nil
}

// resize 经 ResizeBuffers 更新 swapchain 尺寸并重建 RTV（W1.3）。
func (this *Surface) resize(width, height uint32) error {
	if width == 0 {
		width = 1
	}
	if height == 0 {
		height = 1
	}
	if this.swapchain == nil || this.device == nil {
		return fmt.Errorf("d3d12: resize requires configured swapchain")
	}
	if width == this.width && height == this.height {
		return nil
	}

	if err := this.device.waitGPU(); err != nil {
		return err
	}
	// ResizeBuffers 前必须释放全部后台缓冲引用，否则 DXGI 返回 DXGI_ERROR_INVALID_CALL。
	this.releaseBackbuffers()

	if err := swapResizeBuffers(this.swapchain, bufferCount, width, height, this.dxgiFormat, 0); err != nil {
		this.configured = false
		return fmtErr("ResizeBuffers", err)
	}
	this.width = width
	this.height = height

	if err := this.acquireBackbuffers(); err != nil {
		this.configured = false
		return err
	}
	this.configured = true
	return nil
}

func (this *Surface) releaseBackbuffers() {
	for i := range this.buffers {
		release(this.buffers[i])
		this.buffers[i] = nil
		this.rtvs[i] = d3d12CPUDescriptorHandle{}
	}
}

func (this *Surface) acquireBackbuffers() error {
	if this.device == nil || this.swapchain == nil || this.rtvHeap == nil {
		return fmt.Errorf("d3d12: acquireBackbuffers: missing swapchain state")
	}
	base := heapGetCPUDescriptorHandleForHeapStart(this.rtvHeap)
	if base.Ptr == 0 {
		return fmt.Errorf("d3d12: invalid RTV heap start")
	}
	for i := uint32(0); i < bufferCount; i++ {
		res, err := swapGetBuffer(this.swapchain, i)
		if err != nil {
			this.releaseBackbuffers()
			return fmtErr(fmt.Sprintf("GetBuffer(%d)", i), err)
		}
		if _, err := mustQI(res, &iidID3D12Resource, "ID3D12Resource"); err != nil {
			release(res)
			this.releaseBackbuffers()
			return err
		}
		this.buffers[i] = res
		this.rtvs[i] = d3d12CPUDescriptorHandle{Ptr: base.Ptr + uintptr(i)*uintptr(this.device.rtvInc)}
		deviceCreateRenderTargetView(this.device.device, res, this.rtvs[i])
	}
	this.frameIndex = swapGetCurrentBackBufferIndex(this.swapchain)
	return nil
}

func (this *Surface) releaseSwapchain() {
	this.releaseBackbuffers()
	release(this.rtvHeap)
	this.rtvHeap = nil
	release(this.swapchain)
	this.swapchain = nil
	this.configured = false
}

func (this *Surface) Unconfigure() {
	if this.device != nil {
		_ = this.device.waitGPU()
	}
	this.releaseSwapchain()
}

func (this *Surface) GetCurrentTexture() (hal.Texture, string, error) {
	if !this.configured || this.swapchain == nil {
		return nil, "error", fmt.Errorf("d3d12: surface not configured")
	}
	idx := swapGetCurrentBackBufferIndex(this.swapchain)
	this.frameIndex = idx
	return &Texture{
		width:      this.width,
		height:     this.height,
		format:     this.format,
		samples:    1,
		resource:   this.buffers[idx],
		rtv:        this.rtvs[idx],
		surface:    this,
		index:      idx,
		state:      d3d12ResourceStatePresent,
		dxgiFormat: this.dxgiFormat,
	}, "success", nil
}

func (this *Surface) Present() error {
	if this.swapchain == nil {
		return fmt.Errorf("d3d12: no swapchain")
	}
	return fmtErr("Present", swapPresent(this.swapchain, 1, 0))
}

func (this *Surface) Capabilities() hal.SurfaceCapabilities {
	return hal.SurfaceCapabilities{
		Formats:      []string{"bgra8unorm", "rgba8unorm"},
		PresentModes: []string{"fifo", "mailbox", "immediate"},
		AlphaModes:   []string{"opaque"},
	}
}
