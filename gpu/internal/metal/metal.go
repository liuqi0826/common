//go:build darwin

// Package metal 在 Metal 上实现 WebGPU 后端（macOS，无 CGO）。
package metal

import (
	"context"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/platform/dl"
)

// Instance 持有已加载的 Metal / objc 库及已解析符号（M0–M2）。
type Instance struct {
	objc       *dl.Lib
	metal      *dl.Lib
	quartz     *dl.Lib
	foundation *dl.Lib

	msgSend      uintptr
	selRegister  uintptr
	getClass     uintptr
	createDevice uintptr // MTLCreateSystemDefaultDevice

	// 缓存的 selectors
	selName                      uintptr
	selUTF8String                uintptr
	selNewCommandQueue           uintptr
	selRelease                   uintptr
	selRetain                    uintptr
	selRegistryID                uintptr
	selLayer                     uintptr // +layer 类方法
	selSetDevice                 uintptr
	selSetPixelFormat            uintptr
	selSetFramebufferOnly        uintptr
	selSetDrawableSize           uintptr
	selNextDrawable              uintptr
	selTexture                   uintptr
	selCommandBuffer             uintptr
	selRenderPassDesc            uintptr // +renderPassDescriptor
	selColorAttachments          uintptr
	selObjectAtIndexed           uintptr
	selSetTexture                uintptr
	selSetLoadAction             uintptr
	selSetStoreAction            uintptr
	selSetClearColor             uintptr
	selRenderEncoderDesc         uintptr
	selEndEncoding               uintptr
	selPresentDrawable           uintptr
	selCommit                    uintptr
	selWaitUntilCompleted        uintptr
	selContentView               uintptr
	selSetWantsLayer             uintptr
	selSetLayer                  uintptr
	selMakeKeyAndOrderFront      uintptr
	selStringWithUTF8            uintptr
	selLocalizedDesc             uintptr
	selNewLibraryWithSource      uintptr
	selNewFunctionWithName       uintptr
	selAlloc                     uintptr
	selInit                      uintptr
	selSetVertexFunction         uintptr
	selSetFragmentFunction       uintptr
	selNewRenderPipelineState    uintptr
	selSetRenderPipelineState    uintptr
	selDrawPrimitives            uintptr
	selNewBufferWithLength       uintptr
	selContents                  uintptr
	selSetVertexBuffer           uintptr
	selSetFragmentBuffer         uintptr
	selSetVertexDescriptor       uintptr
	selLayouts                   uintptr
	selAttributes                uintptr
	selSetStride                 uintptr
	selSetStepFunction           uintptr
	selSetStepRate               uintptr
	selSetFormat                 uintptr
	selSetOffset                 uintptr
	selSetBufferIndex            uintptr
	selNewComputePipelineState   uintptr
	selComputeCommandEncoder     uintptr
	selSetComputePipelineState   uintptr
	selSetBuffer                 uintptr
	selDispatchThreadgroups      uintptr
	selBlitCommandEncoder        uintptr
	selCopyFromBuffer            uintptr
	selSetVisibilityResultBuffer uintptr
	selSetVisibilityResultMode   uintptr
	selCounterSets               uintptr
	selCount                     uintptr
	selSupportsCounterSampling   uintptr
	selSetCounterSet             uintptr
	selSetSampleCount            uintptr
	selSetStorageMode            uintptr
	selNewCounterSampleBuffer    uintptr
	selSampleCountersInBuffer    uintptr
	selResolveCounters           uintptr
}

func CreateInstance(cfg *hal.InstanceConfig) (hal.Instance, error) {
	objc, err := dl.Open("/usr/lib/libobjc.A.dylib")
	if err != nil {
		return nil, fmt.Errorf("metal: objc: %w", err)
	}
	metalPaths := []string{
		"/System/Library/Frameworks/Metal.framework/Metal",
		"/System/Library/Frameworks/Metal.framework/Versions/A/Metal",
	}
	var metal *dl.Lib
	var last error
	for _, p := range metalPaths {
		metal, last = dl.Open(p)
		if last == nil {
			break
		}
	}
	if metal == nil {
		_ = objc.Close()
		return nil, fmt.Errorf("metal: %w", last)
	}
	quartzPaths := []string{
		"/System/Library/Frameworks/QuartzCore.framework/QuartzCore",
		"/System/Library/Frameworks/QuartzCore.framework/Versions/A/QuartzCore",
	}
	var quartz *dl.Lib
	for _, p := range quartzPaths {
		quartz, last = dl.Open(p)
		if last == nil {
			break
		}
	}
	if quartz == nil {
		_ = metal.Close()
		_ = objc.Close()
		return nil, fmt.Errorf("metal: quartzcore: %w", last)
	}
	foundationPaths := []string{
		"/System/Library/Frameworks/Foundation.framework/Foundation",
		"/System/Library/Frameworks/Foundation.framework/Versions/C/Foundation",
	}
	var foundation *dl.Lib
	for _, p := range foundationPaths {
		foundation, last = dl.Open(p)
		if last == nil {
			break
		}
	}
	if foundation == nil {
		_ = quartz.Close()
		_ = metal.Close()
		_ = objc.Close()
		return nil, fmt.Errorf("metal: foundation: %w", last)
	}

	i := &Instance{objc: objc, metal: metal, quartz: quartz, foundation: foundation}
	if err := i.resolve(); err != nil {
		i.destroy()
		return nil, err
	}
	return i, nil
}

func (this *Instance) resolve() error {
	var err error
	must := func(lib *dl.Lib, name string) uintptr {
		if err != nil {
			return 0
		}
		var p uintptr
		p, err = lib.Sym(name)
		return p
	}
	this.msgSend = must(this.objc, "objc_msgSend")
	this.selRegister = must(this.objc, "sel_registerName")
	this.getClass = must(this.objc, "objc_getClass")
	this.createDevice = must(this.metal, "MTLCreateSystemDefaultDevice")
	if err != nil {
		return err
	}
	this.selName = this.sel("name")
	this.selUTF8String = this.sel("UTF8String")
	this.selNewCommandQueue = this.sel("newCommandQueue")
	this.selRelease = this.sel("release")
	this.selRetain = this.sel("retain")
	this.selRegistryID = this.sel("registryID")
	this.selLayer = this.sel("layer")
	this.selSetDevice = this.sel("setDevice:")
	this.selSetPixelFormat = this.sel("setPixelFormat:")
	this.selSetFramebufferOnly = this.sel("setFramebufferOnly:")
	this.selSetDrawableSize = this.sel("setDrawableSize:")
	this.selNextDrawable = this.sel("nextDrawable")
	this.selTexture = this.sel("texture")
	this.selCommandBuffer = this.sel("commandBuffer")
	this.selRenderPassDesc = this.sel("renderPassDescriptor")
	this.selColorAttachments = this.sel("colorAttachments")
	this.selObjectAtIndexed = this.sel("objectAtIndexedSubscript:")
	this.selSetTexture = this.sel("setTexture:")
	this.selSetLoadAction = this.sel("setLoadAction:")
	this.selSetStoreAction = this.sel("setStoreAction:")
	this.selSetClearColor = this.sel("setClearColor:")
	this.selRenderEncoderDesc = this.sel("renderCommandEncoderWithDescriptor:")
	this.selEndEncoding = this.sel("endEncoding")
	this.selPresentDrawable = this.sel("presentDrawable:")
	this.selCommit = this.sel("commit")
	this.selWaitUntilCompleted = this.sel("waitUntilCompleted")
	this.selContentView = this.sel("contentView")
	this.selSetWantsLayer = this.sel("setWantsLayer:")
	this.selSetLayer = this.sel("setLayer:")
	this.selMakeKeyAndOrderFront = this.sel("makeKeyAndOrderFront:")
	this.selStringWithUTF8 = this.sel("stringWithUTF8String:")
	this.selLocalizedDesc = this.sel("localizedDescription")
	this.selNewLibraryWithSource = this.sel("newLibraryWithSource:options:error:")
	this.selNewFunctionWithName = this.sel("newFunctionWithName:")
	this.selAlloc = this.sel("alloc")
	this.selInit = this.sel("init")
	this.selSetVertexFunction = this.sel("setVertexFunction:")
	this.selSetFragmentFunction = this.sel("setFragmentFunction:")
	this.selNewRenderPipelineState = this.sel("newRenderPipelineStateWithDescriptor:error:")
	this.selSetRenderPipelineState = this.sel("setRenderPipelineState:")
	this.selDrawPrimitives = this.sel("drawPrimitives:vertexStart:vertexCount:")
	this.selNewBufferWithLength = this.sel("newBufferWithLength:options:")
	this.selContents = this.sel("contents")
	this.selSetVertexBuffer = this.sel("setVertexBuffer:offset:atIndex:")
	this.selSetFragmentBuffer = this.sel("setFragmentBuffer:offset:atIndex:")
	this.selSetVertexDescriptor = this.sel("setVertexDescriptor:")
	this.selLayouts = this.sel("layouts")
	this.selAttributes = this.sel("attributes")
	this.selSetStride = this.sel("setStride:")
	this.selSetStepFunction = this.sel("setStepFunction:")
	this.selSetStepRate = this.sel("setStepRate:")
	this.selSetFormat = this.sel("setFormat:")
	this.selSetOffset = this.sel("setOffset:")
	this.selSetBufferIndex = this.sel("setBufferIndex:")
	this.selNewComputePipelineState = this.sel("newComputePipelineStateWithFunction:error:")
	this.selComputeCommandEncoder = this.sel("computeCommandEncoder")
	this.selSetComputePipelineState = this.sel("setComputePipelineState:")
	this.selSetBuffer = this.sel("setBuffer:offset:atIndex:")
	this.selDispatchThreadgroups = this.sel("dispatchThreadgroups:threadsPerThreadgroup:")
	this.selBlitCommandEncoder = this.sel("blitCommandEncoder")
	this.selCopyFromBuffer = this.sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:")
	this.selSetVisibilityResultBuffer = this.sel("setVisibilityResultBuffer:")
	this.selSetVisibilityResultMode = this.sel("setVisibilityResultMode:offset:")
	this.selCounterSets = this.sel("counterSets")
	this.selCount = this.sel("count")
	this.selSupportsCounterSampling = this.sel("supportsCounterSampling:")
	this.selSetCounterSet = this.sel("setCounterSet:")
	this.selSetSampleCount = this.sel("setSampleCount:")
	this.selSetStorageMode = this.sel("setStorageMode:")
	this.selNewCounterSampleBuffer = this.sel("newCounterSampleBufferWithDescriptor:error:")
	this.selSampleCountersInBuffer = this.sel("sampleCountersInBuffer:atSampleIndex:withBarrier:")
	this.selResolveCounters = this.sel("resolveCounters:inRange:destinationBuffer:destinationOffset:")
	return nil
}

func (this *Instance) class(name string) uintptr {
	b := append([]byte(name), 0)
	r := dl.Call(this.getClass, uintptr(unsafe.Pointer(&b[0])))
	runtime.KeepAlive(b)
	return r
}

func (this *Instance) sel(name string) uintptr {
	b := append([]byte(name), 0)
	r := dl.Call(this.selRegister, uintptr(unsafe.Pointer(&b[0])))
	runtime.KeepAlive(b)
	return r
}

func (this *Instance) msg(recv, selector uintptr, args ...uintptr) uintptr {
	a := make([]uintptr, 0, 2+len(args))
	a = append(a, recv, selector)
	a = append(a, args...)
	return dl.Call(this.msgSend, a...)
}

func (this *Instance) destroy() {
	if this.foundation != nil {
		_ = this.foundation.Close()
		this.foundation = nil
	}
	if this.quartz != nil {
		_ = this.quartz.Close()
		this.quartz = nil
	}
	if this.metal != nil {
		_ = this.metal.Close()
		this.metal = nil
	}
	if this.objc != nil {
		_ = this.objc.Close()
		this.objc = nil
	}
}

func (this *Instance) RequestAdapter(ctx context.Context, opts *hal.RequestAdapterOptions) (hal.Adapter, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	dev := dl.Call(this.createDevice)
	if dev == 0 {
		return nil, fmt.Errorf("metal: MTLCreateSystemDefaultDevice returned nil")
	}
	name := this.deviceName(dev)
	registryID := this.msg(dev, this.selRegistryID) // 标量在两种 ABI 下均位于低位 uint64
	tsSet, canSample := this.findTimestampSupport(dev)
	return &Adapter{
		inst:                this,
		mtlDevice:           dev,
		name:                name,
		registryID:          uint64(registryID),
		timestampCounterSet: tsSet,
		timestampSupported:  canSample && tsSet != 0,
	}, nil
}

func (this *Instance) deviceName(dev uintptr) string {
	ns := this.msg(dev, this.selName)
	if ns == 0 {
		return "Metal Device"
	}
	cstr := this.msg(ns, this.selUTF8String)
	if cstr == 0 {
		return "Metal Device"
	}
	return goString(cstr)
}

func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	var n int
	for {
		if *(*byte)(unsafe.Pointer(p + uintptr(n))) == 0 {
			break
		}
		n++
		if n > 4096 {
			break
		}
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), n))
}

func (this *Instance) HasWGSLLanguageFeature(string) bool { return false }
func (this *Instance) WGSLLanguageFeatures() []string     { return nil }

// Adapter 包装来自 MTLCreateSystemDefaultDevice 的 id<MTLDevice>（M0）。
type Adapter struct {
	inst                *Instance
	mtlDevice           uintptr
	name                string
	registryID          uint64
	timestampCounterSet uintptr
	timestampSupported  bool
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
	if this.mtlDevice == 0 {
		return nil, fmt.Errorf("metal: nil MTLDevice")
	}
	queue := this.inst.msg(this.mtlDevice, this.inst.selNewCommandQueue)
	if queue == 0 {
		return nil, fmt.Errorf("metal: newCommandQueue failed")
	}
	// 为 Device 生命周期 retain device（CreateSystemDefaultDevice 已返回 +1；
	// 额外再 retain 一次，以便 Adapter 之后如需也可 release）。
	this.inst.msg(this.mtlDevice, this.inst.selRetain)
	period := float64(0)
	if this.timestampSupported {
		// 解析后的 Metal 时间戳在 Apple GPU 上为纳秒；Dawn 从 1.0 起计。
		period = 1.0
	}
	d := &Device{
		inst:                this.inst,
		mtlDevice:           this.mtlDevice,
		mtlQueue:            queue,
		label:               label,
		timestampCounterSet: this.timestampCounterSet,
		timestampSupported:  this.timestampSupported,
		timestampPeriod:     period,
	}
	d.queue = &Queue{dev: d}
	return d, nil
}

func (this *Adapter) Features() []string {
	if this != nil && this.timestampSupported {
		return []string{"timestamp-query"}
	}
	return nil
}
func (this *Adapter) Limits() hal.Limits {
	return hal.Limits{MaxTextureDimension2D: 16384, MaxBufferSize: 1 << 30, MaxBindGroups: 4, MaxColorAttachments: 8}
}
func (this *Adapter) Info() hal.AdapterInfo {
	return hal.AdapterInfo{
		Vendor:       "Apple",
		Device:       fmt.Sprintf("%d", this.registryID),
		Description:  this.name,
		BackendType:  "metal",
		Architecture: "metal",
	}
}
func (this *Adapter) IsFallbackAdapter() bool { return false }

// Device 包装 MTLDevice + MTLCommandQueue（M0）。
type Device struct {
	inst                *Instance
	mtlDevice           uintptr
	mtlQueue            uintptr
	label               string
	queue               *Queue
	timestampCounterSet uintptr
	timestampSupported  bool
	timestampPeriod     float64
}

func (this *Device) Queue() hal.Queue { return this.queue }
func (this *Device) CreateTexture(w, h, depth, mips, samples uint32, dimension, format string, usage uint32) (hal.Texture, error) {
	return &Texture{width: w, height: h, format: format}, nil
}
func (this *Device) CreateShaderModule(code string) (hal.ShaderModule, error) {
	return &ShaderModule{code: code}, nil
}
func (this *Device) CreateCommandEncoder() (hal.CommandEncoder, error) {
	return &CommandEncoder{dev: this}, nil
}
func (this *Device) Destroy() {
	if this == nil || this.inst == nil {
		return
	}
	if this.mtlQueue != 0 {
		this.inst.msg(this.mtlQueue, this.inst.selRelease)
		this.mtlQueue = 0
	}
	if this.mtlDevice != 0 {
		this.inst.msg(this.mtlDevice, this.inst.selRelease)
		this.mtlDevice = 0
	}
}
func (this *Device) Label() string { return this.label }

type Queue struct{ dev *Device }

func (this *Queue) Submit(bufs ...hal.CommandBuffer) {
	if this == nil || this.dev == nil || this.dev.inst == nil {
		return
	}
	i := this.dev.inst
	for _, b := range bufs {
		cb, ok := b.(*CommandBuffer)
		if !ok || cb == nil || !cb.needsSubmit || cb.cmdBuf == 0 {
			continue
		}
		i.msg(cb.cmdBuf, i.selCommit)
		i.msg(cb.cmdBuf, i.selWaitUntilCompleted)
	}
}

func (this *Queue) GetTimestampPeriod() float64 {
	if this == nil || this.dev == nil {
		return 0
	}
	return this.dev.timestampPeriod
}

type Texture struct {
	width, height uint32
	format        string
	mtlTexture    uintptr
	drawable      uintptr
	surface       *Surface
}

func (this *Texture) CreateView() (hal.TextureView, error) { return &TextureView{tex: this}, nil }
func (this *Texture) Width() uint32                        { return this.width }
func (this *Texture) Height() uint32                       { return this.height }
func (this *Texture) Format() string                       { return this.format }
func (this *Texture) SampleCount() uint32                  { return 1 }
func (this *Texture) Destroy()                             {}

type TextureView struct{ tex *Texture }
type ShaderModule struct{ code string }

// RenderPipeline 为公开 HAL API 包装图形 Pipeline。
type RenderPipeline struct {
	pipe *Pipeline
}

type CommandBuffer struct {
	cmdBuf      uintptr
	needsSubmit bool
}
type CommandEncoder struct {
	dev         *Device
	pass        *RenderPass
	compute     *ComputePass
	copies      []bufferCopy
	resolves    []queryResolve
	timestamps  []timestampWrite
	cmdBuf      uintptr
	needsSubmit bool
}

func (this *CommandEncoder) BeginRenderPass(views []hal.TextureView, clearR, clearG, clearB, clearA float64, loadClear bool, depthView hal.TextureView, depthClear float64, depthLoadClear bool, stencilClear uint32, stencilLoadClear bool, resolveView hal.TextureView) hal.RenderPassEncoder {
	_ = depthView
	_ = depthClear
	_ = depthLoadClear
	_ = stencilClear
	_ = stencilLoadClear
	_ = resolveView
	pass := &RenderPass{enc: this, clearR: clearR, clearG: clearG, clearB: clearB, clearA: clearA, loadClear: loadClear}
	if len(views) > 0 {
		if tv, ok := views[0].(*TextureView); ok {
			pass.view = tv
		}
	}
	this.pass = pass
	return pass
}
func (this *CommandEncoder) BeginComputePass() hal.ComputePassEncoder {
	p := &ComputePass{enc: this}
	this.compute = p
	return p
}
func (this *CommandEncoder) CopyBufferToBuffer(src hal.Buffer, srcOff uint64, dst hal.Buffer, dstOff, size uint64) error {
	sb, ok1 := src.(*Buffer)
	db, ok2 := dst.(*Buffer)
	if !ok1 || !ok2 || sb == nil || db == nil || sb.mtlBuffer == 0 || db.mtlBuffer == 0 {
		return fmt.Errorf("metal: CopyBufferToBuffer invalid buffers")
	}
	if size == 0 {
		return nil
	}
	this.copies = append(this.copies, bufferCopy{src: sb, dst: db, srcOff: srcOff, dstOff: dstOff, size: size})
	return nil
}
func (this *CommandEncoder) Finish() (hal.CommandBuffer, error) {
	if this.pass != nil && this.pass.view != nil && this.pass.view.tex != nil && this.pass.view.tex.surface != nil {
		if err := this.pass.view.tex.surface.recordClear(this.pass); err != nil {
			return nil, err
		}
	}
	hasTSResolve := false
	for _, r := range this.resolves {
		if r.qs != nil && r.qs.typ == "timestamp" {
			hasTSResolve = true
			break
		}
	}
	needCompute := (this.compute != nil && this.compute.hasDispatch) ||
		len(this.copies) > 0 ||
		len(this.timestamps) > 0 ||
		hasTSResolve
	if needCompute {
		if err := this.recordComputeWork(); err != nil {
			return nil, err
		}
	}
	return &CommandBuffer{cmdBuf: this.cmdBuf, needsSubmit: this.needsSubmit}, nil
}

type RenderPass struct {
	enc                            *CommandEncoder
	view                           *TextureView
	clearR, clearG, clearB, clearA float64
	loadClear                      bool
	pipeline                       *RenderPipeline
	drawVertexCount                uint32
	drawInstanceCount              uint32
	drawFirstVertex                uint32
	hasDraw                        bool
	occlusionQS                    *QuerySet
	occlusionIndex                 uint32
	occlusionStarted               bool
	occlusionEnded                 bool
	vertexSlots                    [8]struct {
		buf    *Buffer
		offset uint64
		bound  bool
	}
	bindGroups [4]struct {
		group *bindGroup
		bound bool
	}
}

func (this *RenderPass) SetPipeline(rp hal.RenderPipeline) {
	if r, ok := rp.(*RenderPipeline); ok {
		this.pipeline = r
	}
}

func (this *RenderPass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	_ = dynamicOffsets
	if int(index) >= len(this.bindGroups) {
		return
	}
	if group == nil {
		this.bindGroups[index].bound = false
		this.bindGroups[index].group = nil
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok || bg == nil || bg.buffer == nil || bg.buffer.mtlBuffer == 0 {
		return
	}
	this.bindGroups[index].group = bg
	this.bindGroups[index].bound = true
}

func (this *RenderPass) SetStencilReference(uint32) {}

func (this *RenderPass) SetVertexBuffer(slot uint32, buffer hal.Buffer, offset, size uint64) {
	_ = size
	if int(slot) >= len(this.vertexSlots) {
		return
	}
	if buffer == nil {
		this.vertexSlots[slot].bound = false
		this.vertexSlots[slot].buf = nil
		return
	}
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.mtlBuffer == 0 {
		return
	}
	this.vertexSlots[slot].buf = buf
	this.vertexSlots[slot].offset = offset
	this.vertexSlots[slot].bound = true
}

func (this *RenderPass) SetIndexBuffer(hal.Buffer, string, uint64, uint64) {}

func (this *RenderPass) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	if instanceCount == 0 {
		instanceCount = 1
	}
	this.hasDraw = true
	this.drawVertexCount = vertexCount
	this.drawInstanceCount = instanceCount
	this.drawFirstVertex = firstVertex
	_ = firstInstance // Metal drawPrimitives 在此 selector 上无 firstInstance
}

func (this *RenderPass) DrawIndexed(uint32, uint32, uint32, int32, uint32) {}

func (this *RenderPass) End() {}
