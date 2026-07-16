package webgpu

import "context"

// Instance 是 WebGPU 入口。
type Instance interface {
	RequestAdapter(ctx context.Context, opts *RequestAdapterOptions) (Adapter, error)
	CreateSurface(desc *SurfaceDescriptor) (Surface, error)
	HasWGSLLanguageFeature(feature string) bool
	WGSLLanguageFeatures() []string
}

// Adapter 对应 GPUAdapter。
type Adapter interface {
	RequestDevice(ctx context.Context, desc *DeviceDescriptor) (Device, error)
	Features() []FeatureName
	HasFeature(f FeatureName) bool
	Limits() Limits
	Info() AdapterInfo
	IsFallbackAdapter() bool
}

// Device 对应 GPUDevice。
type Device interface {
	Features() []FeatureName
	HasFeature(f FeatureName) bool
	Limits() Limits
	Queue() Queue
	CreateBuffer(desc *BufferDescriptor) (Buffer, error)
	CreateTexture(desc *TextureDescriptor) (Texture, error)
	CreateSampler(desc *SamplerDescriptor) (Sampler, error)
	CreateBindGroupLayout(desc *BindGroupLayoutDescriptor) (BindGroupLayout, error)
	CreatePipelineLayout(desc *PipelineLayoutDescriptor) (PipelineLayout, error)
	CreateBindGroup(desc *BindGroupDescriptor) (BindGroup, error)
	CreateShaderModule(desc *ShaderModuleDescriptor) (ShaderModule, error)
	CreateComputePipeline(desc *ComputePipelineDescriptor) (ComputePipeline, error)
	CreateRenderPipeline(desc *RenderPipelineDescriptor) (RenderPipeline, error)
	CreateCommandEncoder(desc *CommandEncoderDescriptor) (CommandEncoder, error)
	CreateRenderBundleEncoder(desc *RenderBundleEncoderDescriptor) (RenderBundleEncoder, error)
	CreateQuerySet(desc *QuerySetDescriptor) (QuerySet, error)
	PushErrorScope(filter ErrorType)
	PopErrorScope(ctx context.Context) (*Error, error)
	SetUncapturedErrorCallback(fn func(*Error))
	Lost(ctx context.Context) (DeviceLostReason, string, error)
	Destroy()
	Label() string
	SetLabel(label string)
}

// Queue 对应 GPUQueue。
type Queue interface {
	Submit(buffers ...CommandBuffer)
	OnSubmittedWorkDone(ctx context.Context) error
	WriteBuffer(buffer Buffer, offset uint64, data []byte) error
	WriteTexture(dest *ImageCopyTexture, data []byte, layout *ImageCopyBuffer, size Extent3D) error
	CopyExternalImageToTexture( /* 预留 */ ) error
	GetTimestampPeriod() float64
	Label() string
	SetLabel(label string)
}

// Buffer 对应 GPUBuffer。
type Buffer interface {
	Size() uint64
	Usage() BufferUsage
	MapState() BufferMapState
	MapAsync(ctx context.Context, mode MapMode, offset, size uint64) error
	GetMappedRange(offset, size uint64) ([]byte, error)
	Unmap() error
	Destroy()
	Label() string
	SetLabel(label string)
}

// Texture 对应 GPUTexture。
type Texture interface {
	CreateView(desc *TextureViewDescriptor) (TextureView, error)
	Width() uint32
	Height() uint32
	DepthOrArrayLayers() uint32
	MipLevelCount() uint32
	SampleCount() uint32
	Dimension() TextureDimension
	Format() TextureFormat
	Usage() TextureUsage
	Destroy()
	Label() string
	SetLabel(label string)
}

// TextureView 对应 GPUTextureView。
type TextureView interface {
	Label() string
	SetLabel(label string)
}

// Sampler 对应 GPUSampler。
type Sampler interface {
	Label() string
	SetLabel(label string)
}

// BindGroupLayout 对应 GPUBindGroupLayout。
type BindGroupLayout interface {
	Label() string
	SetLabel(label string)
}

// BindGroup 对应 GPUBindGroup。
type BindGroup interface {
	Label() string
	SetLabel(label string)
}

// PipelineLayout 对应 GPUPipelineLayout。
type PipelineLayout interface {
	Label() string
	SetLabel(label string)
}

// ShaderModule 对应 GPUShaderModule。
type ShaderModule interface {
	GetCompilationInfo(ctx context.Context) (*CompilationInfo, error)
	Label() string
	SetLabel(label string)
}

// ComputePipeline 对应 GPUComputePipeline。
type ComputePipeline interface {
	GetBindGroupLayout(index uint32) BindGroupLayout
	Label() string
	SetLabel(label string)
}

// RenderPipeline 对应 GPURenderPipeline。
type RenderPipeline interface {
	GetBindGroupLayout(index uint32) BindGroupLayout
	Label() string
	SetLabel(label string)
}

// CommandEncoder 对应 GPUCommandEncoder。
type CommandEncoder interface {
	BeginRenderPass(desc *RenderPassDescriptor) RenderPassEncoder
	BeginComputePass(desc *ComputePassDescriptor) ComputePassEncoder
	CopyBufferToBuffer(src Buffer, srcOffset uint64, dst Buffer, dstOffset, size uint64)
	CopyBufferToTexture(src *ImageCopyBuffer, dst *ImageCopyTexture, copySize Extent3D)
	CopyTextureToBuffer(src *ImageCopyTexture, dst *ImageCopyBuffer, copySize Extent3D)
	CopyTextureToTexture(src, dst *ImageCopyTexture, copySize Extent3D)
	ClearBuffer(buffer Buffer, offset, size uint64)
	WriteTimestamp(querySet QuerySet, queryIndex uint32)
	ResolveQuerySet(querySet QuerySet, firstQuery, queryCount uint32, dest Buffer, destOffset uint64)
	Finish(desc *CommandBufferDescriptor) (CommandBuffer, error)
	PushDebugGroup(groupLabel string)
	PopDebugGroup()
	InsertDebugMarker(markerLabel string)
	Label() string
	SetLabel(label string)
}

// CommandBufferDescriptor 对应 GPUCommandBufferDescriptor。
type CommandBufferDescriptor struct {
	Label string
}

// CommandBuffer 对应 GPUCommandBuffer。
type CommandBuffer interface {
	Label() string
	SetLabel(label string)
}

// RenderPassEncoder 对应 GPURenderPassEncoder。
type RenderPassEncoder interface {
	SetPipeline(pipeline RenderPipeline)
	SetBindGroup(index uint32, bindGroup BindGroup, dynamicOffsets []uint32)
	SetVertexBuffer(slot uint32, buffer Buffer, offset, size uint64)
	SetIndexBuffer(buffer Buffer, format IndexFormat, offset, size uint64)
	Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32)
	DrawIndexed(indexCount, instanceCount, firstIndex uint32, baseVertex int32, firstInstance uint32)
	DrawIndirect(indirectBuffer Buffer, indirectOffset uint64)
	DrawIndexedIndirect(indirectBuffer Buffer, indirectOffset uint64)
	SetViewport(x, y, width, height, minDepth, maxDepth float32)
	SetScissorRect(x, y, width, height uint32)
	SetBlendConstant(color Color)
	SetStencilReference(ref uint32)
	BeginOcclusionQuery(queryIndex uint32)
	EndOcclusionQuery()
	ExecuteBundles(bundles ...RenderBundle)
	PushDebugGroup(groupLabel string)
	PopDebugGroup()
	InsertDebugMarker(markerLabel string)
	End()
}

// ComputePassEncoder 对应 GPUComputePassEncoder。
type ComputePassEncoder interface {
	SetPipeline(pipeline ComputePipeline)
	SetBindGroup(index uint32, bindGroup BindGroup, dynamicOffsets []uint32)
	DispatchWorkgroups(x, y, z uint32)
	DispatchWorkgroupsIndirect(indirectBuffer Buffer, indirectOffset uint64)
	PushDebugGroup(groupLabel string)
	PopDebugGroup()
	InsertDebugMarker(markerLabel string)
	End()
}

// RenderBundleEncoder 对应 GPURenderBundleEncoder。
type RenderBundleEncoder interface {
	SetPipeline(pipeline RenderPipeline)
	SetBindGroup(index uint32, bindGroup BindGroup, dynamicOffsets []uint32)
	SetVertexBuffer(slot uint32, buffer Buffer, offset, size uint64)
	SetIndexBuffer(buffer Buffer, format IndexFormat, offset, size uint64)
	Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32)
	DrawIndexed(indexCount, instanceCount, firstIndex uint32, baseVertex int32, firstInstance uint32)
	DrawIndirect(indirectBuffer Buffer, indirectOffset uint64)
	DrawIndexedIndirect(indirectBuffer Buffer, indirectOffset uint64)
	PushDebugGroup(groupLabel string)
	PopDebugGroup()
	InsertDebugMarker(markerLabel string)
	Finish(desc *RenderBundleDescriptor) (RenderBundle, error)
}

// RenderBundle 对应 GPURenderBundle。
type RenderBundle interface {
	Label() string
	SetLabel(label string)
}

// QuerySet 对应 GPUQuerySet。
type QuerySet interface {
	Type() QueryType
	Count() uint32
	Destroy()
	Label() string
	SetLabel(label string)
}

// Surface 对应画布/窗口表面。
type Surface interface {
	Configure(config *SurfaceConfiguration) error
	Unconfigure()
	GetCurrentTexture() (SurfaceTexture, error)
	GetCapabilities(adapter Adapter) SurfaceCapabilities
	Present() error
}

// SurfaceTexture 为当前可绘制纹理。
type SurfaceTexture struct {
	Texture    Texture
	Status     SurfaceGetCurrentTextureStatus
	Suboptimal bool
}

// SurfaceGetCurrentTextureStatus 对应 GPUCanvasTexture 状态。
type SurfaceGetCurrentTextureStatus string

const (
	SurfaceStatusSuccess           SurfaceGetCurrentTextureStatus = "success"
	SurfaceStatusSuccessOptimal    SurfaceGetCurrentTextureStatus = "success-optimal"
	SurfaceStatusSuccessSuboptimal SurfaceGetCurrentTextureStatus = "success-suboptimal"
	SurfaceStatusTimeout           SurfaceGetCurrentTextureStatus = "timeout"
	SurfaceStatusOutdated          SurfaceGetCurrentTextureStatus = "outdated"
	SurfaceStatusLost              SurfaceGetCurrentTextureStatus = "lost"
	SurfaceStatusError             SurfaceGetCurrentTextureStatus = "error"
)
