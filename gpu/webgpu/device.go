package webgpu

import (
	"context"
	"strings"
	"sync"

	"github.com/liuqi0826/common/gpu/internal/backend"
)

type device struct {
	b        backend.Device
	queue    *queue
	label    string
	limits   Limits
	features []FeatureName
	mu       sync.Mutex
	scopes   []errorScope
	onError  func(*Error)
}

func newDevice(b backend.Device) *device {
	d := &device{b: b, label: b.Label(), limits: DefaultLimits()}
	d.queue = &queue{b: b.Queue()}
	return d
}

func (this *device) Features() []FeatureName {
	return append([]FeatureName(nil), this.features...)
}
func (this *device) HasFeature(f FeatureName) bool {
	for _, x := range this.features {
		if x == f {
			return true
		}
	}
	return false
}
func (this *device) Limits() Limits { return this.limits }
func (this *device) Queue() Queue   { return this.queue }

func (this *device) CreateBuffer(desc *BufferDescriptor) (Buffer, error) {
	if desc == nil {
		return nil, this.validationError("CreateBuffer: nil descriptor")
	}
	b, err := this.b.CreateBuffer(desc.Size, uint32(desc.Usage), desc.MappedAtCreation)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &buffer{b: b, usage: desc.Usage, label: desc.Label}, nil
}

func (this *device) CreateTexture(desc *TextureDescriptor) (Texture, error) {
	if desc == nil {
		return nil, this.validationError("CreateTexture: nil descriptor")
	}
	dim := string(desc.Dimension)
	if dim == "" {
		dim = string(TextureDimension2D)
	}
	mips := desc.MipLevelCount
	if mips == 0 {
		mips = 1
	}
	samples := desc.SampleCount
	if samples == 0 {
		samples = 1
	}
	depth := desc.Size.DepthOrArrayLayers
	if depth == 0 {
		depth = 1
	}
	t, err := this.b.CreateTexture(desc.Size.Width, desc.Size.Height, depth, mips, samples, dim, string(desc.Format), uint32(desc.Usage))
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &texture{b: t, label: desc.Label}, nil
}

func (this *device) CreateSampler(desc *SamplerDescriptor) (Sampler, error) {
	hd := &backend.SamplerDescriptor{}
	if desc != nil {
		hd.AddressModeU = string(desc.AddressModeU)
		hd.AddressModeV = string(desc.AddressModeV)
		hd.AddressModeW = string(desc.AddressModeW)
		hd.MagFilter = string(desc.MagFilter)
		hd.MinFilter = string(desc.MinFilter)
		hd.MipmapFilter = string(desc.MipmapFilter)
	}
	s, err := this.b.CreateSampler(hd)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	label := ""
	if desc != nil {
		label = desc.Label
	}
	return &sampler{b: s, label: label}, nil
}

func (this *device) CreateBindGroupLayout(desc *BindGroupLayoutDescriptor) (BindGroupLayout, error) {
	if desc == nil {
		return nil, this.validationError("CreateBindGroupLayout: nil descriptor")
	}
	entries := make([]backend.BindGroupLayoutEntry, 0, len(desc.Entries))
	for _, e := range desc.Entries {
		be := backend.BindGroupLayoutEntry{
			Binding:    e.Binding,
			Visibility: uint32(e.Visibility),
		}
		if e.Buffer != nil {
			be.BufferType = string(e.Buffer.Type)
			if be.BufferType == "" {
				be.BufferType = "uniform"
			}
		}
		if e.Texture != nil {
			be.Texture = true
		}
		if e.Sampler != nil {
			be.Sampler = true
		}
		entries = append(entries, be)
	}
	b, err := this.b.CreateBindGroupLayout(entries)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &bindGroupLayout{b: b, label: desc.Label}, nil
}

func (this *device) CreatePipelineLayout(desc *PipelineLayoutDescriptor) (PipelineLayout, error) {
	if desc == nil {
		return nil, this.validationError("CreatePipelineLayout: nil descriptor")
	}
	layouts := make([]backend.BindGroupLayout, 0, len(desc.BindGroupLayouts))
	for _, l := range desc.BindGroupLayouts {
		if l == nil {
			continue
		}
		bg, ok := l.(*bindGroupLayout)
		if !ok {
			return nil, this.validationError("CreatePipelineLayout: invalid bind group layout")
		}
		layouts = append(layouts, bg.b)
	}
	b, err := this.b.CreatePipelineLayout(layouts)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &pipelineLayout{b: b, label: desc.Label}, nil
}

func (this *device) CreateBindGroup(desc *BindGroupDescriptor) (BindGroup, error) {
	if desc == nil || desc.Layout == nil {
		return nil, this.validationError("CreateBindGroup: nil descriptor or layout")
	}
	layout, ok := desc.Layout.(*bindGroupLayout)
	if !ok {
		return nil, this.validationError("CreateBindGroup: invalid layout")
	}
	entries := make([]backend.BindGroupEntry, 0, len(desc.Entries))
	for _, e := range desc.Entries {
		be := backend.BindGroupEntry{
			Binding: e.Binding,
			Offset:  e.Offset,
			Size:    e.Size,
		}
		if e.Buffer != nil {
			buf, ok := e.Buffer.(*buffer)
			if !ok {
				return nil, this.validationError("CreateBindGroup: invalid buffer entry")
			}
			be.Buffer = buf.b
		}
		if e.TextureView != nil {
			tv, ok := e.TextureView.(*textureView)
			if !ok {
				return nil, this.validationError("CreateBindGroup: invalid texture view entry")
			}
			be.TextureView = tv.b
		}
		if e.Sampler != nil {
			s, ok := e.Sampler.(*sampler)
			if !ok {
				return nil, this.validationError("CreateBindGroup: invalid sampler entry")
			}
			be.Sampler = s.b
		}
		entries = append(entries, be)
	}
	b, err := this.b.CreateBindGroup(layout.b, entries)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &bindGroup{b: b, label: desc.Label}, nil
}

func (this *device) CreateShaderModule(desc *ShaderModuleDescriptor) (ShaderModule, error) {
	if desc == nil {
		return nil, this.validationError("CreateShaderModule: nil descriptor")
	}
	m, err := this.b.CreateShaderModule(desc.Code)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &shaderModule{b: m, code: desc.Code, label: desc.Label}, nil
}

func (this *device) CreateComputePipeline(desc *ComputePipelineDescriptor) (ComputePipeline, error) {
	if desc == nil || desc.Compute.Module == nil {
		return nil, this.validationError("CreateComputePipeline: nil descriptor or module")
	}
	m, ok := desc.Compute.Module.(*shaderModule)
	if !ok {
		return nil, this.validationError("CreateComputePipeline: invalid shader module")
	}
	var layout backend.PipelineLayout
	if desc.Layout != nil {
		if pl, ok := desc.Layout.(*pipelineLayout); ok {
			layout = pl.b
		}
	}
	p, err := this.b.CreateComputePipeline(m.code, desc.Compute.EntryPoint, layout)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &computePipeline{b: p, label: desc.Label}, nil
}

func (this *device) CreateRenderPipeline(desc *RenderPipelineDescriptor) (RenderPipeline, error) {
	if desc == nil {
		return nil, this.validationError("CreateRenderPipeline: nil descriptor")
	}
	bd := &backend.RenderPipelineDescriptor{
		Topology: string(desc.Primitive.Topology),
	}
	if desc.Vertex.Module != nil {
		if m, ok := desc.Vertex.Module.(*shaderModule); ok {
			bd.VertexModule = m.b
		}
		bd.VertexEntry = desc.Vertex.EntryPoint
	}
	for _, vb := range desc.Vertex.Buffers {
		layout := backend.VertexBufferLayout{
			ArrayStride: vb.ArrayStride,
			StepMode:    string(vb.StepMode),
		}
		for _, a := range vb.Attributes {
			layout.Attributes = append(layout.Attributes, backend.VertexAttribute{
				Format:         string(a.Format),
				Offset:         a.Offset,
				ShaderLocation: a.ShaderLocation,
			})
		}
		bd.VertexBuffers = append(bd.VertexBuffers, layout)
	}
	if desc.Fragment != nil && desc.Fragment.Module != nil {
		if m, ok := desc.Fragment.Module.(*shaderModule); ok {
			bd.FragmentModule = m.b
		}
		bd.FragmentEntry = desc.Fragment.EntryPoint
		if len(desc.Fragment.Targets) > 0 {
			bd.TargetFormat = string(desc.Fragment.Targets[0].Format)
		}
	}
	if bd.Topology == "" {
		bd.Topology = string(PrimitiveTopologyTriangleList)
	}
	if desc.Layout != nil {
		if pl, ok := desc.Layout.(*pipelineLayout); ok {
			bd.Layout = pl.b
		}
	}
	if desc.DepthStencil != nil {
		bd.DepthFormat = string(desc.DepthStencil.Format)
		bd.DepthWriteEnabled = desc.DepthStencil.DepthWriteEnabled
		bd.DepthCompare = string(desc.DepthStencil.DepthCompare)
		front := desc.DepthStencil.StencilFront
		back := desc.DepthStencil.StencilBack
		stencilOn := front.Compare != "" || back.Compare != "" ||
			front.PassOp != "" || back.PassOp != "" ||
			desc.DepthStencil.StencilReadMask != 0 || desc.DepthStencil.StencilWriteMask != 0 ||
			strings.Contains(bd.DepthFormat, "stencil")
		if stencilOn {
			bd.StencilEnabled = true
			bd.StencilFront = backend.StencilFaceState{
				Compare: string(front.Compare), FailOp: string(front.FailOp),
				DepthFailOp: string(front.DepthFailOp), PassOp: string(front.PassOp),
			}
			bd.StencilBack = backend.StencilFaceState{
				Compare: string(back.Compare), FailOp: string(back.FailOp),
				DepthFailOp: string(back.DepthFailOp), PassOp: string(back.PassOp),
			}
			bd.StencilReadMask = desc.DepthStencil.StencilReadMask
			bd.StencilWriteMask = desc.DepthStencil.StencilWriteMask
			if bd.StencilReadMask == 0 {
				bd.StencilReadMask = 0xffffffff
			}
			if bd.StencilWriteMask == 0 {
				bd.StencilWriteMask = 0xffffffff
			}
		}
	}
	bd.SampleCount = desc.Multisample.Count
	bd.SampleMask = desc.Multisample.Mask
	bd.CullMode = string(desc.Primitive.CullMode)
	if desc.Fragment != nil && len(desc.Fragment.Targets) > 0 && desc.Fragment.Targets[0].Blend != nil {
		bl := desc.Fragment.Targets[0].Blend
		bd.Blend = &backend.BlendState{
			Color: backend.BlendComponent{
				Operation: string(bl.Color.Operation),
				SrcFactor: string(bl.Color.SrcFactor),
				DstFactor: string(bl.Color.DstFactor),
			},
			Alpha: backend.BlendComponent{
				Operation: string(bl.Alpha.Operation),
				SrcFactor: string(bl.Alpha.SrcFactor),
				DstFactor: string(bl.Alpha.DstFactor),
			},
		}
	}
	p, err := this.b.CreateRenderPipeline(bd)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &renderPipeline{b: p, label: desc.Label}, nil
}

func (this *device) CreateCommandEncoder(desc *CommandEncoderDescriptor) (CommandEncoder, error) {
	enc, err := this.b.CreateCommandEncoder()
	if err != nil {
		return nil, this.wrapErr(err)
	}
	label := ""
	if desc != nil {
		label = desc.Label
	}
	return &commandEncoder{b: enc, label: label}, nil
}

func (this *device) CreateRenderBundleEncoder(desc *RenderBundleEncoderDescriptor) (RenderBundleEncoder, error) {
	return nil, this.wrapErr(ErrNotImplemented)
}

func (this *device) CreateQuerySet(desc *QuerySetDescriptor) (QuerySet, error) {
	if desc == nil || desc.Count == 0 {
		return nil, this.validationError("CreateQuerySet: nil descriptor or zero count")
	}
	switch desc.Type {
	case QueryTypeOcclusion, QueryTypeTimestamp:
	default:
		return nil, this.validationError("CreateQuerySet: invalid query type")
	}
	b, err := this.b.CreateQuerySet(string(desc.Type), desc.Count)
	if err != nil {
		return nil, this.wrapErr(err)
	}
	return &querySet{b: b, typ: desc.Type, count: desc.Count, label: desc.Label}, nil
}

type querySet struct {
	b     backend.QuerySet
	typ   QueryType
	count uint32
	label string
}

func (this *querySet) Type() QueryType       { return this.typ }
func (this *querySet) Count() uint32         { return this.count }
func (this *querySet) Destroy()              { this.b.Destroy() }
func (this *querySet) Label() string         { return this.label }
func (this *querySet) SetLabel(label string) { this.label = label }

func (this *device) Lost(ctx context.Context) (DeviceLostReason, string, error) {
	<-ctx.Done()
	return DeviceLostReasonDestroyed, "context canceled", ctx.Err()
}
func (this *device) Destroy()              { this.b.Destroy() }
func (this *device) Label() string         { return this.label }
func (this *device) SetLabel(label string) { this.label = label }

type queue struct {
	b     backend.Queue
	label string
}

func (this *queue) Submit(buffers ...CommandBuffer) {
	bufs := make([]backend.CommandBuffer, 0, len(buffers))
	for _, b := range buffers {
		if cb, ok := b.(*commandBuffer); ok {
			bufs = append(bufs, cb.b)
		}
	}
	this.b.Submit(bufs...)
}

func (this *queue) OnSubmittedWorkDone(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func (this *queue) WriteBuffer(buf Buffer, offset uint64, data []byte) error {
	b, ok := buf.(*buffer)
	if !ok {
		return ErrValidation
	}
	return this.b.WriteBuffer(b.b, offset, data)
}

func (this *queue) WriteTexture(dest *ImageCopyTexture, data []byte, layout *ImageCopyBuffer, size Extent3D) error {
	if dest == nil || dest.Texture == nil {
		return ErrValidation
	}
	tex, ok := dest.Texture.(*texture)
	if !ok {
		return ErrValidation
	}
	var bytesPerRow, rowsPerImage uint32
	var offset uint64
	if layout != nil {
		bytesPerRow = layout.BytesPerRow
		rowsPerImage = layout.RowsPerImage
		offset = layout.Offset
	}
	depth := size.DepthOrArrayLayers
	if depth == 0 {
		depth = 1
	}
	return this.b.WriteTexture(tex.b, dest.MipLevel, dest.Origin.X, dest.Origin.Y, dest.Origin.Z,
		data, offset, bytesPerRow, rowsPerImage, size.Width, size.Height, depth)
}

func (this *queue) CopyExternalImageToTexture() error { return ErrNotImplemented }
func (this *queue) GetTimestampPeriod() float64       { return this.b.GetTimestampPeriod() }
func (this *queue) Label() string                     { return this.label }
func (this *queue) SetLabel(label string)             { this.label = label }

type buffer struct {
	b      backend.Buffer
	usage  BufferUsage
	label  string
	state  BufferMapState
	mapped []byte
}

func (this *buffer) Size() uint64             { return this.b.Size() }
func (this *buffer) Usage() BufferUsage       { return this.usage }
func (this *buffer) MapState() BufferMapState { return this.state }
func (this *buffer) MapAsync(ctx context.Context, mode MapMode, offset, size uint64) error {
	_ = ctx
	if mode&MapModeRead == 0 {
		return ErrNotImplemented
	}
	data, err := this.b.Map(offset, size)
	if err != nil {
		return err
	}
	this.mapped = data
	this.state = BufferMapStateMapped
	return nil
}
func (this *buffer) GetMappedRange(offset, size uint64) ([]byte, error) {
	if this.state != BufferMapStateMapped || this.mapped == nil {
		return nil, ErrValidation
	}
	if size == 0 {
		size = uint64(len(this.mapped)) - offset
	}
	if offset+size > uint64(len(this.mapped)) {
		return nil, ErrValidation
	}
	return this.mapped[offset : offset+size], nil
}
func (this *buffer) Unmap() error {
	this.b.Unmap()
	this.mapped = nil
	this.state = BufferMapStateUnmapped
	return nil
}
func (this *buffer) Destroy()              { this.b.Destroy() }
func (this *buffer) Label() string         { return this.label }
func (this *buffer) SetLabel(label string) { this.label = label }

type texture struct {
	b     backend.Texture
	label string
}

func (this *texture) CreateView(desc *TextureViewDescriptor) (TextureView, error) {
	v, err := this.b.CreateView()
	if err != nil {
		return nil, err
	}
	label := ""
	if desc != nil {
		label = desc.Label
	}
	return &textureView{b: v, label: label}, nil
}
func (this *texture) Width() uint32              { return this.b.Width() }
func (this *texture) Height() uint32             { return this.b.Height() }
func (this *texture) DepthOrArrayLayers() uint32 { return 1 }
func (this *texture) MipLevelCount() uint32      { return 1 }
func (this *texture) SampleCount() uint32 {
	return this.b.SampleCount()
}
func (this *texture) Dimension() TextureDimension { return TextureDimension2D }
func (this *texture) Format() TextureFormat       { return TextureFormat(this.b.Format()) }
func (this *texture) Usage() TextureUsage         { return TextureUsageRenderAttachment }
func (this *texture) Destroy()                    { this.b.Destroy() }
func (this *texture) Label() string               { return this.label }
func (this *texture) SetLabel(label string)       { this.label = label }

type textureView struct {
	b     backend.TextureView
	label string
}

func (this *textureView) Label() string         { return this.label }
func (this *textureView) SetLabel(label string) { this.label = label }

type sampler struct {
	b     backend.Sampler
	label string
}

func (this *sampler) Label() string         { return this.label }
func (this *sampler) SetLabel(label string) { this.label = label }

type shaderModule struct {
	b     backend.ShaderModule
	code  string
	label string
}

func (this *shaderModule) GetCompilationInfo(ctx context.Context) (*CompilationInfo, error) {
	return &CompilationInfo{}, nil
}
func (this *shaderModule) Label() string         { return this.label }
func (this *shaderModule) SetLabel(label string) { this.label = label }

type renderPipeline struct {
	b     backend.RenderPipeline
	label string
}

type bindGroupLayout struct {
	b     backend.BindGroupLayout
	label string
}

func (this *bindGroupLayout) Label() string         { return this.label }
func (this *bindGroupLayout) SetLabel(label string) { this.label = label }

type pipelineLayout struct {
	b     backend.PipelineLayout
	label string
}

func (this *pipelineLayout) Label() string         { return this.label }
func (this *pipelineLayout) SetLabel(label string) { this.label = label }

type bindGroup struct {
	b     backend.BindGroup
	label string
}

func (this *bindGroup) Label() string         { return this.label }
func (this *bindGroup) SetLabel(label string) { this.label = label }

func (this *renderPipeline) GetBindGroupLayout(index uint32) BindGroupLayout { return nil }
func (this *renderPipeline) Label() string                                   { return this.label }
func (this *renderPipeline) SetLabel(label string)                           { this.label = label }

type computePipeline struct {
	b     backend.ComputePipeline
	label string
}

func (this *computePipeline) GetBindGroupLayout(index uint32) BindGroupLayout { return nil }
func (this *computePipeline) Label() string                                   { return this.label }
func (this *computePipeline) SetLabel(label string)                           { this.label = label }

type commandEncoder struct {
	b     backend.CommandEncoder
	label string
}

func (this *commandEncoder) BeginRenderPass(desc *RenderPassDescriptor) RenderPassEncoder {
	var views []backend.TextureView
	var r, g, b, a float64
	loadClear := false
	if desc != nil && len(desc.ColorAttachments) > 0 {
		att := desc.ColorAttachments[0]
		if tv, ok := att.View.(*textureView); ok {
			views = append(views, tv.b)
		}
		r, g, b, a = att.ClearValue.R, att.ClearValue.G, att.ClearValue.B, att.ClearValue.A
		loadClear = att.LoadOp == LoadOpClear
	}
	var depthView backend.TextureView
	depthClear := 1.0
	depthLoadClear := false
	stencilClear := uint32(0)
	stencilLoadClear := false
	var resolveView backend.TextureView
	if desc != nil && len(desc.ColorAttachments) > 0 {
		att := desc.ColorAttachments[0]
		if att.ResolveTarget != nil {
			if tv, ok := att.ResolveTarget.(*textureView); ok {
				resolveView = tv.b
			}
		}
	}
	if desc != nil && desc.DepthStencilAttachment != nil {
		ds := desc.DepthStencilAttachment
		if tv, ok := ds.View.(*textureView); ok {
			depthView = tv.b
		}
		depthClear = float64(ds.DepthClearValue)
		depthLoadClear = ds.DepthLoadOp == LoadOpClear
		stencilClear = ds.StencilClearValue
		stencilLoadClear = ds.StencilLoadOp == LoadOpClear
	}
	pass := &renderPassEncoder{b: this.b.BeginRenderPass(views, r, g, b, a, loadClear, depthView, depthClear, depthLoadClear, stencilClear, stencilLoadClear, resolveView)}
	if desc != nil && desc.OcclusionQuerySet != nil {
		if qs, ok := desc.OcclusionQuerySet.(*querySet); ok && qs != nil {
			pass.b.SetOcclusionQuerySet(qs.b)
		}
	}
	return pass
}

func (this *commandEncoder) BeginComputePass(desc *ComputePassDescriptor) ComputePassEncoder {
	_ = desc
	return &computePassEncoder{b: this.b.BeginComputePass()}
}

func (this *commandEncoder) CopyBufferToBuffer(src Buffer, srcOffset uint64, dst Buffer, dstOffset, size uint64) {
	sb, ok1 := src.(*buffer)
	db, ok2 := dst.(*buffer)
	if !ok1 || !ok2 {
		return
	}
	_ = this.b.CopyBufferToBuffer(sb.b, srcOffset, db.b, dstOffset, size)
}
func (this *commandEncoder) CopyBufferToTexture(src *ImageCopyBuffer, dst *ImageCopyTexture, copySize Extent3D) {
}
func (this *commandEncoder) CopyTextureToBuffer(src *ImageCopyTexture, dst *ImageCopyBuffer, copySize Extent3D) {
}
func (this *commandEncoder) CopyTextureToTexture(src, dst *ImageCopyTexture, copySize Extent3D) {}
func (this *commandEncoder) ClearBuffer(buffer Buffer, offset, size uint64)                     {}
func (this *commandEncoder) WriteTimestamp(qsIn QuerySet, queryIndex uint32) {
	qs, ok := qsIn.(*querySet)
	if !ok || qs == nil {
		return
	}
	_ = this.b.WriteTimestamp(qs.b, queryIndex)
}
func (this *commandEncoder) ResolveQuerySet(qsIn QuerySet, firstQuery, queryCount uint32, dest Buffer, destOffset uint64) {
	qs, ok1 := qsIn.(*querySet)
	db, ok2 := dest.(*buffer)
	if !ok1 || !ok2 || qs == nil || db == nil {
		return
	}
	_ = this.b.ResolveQuerySet(qs.b, firstQuery, queryCount, db.b, destOffset)
}
func (this *commandEncoder) Finish(desc *CommandBufferDescriptor) (CommandBuffer, error) {
	cb, err := this.b.Finish()
	if err != nil {
		return nil, err
	}
	label := ""
	if desc != nil {
		label = desc.Label
	}
	return &commandBuffer{b: cb, label: label}, nil
}
func (this *commandEncoder) PushDebugGroup(groupLabel string)     {}
func (this *commandEncoder) PopDebugGroup()                       {}
func (this *commandEncoder) InsertDebugMarker(markerLabel string) {}
func (this *commandEncoder) Label() string                        { return this.label }
func (this *commandEncoder) SetLabel(label string)                { this.label = label }

type commandBuffer struct {
	b     backend.CommandBuffer
	label string
}

func (this *commandBuffer) Label() string         { return this.label }
func (this *commandBuffer) SetLabel(label string) { this.label = label }

type renderPassEncoder struct {
	b backend.RenderPassEncoder
}

func (this *renderPassEncoder) SetPipeline(pipeline RenderPipeline) {
	if rp, ok := pipeline.(*renderPipeline); ok {
		this.b.SetPipeline(rp.b)
	}
}
func (this *renderPassEncoder) SetBindGroup(index uint32, group BindGroup, dynamicOffsets []uint32) {
	if group == nil {
		this.b.SetBindGroup(index, nil, dynamicOffsets)
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok {
		return
	}
	this.b.SetBindGroup(index, bg.b, dynamicOffsets)
}
func (this *renderPassEncoder) SetVertexBuffer(slot uint32, buf Buffer, offset, size uint64) {
	if buf == nil {
		this.b.SetVertexBuffer(slot, nil, offset, size)
		return
	}
	b, ok := buf.(*buffer)
	if !ok {
		return
	}
	this.b.SetVertexBuffer(slot, b.b, offset, size)
}
func (this *renderPassEncoder) SetIndexBuffer(buf Buffer, format IndexFormat, offset, size uint64) {
	if buf == nil {
		this.b.SetIndexBuffer(nil, string(format), offset, size)
		return
	}
	b, ok := buf.(*buffer)
	if !ok {
		return
	}
	this.b.SetIndexBuffer(b.b, string(format), offset, size)
}
func (this *renderPassEncoder) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	this.b.Draw(vertexCount, instanceCount, firstVertex, firstInstance)
}
func (this *renderPassEncoder) DrawIndexed(indexCount, instanceCount, firstIndex uint32, baseVertex int32, firstInstance uint32) {
	this.b.DrawIndexed(indexCount, instanceCount, firstIndex, baseVertex, firstInstance)
}
func (this *renderPassEncoder) DrawIndirect(indirectBuffer Buffer, indirectOffset uint64)        {}
func (this *renderPassEncoder) DrawIndexedIndirect(indirectBuffer Buffer, indirectOffset uint64) {}
func (this *renderPassEncoder) SetViewport(x, y, width, height, minDepth, maxDepth float32)      {}
func (this *renderPassEncoder) SetScissorRect(x, y, width, height uint32)                        {}
func (this *renderPassEncoder) SetBlendConstant(color Color)                                     {}
func (this *renderPassEncoder) SetStencilReference(ref uint32) {
	this.b.SetStencilReference(ref)
}
func (this *renderPassEncoder) BeginOcclusionQuery(queryIndex uint32) {
	this.b.BeginOcclusionQuery(queryIndex)
}
func (this *renderPassEncoder) EndOcclusionQuery() {
	this.b.EndOcclusionQuery()
}
func (this *renderPassEncoder) ExecuteBundles(bundles ...RenderBundle) {}
func (this *renderPassEncoder) PushDebugGroup(groupLabel string)       {}
func (this *renderPassEncoder) PopDebugGroup()                         {}
func (this *renderPassEncoder) InsertDebugMarker(markerLabel string)   {}
func (this *renderPassEncoder) End()                                   { this.b.End() }

type computePassEncoder struct {
	b backend.ComputePassEncoder
}

func (this *computePassEncoder) SetPipeline(pipeline ComputePipeline) {
	if cp, ok := pipeline.(*computePipeline); ok {
		this.b.SetPipeline(cp.b)
	}
}
func (this *computePassEncoder) SetBindGroup(index uint32, group BindGroup, dynamicOffsets []uint32) {
	if group == nil {
		this.b.SetBindGroup(index, nil, dynamicOffsets)
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok {
		return
	}
	this.b.SetBindGroup(index, bg.b, dynamicOffsets)
}
func (this *computePassEncoder) DispatchWorkgroups(x, y, z uint32) {
	this.b.Dispatch(x, y, z)
}
func (this *computePassEncoder) DispatchWorkgroupsIndirect(indirectBuffer Buffer, indirectOffset uint64) {
}
func (this *computePassEncoder) PushDebugGroup(groupLabel string)     {}
func (this *computePassEncoder) PopDebugGroup()                       {}
func (this *computePassEncoder) InsertDebugMarker(markerLabel string) {}
func (this *computePassEncoder) End()                                 { this.b.End() }

type stubComputePass struct{}

func (this *stubComputePass) SetPipeline(pipeline ComputePipeline) {}
func (this *stubComputePass) SetBindGroup(index uint32, bindGroup BindGroup, dynamicOffsets []uint32) {
}
func (this *stubComputePass) DispatchWorkgroups(x, y, z uint32) {}
func (this *stubComputePass) DispatchWorkgroupsIndirect(indirectBuffer Buffer, indirectOffset uint64) {
}
func (this *stubComputePass) PushDebugGroup(groupLabel string)     {}
func (this *stubComputePass) PopDebugGroup()                       {}
func (this *stubComputePass) InsertDebugMarker(markerLabel string) {}
func (this *stubComputePass) End()                                 {}
