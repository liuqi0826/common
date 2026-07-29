//go:build js

// Package wasmgpu 通过浏览器 navigator.gpu 实现 WebGPU 后端。
package wasmgpu

import (
	"context"
	"fmt"
	"syscall/js"
	"time"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

type Instance struct {
	gpu js.Value
}

func CreateInstance(cfg *hal.InstanceConfig) (hal.Instance, error) {
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() || nav.IsNull() {
		return nil, fmt.Errorf("wasmgpu: navigator unavailable")
	}
	gpu := nav.Get("gpu")
	if gpu.IsUndefined() || gpu.IsNull() {
		return nil, fmt.Errorf("wasmgpu: WebGPU not available in this browser")
	}
	return &Instance{gpu: gpu}, nil
}

func (this *Instance) RequestAdapter(ctx context.Context, opts *hal.RequestAdapterOptions) (hal.Adapter, error) {
	optsObj := js.Global().Get("Object").New()
	if opts != nil {
		if opts.PowerPreference != "" {
			optsObj.Set("powerPreference", opts.PowerPreference)
		}
		if opts.ForceFallbackAdapter {
			optsObj.Set("forceFallbackAdapter", true)
		}
	}
	promise := this.gpu.Call("requestAdapter", optsObj)
	adapter, err := await(ctx, promise)
	if err != nil {
		return nil, err
	}
	if adapter.IsNull() || adapter.IsUndefined() {
		return nil, fmt.Errorf("wasmgpu: no adapter")
	}
	a := &Adapter{v: adapter}
	a.cacheInfo()
	a.cacheLimits()
	a.cacheFeatures()
	return a, nil
}

func (this *Instance) CreateSurface(desc *hal.SurfaceDescriptor) (hal.Surface, error) {
	doc := js.Global().Get("document")
	if doc.IsUndefined() || doc.IsNull() {
		return nil, fmt.Errorf("wasmgpu: document unavailable")
	}
	id := "gpu-canvas"
	if desc != nil && desc.Handle.CanvasID != "" {
		id = desc.Handle.CanvasID
	}
	el := doc.Call("getElementById", id)
	if el.IsNull() || el.IsUndefined() {
		el = doc.Call("createElement", "canvas")
		el.Set("id", id)
		body := doc.Get("body")
		if body.IsNull() || body.IsUndefined() {
			// 无头/早期启动：挂到 documentElement 下。
			root := doc.Get("documentElement")
			if root.IsNull() || root.IsUndefined() {
				return nil, fmt.Errorf("wasmgpu: no document body to attach canvas")
			}
			root.Call("appendChild", el)
		} else {
			body.Call("appendChild", el)
		}
	}
	ctx := el.Call("getContext", "webgpu")
	if ctx.IsNull() || ctx.IsUndefined() {
		return nil, fmt.Errorf("wasmgpu: getContext(webgpu) failed")
	}
	return &Surface{canvas: el, ctx: ctx, format: "bgra8unorm"}, nil
}

func (this *Instance) HasWGSLLanguageFeature(string) bool { return true }
func (this *Instance) WGSLLanguageFeatures() []string {
	return []string{"readonly_and_readwrite_storage_textures"}
}

type Adapter struct {
	v        js.Value
	info     hal.AdapterInfo
	limits   hal.Limits
	features []string
}

func (this *Adapter) RequestDevice(ctx context.Context, desc *hal.DeviceDescriptor) (hal.Device, error) {
	descObj := js.Global().Get("Object").New()
	label := ""
	if desc != nil {
		label = desc.Label
		if label != "" {
			descObj.Set("label", label)
		}
		if len(desc.RequiredFeatures) > 0 {
			arr := js.Global().Get("Array").New(len(desc.RequiredFeatures))
			for i, f := range desc.RequiredFeatures {
				arr.SetIndex(i, f)
			}
			descObj.Set("requiredFeatures", arr)
		}
	}
	promise := this.v.Call("requestDevice", descObj)
	dev, err := await(ctx, promise)
	if err != nil {
		return nil, err
	}
	if dev.IsNull() || dev.IsUndefined() {
		return nil, fmt.Errorf("wasmgpu: requestDevice returned null")
	}
	return &Device{v: dev, queue: &Queue{v: dev.Get("queue")}, label: label}, nil
}

func (this *Adapter) Features() []string { return append([]string(nil), this.features...) }
func (this *Adapter) Limits() hal.Limits { return this.limits }
func (this *Adapter) Info() hal.AdapterInfo {
	info := this.info
	if info.BackendType == "" {
		info.BackendType = "webgpu"
	}
	return info
}
func (this *Adapter) IsFallbackAdapter() bool {
	f := this.v.Get("isFallbackAdapter")
	if f.Type() == js.TypeBoolean {
		return f.Bool()
	}
	return false
}

func (this *Adapter) cacheInfo() {
	info := hal.AdapterInfo{
		Vendor: "Browser", Device: "WebGPU", Description: "navigator.gpu", BackendType: "webgpu",
	}
	jsInfo := this.v.Get("info")
	if !jsInfo.IsUndefined() && !jsInfo.IsNull() {
		if v := jsInfo.Get("vendor"); v.Type() == js.TypeString {
			info.Vendor = v.String()
		}
		if v := jsInfo.Get("architecture"); v.Type() == js.TypeString {
			info.Architecture = v.String()
		}
		if v := jsInfo.Get("device"); v.Type() == js.TypeString {
			info.Device = v.String()
		}
		if v := jsInfo.Get("description"); v.Type() == js.TypeString && v.String() != "" {
			info.Description = v.String()
		}
	}
	this.info = info
}

func (this *Adapter) cacheLimits() {
	lim := hal.Limits{
		MaxTextureDimension2D: 8192,
		MaxBufferSize:         1 << 28,
		MaxBindGroups:         4,
		MaxColorAttachments:   8,
	}
	jsLim := this.v.Get("limits")
	if !jsLim.IsUndefined() && !jsLim.IsNull() {
		if n := jsLim.Get("maxTextureDimension2D"); n.Type() == js.TypeNumber {
			lim.MaxTextureDimension2D = uint32(n.Int())
		}
		if n := jsLim.Get("maxBufferSize"); n.Type() == js.TypeNumber {
			lim.MaxBufferSize = uint64(n.Float())
		}
		if n := jsLim.Get("maxBindGroups"); n.Type() == js.TypeNumber {
			lim.MaxBindGroups = uint32(n.Int())
		}
		if n := jsLim.Get("maxColorAttachments"); n.Type() == js.TypeNumber {
			lim.MaxColorAttachments = uint32(n.Int())
		}
	}
	this.limits = lim
}

func (this *Adapter) cacheFeatures() {
	jsFeat := this.v.Get("features")
	if jsFeat.IsUndefined() || jsFeat.IsNull() {
		return
	}
	// GPUSupportedFeatures 可迭代；若存在则优先用 forEach。
	if forEach := jsFeat.Get("forEach"); forEach.Type() == js.TypeFunction {
		var out []string
		cb := js.FuncOf(func(this js.Value, args []js.Value) any {
			if len(args) > 0 && args[0].Type() == js.TypeString {
				out = append(out, args[0].String())
			}
			return nil
		})
		defer cb.Release()
		jsFeat.Call("forEach", cb)
		this.features = out
	}
}

type Device struct {
	v     js.Value
	queue *Queue
	label string
}

func (this *Device) Queue() hal.Queue { return this.queue }
func (this *Device) CreateBuffer(size uint64, usage uint32, mapped bool) (hal.Buffer, error) {
	desc := js.Global().Get("Object").New()
	desc.Set("size", size)
	desc.Set("usage", usage)
	desc.Set("mappedAtCreation", mapped)
	return &Buffer{v: this.v.Call("createBuffer", desc), size: size}, nil
}
func (this *Device) CreateTexture(w, h, depth, mips, samples uint32, dimension, format string, usage uint32) (hal.Texture, error) {
	desc := js.Global().Get("Object").New()
	size := js.Global().Get("Object").New()
	size.Set("width", w)
	size.Set("height", h)
	size.Set("depthOrArrayLayers", depth)
	desc.Set("size", size)
	desc.Set("format", format)
	desc.Set("usage", usage)
	if mips > 0 {
		desc.Set("mipLevelCount", mips)
	}
	if samples > 0 {
		desc.Set("sampleCount", samples)
	}
	if dimension != "" {
		desc.Set("dimension", dimension)
	}
	t := this.v.Call("createTexture", desc)
	return &Texture{v: t, width: w, height: h, format: format}, nil
}
func (this *Device) CreateShaderModule(code string) (hal.ShaderModule, error) {
	desc := js.Global().Get("Object").New()
	desc.Set("code", code)
	return &ShaderModule{v: this.v.Call("createShaderModule", desc)}, nil
}
func (this *Device) CreateCommandEncoder() (hal.CommandEncoder, error) {
	return &CommandEncoder{v: this.v.Call("createCommandEncoder")}, nil
}
func (this *Device) CreateRenderPipeline(desc *hal.RenderPipelineDescriptor) (hal.RenderPipeline, error) {
	if desc == nil {
		return nil, fmt.Errorf("wasmgpu: nil RenderPipelineDescriptor")
	}
	vs, ok := desc.VertexModule.(*ShaderModule)
	if !ok || vs == nil {
		return nil, fmt.Errorf("wasmgpu: CreateRenderPipeline needs vertex shader module")
	}
	vsEntry := desc.VertexEntry
	if vsEntry == "" {
		vsEntry = "vs_main"
	}

	pipe := js.Global().Get("Object").New()
	if desc.Layout != nil {
		if pl, ok := desc.Layout.(*PipelineLayout); ok && pl != nil {
			pipe.Set("layout", pl.v)
		} else {
			pipe.Set("layout", "auto")
		}
	} else {
		pipe.Set("layout", "auto")
	}

	vertex := js.Global().Get("Object").New()
	vertex.Set("module", vs.v)
	vertex.Set("entryPoint", vsEntry)
	if len(desc.VertexBuffers) > 0 {
		bufs := js.Global().Get("Array").New(len(desc.VertexBuffers))
		for i, vb := range desc.VertexBuffers {
			layout := js.Global().Get("Object").New()
			layout.Set("arrayStride", vb.ArrayStride)
			step := vb.StepMode
			if step == "" {
				step = "vertex"
			}
			layout.Set("stepMode", step)
			attrs := js.Global().Get("Array").New(len(vb.Attributes))
			for j, a := range vb.Attributes {
				attr := js.Global().Get("Object").New()
				attr.Set("format", a.Format)
				attr.Set("offset", a.Offset)
				attr.Set("shaderLocation", a.ShaderLocation)
				attrs.SetIndex(j, attr)
			}
			layout.Set("attributes", attrs)
			bufs.SetIndex(i, layout)
		}
		vertex.Set("buffers", bufs)
	}
	pipe.Set("vertex", vertex)

	if desc.FragmentModule != nil {
		fs, ok := desc.FragmentModule.(*ShaderModule)
		if !ok || fs == nil {
			return nil, fmt.Errorf("wasmgpu: invalid fragment shader module")
		}
		fsEntry := desc.FragmentEntry
		if fsEntry == "" {
			fsEntry = "fs_main"
		}
		format := desc.TargetFormat
		if format == "" {
			format = preferredCanvasFormat(js.Global().Get("navigator").Get("gpu"))
		}
		fragment := js.Global().Get("Object").New()
		fragment.Set("module", fs.v)
		fragment.Set("entryPoint", fsEntry)
		target := js.Global().Get("Object").New()
		target.Set("format", format)
		targets := js.Global().Get("Array").New(1)
		targets.SetIndex(0, target)
		fragment.Set("targets", targets)
		pipe.Set("fragment", fragment)
	}

	prim := js.Global().Get("Object").New()
	topo := desc.Topology
	if topo == "" {
		topo = "triangle-list"
	}
	prim.Set("topology", topo)
	pipe.Set("primitive", prim)

	return &RenderPipeline{v: this.v.Call("createRenderPipeline", pipe)}, nil
}

type BindGroupLayout struct{ v js.Value }
type PipelineLayout struct{ v js.Value }
type BindGroup struct{ v js.Value }

func (this *Device) CreateBindGroupLayout(entries []hal.BindGroupLayoutEntry) (hal.BindGroupLayout, error) {
	desc := js.Global().Get("Object").New()
	arr := js.Global().Get("Array").New(len(entries))
	for i, e := range entries {
		ent := js.Global().Get("Object").New()
		ent.Set("binding", e.Binding)
		ent.Set("visibility", e.Visibility)
		if e.BufferType != "" {
			buf := js.Global().Get("Object").New()
			typ := e.BufferType
			if typ == "" {
				typ = "uniform"
			}
			buf.Set("type", typ)
			ent.Set("buffer", buf)
		}
		arr.SetIndex(i, ent)
	}
	desc.Set("entries", arr)
	return &BindGroupLayout{v: this.v.Call("createBindGroupLayout", desc)}, nil
}

func (this *Device) CreatePipelineLayout(layouts []hal.BindGroupLayout) (hal.PipelineLayout, error) {
	desc := js.Global().Get("Object").New()
	arr := js.Global().Get("Array").New(len(layouts))
	for i, l := range layouts {
		bgl, ok := l.(*BindGroupLayout)
		if !ok || bgl == nil {
			return nil, fmt.Errorf("wasmgpu: invalid bind group layout")
		}
		arr.SetIndex(i, bgl.v)
	}
	desc.Set("bindGroupLayouts", arr)
	return &PipelineLayout{v: this.v.Call("createPipelineLayout", desc)}, nil
}

func (this *Device) CreateBindGroup(layout hal.BindGroupLayout, entries []hal.BindGroupEntry) (hal.BindGroup, error) {
	bgl, ok := layout.(*BindGroupLayout)
	if !ok || bgl == nil {
		return nil, fmt.Errorf("wasmgpu: invalid bind group layout")
	}
	desc := js.Global().Get("Object").New()
	desc.Set("layout", bgl.v)
	arr := js.Global().Get("Array").New(len(entries))
	for i, e := range entries {
		ent := js.Global().Get("Object").New()
		ent.Set("binding", e.Binding)
		if e.Buffer != nil {
			buf, ok := e.Buffer.(*Buffer)
			if !ok || buf == nil {
				return nil, fmt.Errorf("wasmgpu: invalid bind group buffer")
			}
			res := js.Global().Get("Object").New()
			res.Set("buffer", buf.v)
			res.Set("offset", e.Offset)
			size := e.Size
			if size == 0 {
				if e.Offset >= buf.size {
					return nil, fmt.Errorf("wasmgpu: bind group buffer offset out of range")
				}
				size = buf.size - e.Offset
			}
			res.Set("size", size)
			ent.Set("resource", res)
		}
		arr.SetIndex(i, ent)
	}
	desc.Set("entries", arr)
	return &BindGroup{v: this.v.Call("createBindGroup", desc)}, nil
}

func (this *Device) CreateComputePipeline(code, entry string, layout hal.PipelineLayout) (hal.ComputePipeline, error) {
	if entry == "" {
		entry = "cs_main"
	}
	modDesc := js.Global().Get("Object").New()
	modDesc.Set("code", code)
	mod := this.v.Call("createShaderModule", modDesc)

	pipe := js.Global().Get("Object").New()
	if pl, ok := layout.(*PipelineLayout); ok && pl != nil {
		pipe.Set("layout", pl.v)
	} else {
		pipe.Set("layout", "auto")
	}
	comp := js.Global().Get("Object").New()
	comp.Set("module", mod)
	comp.Set("entryPoint", entry)
	pipe.Set("compute", comp)
	return &ComputePipeline{v: this.v.Call("createComputePipeline", pipe)}, nil
}
func (this *Device) CreateQuerySet(typ string, count uint32) (hal.QuerySet, error) {
	_ = typ
	_ = count
	return nil, fmt.Errorf("wasmgpu: CreateQuerySet not implemented")
}
func (this *Device) CreateSampler(desc *hal.SamplerDescriptor) (hal.Sampler, error) {
	_ = desc
	return nil, fmt.Errorf("wasmgpu: CreateSampler not implemented")
}
func (this *Device) Destroy() {
	if !this.v.IsUndefined() && !this.v.IsNull() {
		this.v.Call("destroy")
	}
}
func (this *Device) Label() string { return this.label }

type Queue struct{ v js.Value }

func (this *Queue) Submit(bufs ...hal.CommandBuffer) {
	arr := js.Global().Get("Array").New(len(bufs))
	for i, b := range bufs {
		if cb, ok := b.(*CommandBuffer); ok {
			arr.SetIndex(i, cb.v)
		}
	}
	this.v.Call("submit", arr)
}
func (this *Queue) WriteBuffer(buffer hal.Buffer, offset uint64, data []byte) error {
	buf, ok := buffer.(*Buffer)
	if !ok {
		return fmt.Errorf("wasmgpu: invalid buffer")
	}
	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	this.v.Call("writeBuffer", buf.v, offset, u8)
	return nil
}
func (this *Queue) WriteTexture(tex hal.Texture, mipLevel, originX, originY, originZ uint32, data []byte, offset uint64, bytesPerRow, rowsPerImage, width, height, depth uint32) error {
	_ = tex
	_ = mipLevel
	_ = originX
	_ = originY
	_ = originZ
	_ = data
	_ = offset
	_ = bytesPerRow
	_ = rowsPerImage
	_ = width
	_ = height
	_ = depth
	return fmt.Errorf("wasmgpu: WriteTexture not implemented")
}
func (this *Queue) GetTimestampPeriod() float64 {
	if this == nil || this.v.IsUndefined() || this.v.IsNull() {
		return 0
	}
	p := this.v.Get("getTimestampPeriod")
	if p.Type() != js.TypeFunction {
		// 部分浏览器将其作为属性暴露。
		v := this.v.Get("timestampPeriod")
		if v.Type() == js.TypeNumber {
			return v.Float()
		}
		return 0
	}
	return this.v.Call("getTimestampPeriod").Float()
}

type Buffer struct {
	v    js.Value
	size uint64
}

func (this *Buffer) Size() uint64 { return this.size }
func (this *Buffer) Destroy()     { this.v.Call("destroy") }
func (this *Buffer) Map(offset, size uint64) ([]byte, error) {
	if this == nil || this.v.IsUndefined() || this.v.IsNull() {
		return nil, fmt.Errorf("wasmgpu: nil buffer")
	}
	if size == 0 {
		if offset >= this.size {
			return nil, fmt.Errorf("wasmgpu: Map offset out of range")
		}
		size = this.size - offset
	}
	if offset+size > this.size {
		return nil, fmt.Errorf("wasmgpu: Map range out of bounds")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	const gpuMapModeRead = 1
	if _, err := await(ctx, this.v.Call("mapAsync", gpuMapModeRead, offset, size)); err != nil {
		return nil, err
	}
	ab := this.v.Call("getMappedRange", offset, size)
	u8 := js.Global().Get("Uint8Array").New(ab)
	out := make([]byte, int(size))
	js.CopyBytesToGo(out, u8)
	return out, nil
}
func (this *Buffer) Unmap() {
	if this == nil || this.v.IsUndefined() || this.v.IsNull() {
		return
	}
	this.v.Call("unmap")
}

type Texture struct {
	v             js.Value
	width, height uint32
	format        string
}

func (this *Texture) CreateView() (hal.TextureView, error) {
	return &TextureView{v: this.v.Call("createView")}, nil
}
func (this *Texture) Width() uint32       { return this.width }
func (this *Texture) Height() uint32      { return this.height }
func (this *Texture) Format() string      { return this.format }
func (this *Texture) SampleCount() uint32 { return 1 }
func (this *Texture) Destroy()            { this.v.Call("destroy") }

type TextureView struct{ v js.Value }
type ShaderModule struct{ v js.Value }
type RenderPipeline struct{ v js.Value }
type ComputePipeline struct{ v js.Value }
type CommandBuffer struct{ v js.Value }

type CommandEncoder struct{ v js.Value }

func (this *CommandEncoder) BeginRenderPass(colorViews []hal.TextureView, clearR, clearG, clearB, clearA float64, loadClear bool, depthView hal.TextureView, depthClear float64, depthLoadClear bool, stencilClear uint32, stencilLoadClear bool, resolveView hal.TextureView) hal.RenderPassEncoder {
	_ = depthView
	_ = depthClear
	_ = depthLoadClear
	_ = stencilClear
	_ = stencilLoadClear
	_ = resolveView
	desc := js.Global().Get("Object").New()
	atts := js.Global().Get("Array").New(len(colorViews))
	for i, v := range colorViews {
		tv := v.(*TextureView)
		att := js.Global().Get("Object").New()
		att.Set("view", tv.v)
		if loadClear {
			att.Set("loadOp", "clear")
			c := js.Global().Get("Object").New()
			c.Set("r", clearR)
			c.Set("g", clearG)
			c.Set("b", clearB)
			c.Set("a", clearA)
			att.Set("clearValue", c)
		} else {
			att.Set("loadOp", "load")
		}
		att.Set("storeOp", "store")
		atts.SetIndex(i, att)
	}
	desc.Set("colorAttachments", atts)
	return &RenderPass{v: this.v.Call("beginRenderPass", desc)}
}
func (this *CommandEncoder) BeginComputePass() hal.ComputePassEncoder {
	return &ComputePass{v: this.v.Call("beginComputePass")}
}
func (this *CommandEncoder) CopyBufferToBuffer(src hal.Buffer, srcOff uint64, dst hal.Buffer, dstOff, size uint64) error {
	sb, ok1 := src.(*Buffer)
	db, ok2 := dst.(*Buffer)
	if !ok1 || !ok2 || sb == nil || db == nil {
		return fmt.Errorf("wasmgpu: CopyBufferToBuffer invalid buffers")
	}
	if size == 0 {
		return nil
	}
	this.v.Call("copyBufferToBuffer", sb.v, srcOff, db.v, dstOff, size)
	return nil
}
func (this *CommandEncoder) ResolveQuerySet(hal.QuerySet, uint32, uint32, hal.Buffer, uint64) error {
	return fmt.Errorf("wasmgpu: ResolveQuerySet not implemented")
}
func (this *CommandEncoder) WriteTimestamp(hal.QuerySet, uint32) error {
	return fmt.Errorf("wasmgpu: WriteTimestamp not implemented")
}
func (this *CommandEncoder) Finish() (hal.CommandBuffer, error) {
	return &CommandBuffer{v: this.v.Call("finish")}, nil
}

type RenderPass struct{ v js.Value }

func (this *RenderPass) SetPipeline(rp hal.RenderPipeline) {
	if r, ok := rp.(*RenderPipeline); ok {
		this.v.Call("setPipeline", r.v)
	}
}
func (this *RenderPass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	bg, ok := group.(*BindGroup)
	if !ok || bg == nil {
		return
	}
	if len(dynamicOffsets) == 0 {
		this.v.Call("setBindGroup", index, bg.v)
		return
	}
	arr := js.Global().Get("Array").New(len(dynamicOffsets))
	for i, o := range dynamicOffsets {
		arr.SetIndex(i, o)
	}
	this.v.Call("setBindGroup", index, bg.v, arr)
}
func (this *RenderPass) SetVertexBuffer(slot uint32, buffer hal.Buffer, offset, size uint64) {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil {
		return
	}
	if size == 0 {
		if offset >= buf.size {
			return
		}
		size = buf.size - offset
	}
	this.v.Call("setVertexBuffer", slot, buf.v, offset, size)
}
func (this *RenderPass) SetIndexBuffer(hal.Buffer, string, uint64, uint64) {}
func (this *RenderPass) SetStencilReference(uint32)                        {}
func (this *RenderPass) SetOcclusionQuerySet(hal.QuerySet)                 {}
func (this *RenderPass) BeginOcclusionQuery(uint32)                        {}
func (this *RenderPass) EndOcclusionQuery()                                {}
func (this *RenderPass) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	this.v.Call("draw", vertexCount, instanceCount, firstVertex, firstInstance)
}
func (this *RenderPass) DrawIndexed(uint32, uint32, uint32, int32, uint32) {}
func (this *RenderPass) End()                                              { this.v.Call("end") }

type ComputePass struct{ v js.Value }

func (this *ComputePass) SetPipeline(pipe hal.ComputePipeline) {
	if cp, ok := pipe.(*ComputePipeline); ok && cp != nil {
		this.v.Call("setPipeline", cp.v)
	}
}
func (this *ComputePass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	bg, ok := group.(*BindGroup)
	if !ok || bg == nil {
		return
	}
	if len(dynamicOffsets) == 0 {
		this.v.Call("setBindGroup", index, bg.v)
		return
	}
	arr := js.Global().Get("Array").New(len(dynamicOffsets))
	for i, o := range dynamicOffsets {
		arr.SetIndex(i, o)
	}
	this.v.Call("setBindGroup", index, bg.v, arr)
}
func (this *ComputePass) Dispatch(x, y, z uint32) {
	this.v.Call("dispatchWorkgroups", x, y, z)
}
func (this *ComputePass) End() { this.v.Call("end") }

type Surface struct {
	canvas, ctx js.Value
	device      *Device
	format      string
	width       uint32
	height      uint32
	configured  bool
}

func (this *Surface) Configure(device hal.Device, format string, width, height, usage uint32) error {
	d, ok := device.(*Device)
	if !ok {
		return fmt.Errorf("wasmgpu: invalid device")
	}
	if width == 0 {
		width = 1
	}
	if height == 0 {
		height = 1
	}
	if format == "" {
		format = preferredCanvasFormat(this.deviceGPU())
	}
	if usage == 0 {
		usage = 0x10 // GPUTextureUsage.RENDER_ATTACHMENT
	}
	this.device = d
	this.format = format
	this.width = width
	this.height = height
	this.canvas.Set("width", width)
	this.canvas.Set("height", height)

	cfg := js.Global().Get("Object").New()
	cfg.Set("device", d.v)
	cfg.Set("format", format)
	cfg.Set("usage", usage)
	cfg.Set("alphaMode", "opaque")
	this.ctx.Call("configure", cfg)
	this.configured = true
	return nil
}

func (this *Surface) deviceGPU() js.Value {
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() || nav.IsNull() {
		return js.Undefined()
	}
	return nav.Get("gpu")
}

func preferredCanvasFormat(gpu js.Value) string {
	if !gpu.IsUndefined() && !gpu.IsNull() {
		fn := gpu.Get("getPreferredCanvasFormat")
		if fn.Type() == js.TypeFunction {
			v := gpu.Call("getPreferredCanvasFormat")
			if v.Type() == js.TypeString && v.String() != "" {
				return v.String()
			}
		}
	}
	return "bgra8unorm"
}

func (this *Surface) Unconfigure() {
	if !this.ctx.IsUndefined() && !this.ctx.IsNull() {
		this.ctx.Call("unconfigure")
	}
	this.configured = false
}

func (this *Surface) GetCurrentTexture() (hal.Texture, string, error) {
	if !this.configured || this.device == nil {
		return nil, "error", fmt.Errorf("wasmgpu: surface not configured")
	}
	tex := this.ctx.Call("getCurrentTexture")
	if tex.IsNull() || tex.IsUndefined() {
		return nil, "error", fmt.Errorf("wasmgpu: getCurrentTexture failed")
	}
	return &Texture{v: tex, width: this.width, height: this.height, format: this.format}, "success", nil
}

func (this *Surface) Present() error {
	// 浏览器在 queue.submit 后的合成阶段 present；此处无事可做。
	return nil
}

// ClearAndPresent 获取 canvas 纹理、清屏、提交并 present（J1 辅助 / 测试）。
func (this *Surface) ClearAndPresent(clearR, clearG, clearB, clearA float32) error {
	if this.device == nil {
		return fmt.Errorf("wasmgpu: surface not configured")
	}
	tex, _, err := this.GetCurrentTexture()
	if err != nil {
		return err
	}
	view, err := tex.CreateView()
	if err != nil {
		return err
	}
	enc, err := this.device.CreateCommandEncoder()
	if err != nil {
		return err
	}
	pass := enc.BeginRenderPass([]hal.TextureView{view}, float64(clearR), float64(clearG), float64(clearB), float64(clearA), true, nil, 0, false, 0, false, nil)
	pass.End()
	cmd, err := enc.Finish()
	if err != nil {
		return err
	}
	this.device.Queue().Submit(cmd)
	return this.Present()
}

// DrawTriangleAndPresent 清屏、用给定 pipeline 绘制并提交（J2 辅助 / 测试）。
func (this *Surface) DrawTriangleAndPresent(pipeline hal.RenderPipeline, clearR, clearG, clearB, clearA float32) error {
	if this.device == nil {
		return fmt.Errorf("wasmgpu: surface not configured")
	}
	tex, _, err := this.GetCurrentTexture()
	if err != nil {
		return err
	}
	view, err := tex.CreateView()
	if err != nil {
		return err
	}
	enc, err := this.device.CreateCommandEncoder()
	if err != nil {
		return err
	}
	pass := enc.BeginRenderPass([]hal.TextureView{view}, float64(clearR), float64(clearG), float64(clearB), float64(clearA), true, nil, 0, false, 0, false, nil)
	pass.SetPipeline(pipeline)
	pass.Draw(3, 1, 0, 0)
	pass.End()
	cmd, err := enc.Finish()
	if err != nil {
		return err
	}
	this.device.Queue().Submit(cmd)
	return this.Present()
}

func (this *Surface) Capabilities() hal.SurfaceCapabilities {
	pref := preferredCanvasFormat(this.deviceGPU())
	formats := []string{pref}
	if pref != "bgra8unorm" {
		formats = append(formats, "bgra8unorm")
	}
	if pref != "rgba8unorm" {
		formats = append(formats, "rgba8unorm")
	}
	return hal.SurfaceCapabilities{
		Formats: formats, PresentModes: []string{"fifo"}, AlphaModes: []string{"opaque", "premultiplied"},
	}
}

func await(ctx context.Context, promise js.Value) (js.Value, error) {
	done := make(chan struct {
		v   js.Value
		err error
	}, 1)
	then := js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- struct {
			v   js.Value
			err error
		}{v: args[0]}
		return nil
	})
	defer then.Release()
	catch := js.FuncOf(func(this js.Value, args []js.Value) any {
		msg := "promise rejected"
		if len(args) > 0 {
			msg = args[0].String()
		}
		done <- struct {
			v   js.Value
			err error
		}{err: fmt.Errorf("wasmgpu: %s", msg)}
		return nil
	})
	defer catch.Release()
	promise.Call("then", then).Call("catch", catch)
	select {
	case <-ctx.Done():
		return js.Undefined(), ctx.Err()
	case r := <-done:
		return r.v, r.err
	}
}
