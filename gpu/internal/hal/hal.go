// Package hal 定义 GPU 后端的硬件抽象层。
// 各平台后端实现这些接口；不得导入 gpu/internal/backend。
package hal

import "context"

// InstanceConfig 配置后端实例的创建。
type InstanceConfig struct {
	Backends []string
}

// RequestAdapterOptions 为后端适配器请求选项。
type RequestAdapterOptions struct {
	PowerPreference      string
	ForceFallbackAdapter bool
	CompatibleSurface    Surface
}

// SurfaceDescriptor 描述原生 surface。
type SurfaceDescriptor struct {
	Label  string
	Handle SurfaceHandle
}

// SurfaceHandle 保存平台相关句柄。
type SurfaceHandle struct {
	HWND       uintptr
	Display    uintptr
	Window     uintptr
	NSWindow   uintptr
	MetalLayer uintptr
	CanvasID   string
}

// Instance 是后端入口。
type Instance interface {
	RequestAdapter(ctx context.Context, opts *RequestAdapterOptions) (Adapter, error)
	CreateSurface(desc *SurfaceDescriptor) (Surface, error)
	HasWGSLLanguageFeature(feature string) bool
	WGSLLanguageFeatures() []string
}

// Adapter 为后端适配器。
type Adapter interface {
	RequestDevice(ctx context.Context, desc *DeviceDescriptor) (Device, error)
	Features() []string
	Limits() Limits
	Info() AdapterInfo
	IsFallbackAdapter() bool
}

// DeviceDescriptor 配置设备创建。
type DeviceDescriptor struct {
	Label            string
	RequiredFeatures []string
}

// Limits 镜像所支持的限制项。
type Limits struct {
	MaxTextureDimension2D uint32
	MaxBufferSize         uint64
	MaxBindGroups         uint32
	MaxColorAttachments   uint32
}

// AdapterInfo 描述适配器信息。
type AdapterInfo struct {
	Vendor       string
	Architecture string
	Device       string
	Description  string
	BackendType  string
}

// Queue 提交 GPU 工作。
type Queue interface {
	Submit(bufs ...CommandBuffer)
	WriteBuffer(buffer Buffer, offset uint64, data []byte) error
	// WriteTexture 将 CPU 数据写入纹理（对应 GPUQueue.writeTexture）。
	WriteTexture(tex Texture, mipLevel, originX, originY, originZ uint32, data []byte, offset uint64, bytesPerRow, rowsPerImage, width, height, depth uint32) error
	// GetTimestampPeriod 返回每个时间戳 tick 对应的纳秒数（WebGPU GPUQueue.getTimestampPeriod）。
	// 不支持时间戳查询时返回 0。
	GetTimestampPeriod() float64
}

// Buffer 为 GPU 缓冲区。
type Buffer interface {
	Size() uint64
	Destroy()
	Map(offset, size uint64) ([]byte, error)
	Unmap()
}

// Texture 为 GPU 纹理。
type Texture interface {
	CreateView() (TextureView, error)
	Width() uint32
	Height() uint32
	Format() string
	SampleCount() uint32
	Destroy()
}

// TextureView 为纹理视图。
type TextureView interface{}

// Sampler 为采样器。
type Sampler interface{}

// SamplerDescriptor 描述采样器状态。
type SamplerDescriptor struct {
	AddressModeU string
	AddressModeV string
	AddressModeW string
	MagFilter    string
	MinFilter    string
	MipmapFilter string
}

// ShaderModule 为已编译的着色器模块。
type ShaderModule interface{}

// RenderPipeline 为图形管线。
type RenderPipeline interface{}

// ComputePipeline 为计算管线。
type ComputePipeline interface{}

// QuerySet 为 GPU 查询堆（遮挡 / 时间戳）。
type QuerySet interface {
	Destroy()
	Type() string
	Count() uint32
}

// CommandEncoder 记录命令。
type CommandEncoder interface {
	BeginRenderPass(colorViews []TextureView, clearR, clearG, clearB, clearA float64, loadClear bool, depthView TextureView, depthClear float64, depthLoadClear bool, stencilClear uint32, stencilLoadClear bool, resolveView TextureView) RenderPassEncoder
	BeginComputePass() ComputePassEncoder
	CopyBufferToBuffer(src Buffer, srcOffset uint64, dst Buffer, dstOffset, size uint64) error
	WriteTimestamp(qs QuerySet, queryIndex uint32) error
	ResolveQuerySet(qs QuerySet, firstQuery, queryCount uint32, dest Buffer, destOffset uint64) error
	Finish() (CommandBuffer, error)
}

// RenderPassEncoder 记录渲染通道。
type RenderPassEncoder interface {
	SetPipeline(p RenderPipeline)
	SetBindGroup(index uint32, group BindGroup, dynamicOffsets []uint32)
	SetVertexBuffer(slot uint32, buffer Buffer, offset, size uint64)
	SetIndexBuffer(buffer Buffer, format string, offset, size uint64)
	SetStencilReference(ref uint32)
	SetOcclusionQuerySet(qs QuerySet)
	BeginOcclusionQuery(queryIndex uint32)
	EndOcclusionQuery()
	Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32)
	DrawIndexed(indexCount, instanceCount, firstIndex uint32, baseVertex int32, firstInstance uint32)
	End()
}

// ComputePassEncoder 记录计算通道。
type ComputePassEncoder interface {
	SetPipeline(p ComputePipeline)
	SetBindGroup(index uint32, group BindGroup, dynamicOffsets []uint32)
	Dispatch(x, y, z uint32)
	End()
}

// CommandBuffer 为已记录的 GPU 工作。
type CommandBuffer interface{}

// BindGroupLayout 描述单个绑定组的资源绑定。
type BindGroupLayout interface{}

// PipelineLayout 将多个绑定组布局组合在一起。
type PipelineLayout interface{}

// BindGroup 为一组资源绑定。
type BindGroup interface{}

// BindGroupLayoutEntry 描述布局中的一个绑定项。
type BindGroupLayoutEntry struct {
	Binding    uint32
	Visibility uint32 // 位标志：vertex=1 fragment=2 compute=4
	BufferType string // "uniform"、"storage" 等；空表示非 buffer
	Texture    bool   // 采样纹理（SRV）
	Sampler    bool
}

// BindGroupEntry 为单个资源绑定。
type BindGroupEntry struct {
	Binding     uint32
	Buffer      Buffer
	Offset      uint64
	Size        uint64
	TextureView TextureView
	Sampler     Sampler
}

// VertexAttribute 描述着色器的一个顶点输入。
type VertexAttribute struct {
	Format         string
	Offset         uint64
	ShaderLocation uint32
}

// VertexBufferLayout 描述一个顶点缓冲区绑定。
type VertexBufferLayout struct {
	ArrayStride uint64
	StepMode    string
	Attributes  []VertexAttribute
}

// StencilFaceState 为模板测试/操作的单面状态。
type StencilFaceState struct {
	Compare     string // CompareFunction 名称
	FailOp      string
	DepthFailOp string
	PassOp      string
}

// BlendComponent 为单个颜色/alpha 混合分量。
type BlendComponent struct {
	Operation string
	SrcFactor string
	DstFactor string
}

// BlendState 为颜色目标混合状态。
type BlendState struct {
	Color BlendComponent
	Alpha BlendComponent
}

// RenderPipelineDescriptor 为供后端使用的简化管线描述。
type RenderPipelineDescriptor struct {
	VertexModule      ShaderModule
	VertexEntry       string
	FragmentModule    ShaderModule
	FragmentEntry     string
	Topology          string
	TargetFormat      string
	VertexBuffers     []VertexBufferLayout
	Layout            PipelineLayout
	DepthFormat       string // 例如 "depth32float"、"depth24plus-stencil8"
	DepthWriteEnabled bool
	DepthCompare      string // "less"、"always" 等
	StencilEnabled    bool
	StencilFront      StencilFaceState
	StencilBack       StencilFaceState
	StencilReadMask   uint32
	StencilWriteMask  uint32
	SampleCount       uint32 // 1 或 4；0 表示 1
	SampleMask        uint32 // 0 表示 0xffffffff
	CullMode          string // "none"、"front"、"back"
	Blend             *BlendState
}

// Device 为后端设备。
type Device interface {
	Queue() Queue
	CreateBuffer(size uint64, usage uint32, mapped bool) (Buffer, error)
	CreateTexture(w, h, depth, mips, samples uint32, dimension, format string, usage uint32) (Texture, error)
	CreateShaderModule(code string) (ShaderModule, error)
	CreateCommandEncoder() (CommandEncoder, error)
	CreateRenderPipeline(desc *RenderPipelineDescriptor) (RenderPipeline, error)
	CreateComputePipeline(code, entry string, layout PipelineLayout) (ComputePipeline, error)
	CreateBindGroupLayout(entries []BindGroupLayoutEntry) (BindGroupLayout, error)
	CreatePipelineLayout(layouts []BindGroupLayout) (PipelineLayout, error)
	CreateBindGroup(layout BindGroupLayout, entries []BindGroupEntry) (BindGroup, error)
	CreateSampler(desc *SamplerDescriptor) (Sampler, error)
	CreateQuerySet(typ string, count uint32) (QuerySet, error)
	Destroy()
	Label() string
}

// Surface 呈现帧。
type Surface interface {
	Configure(device Device, format string, width, height, usage uint32) error
	Unconfigure()
	GetCurrentTexture() (Texture, string, error)
	Present() error
	Capabilities() SurfaceCapabilities
}

// SurfaceCapabilities 描述 surface 能力。
type SurfaceCapabilities struct {
	Formats      []string
	PresentModes []string
	AlphaModes   []string
}
