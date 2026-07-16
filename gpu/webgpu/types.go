package webgpu

// Color 为 float64 分量的 RGBA 颜色。
type Color struct {
	R, G, B, A float64
}

// Origin2D 为二维原点。
type Origin2D struct {
	X, Y uint32
}

// Origin3D 为三维原点。
type Origin3D struct {
	X, Y, Z uint32
}

// Extent3D 为三维尺寸。
type Extent3D struct {
	Width              uint32
	Height             uint32
	DepthOrArrayLayers uint32
}

// Limits 对应 GPUSupportedLimits。
type Limits struct {
	MaxTextureDimension1D                     uint32
	MaxTextureDimension2D                     uint32
	MaxTextureDimension3D                     uint32
	MaxTextureArrayLayers                     uint32
	MaxBindGroups                             uint32
	MaxBindGroupsPlusVertexBuffers            uint32
	MaxBindingsPerBindGroup                   uint32
	MaxDynamicUniformBuffersPerPipelineLayout uint32
	MaxDynamicStorageBuffersPerPipelineLayout uint32
	MaxSampledTexturesPerShaderStage          uint32
	MaxSamplersPerShaderStage                 uint32
	MaxStorageBuffersPerShaderStage           uint32
	MaxStorageTexturesPerShaderStage          uint32
	MaxUniformBuffersPerShaderStage           uint32
	MaxUniformBufferBindingSize               uint64
	MaxStorageBufferBindingSize               uint64
	MinUniformBufferOffsetAlignment           uint32
	MinStorageBufferOffsetAlignment           uint32
	MaxVertexBuffers                          uint32
	MaxBufferSize                             uint64
	MaxVertexAttributes                       uint32
	MaxVertexBufferArrayStride                uint32
	MaxInterStageShaderVariables              uint32
	MaxColorAttachments                       uint32
	MaxColorAttachmentBytesPerSample          uint32
	MaxComputeWorkgroupStorageSize            uint32
	MaxComputeInvocationsPerWorkgroup         uint32
	MaxComputeWorkgroupSizeX                  uint32
	MaxComputeWorkgroupSizeY                  uint32
	MaxComputeWorkgroupSizeZ                  uint32
	MaxComputeWorkgroupsPerDimension          uint32
}

// DefaultLimits 返回 WebGPU 核心基线限制。
func DefaultLimits() Limits {
	return Limits{
		MaxTextureDimension1D:                     8192,
		MaxTextureDimension2D:                     8192,
		MaxTextureDimension3D:                     2048,
		MaxTextureArrayLayers:                     256,
		MaxBindGroups:                             4,
		MaxBindGroupsPlusVertexBuffers:            24,
		MaxBindingsPerBindGroup:                   1000,
		MaxDynamicUniformBuffersPerPipelineLayout: 8,
		MaxDynamicStorageBuffersPerPipelineLayout: 4,
		MaxSampledTexturesPerShaderStage:          16,
		MaxSamplersPerShaderStage:                 16,
		MaxStorageBuffersPerShaderStage:           8,
		MaxStorageTexturesPerShaderStage:          4,
		MaxUniformBuffersPerShaderStage:           12,
		MaxUniformBufferBindingSize:               65536,
		MaxStorageBufferBindingSize:               1 << 27,
		MinUniformBufferOffsetAlignment:           256,
		MinStorageBufferOffsetAlignment:           256,
		MaxVertexBuffers:                          8,
		MaxBufferSize:                             1 << 28,
		MaxVertexAttributes:                       16,
		MaxVertexBufferArrayStride:                2048,
		MaxInterStageShaderVariables:              16,
		MaxColorAttachments:                       8,
		MaxColorAttachmentBytesPerSample:          32,
		MaxComputeWorkgroupStorageSize:            16384,
		MaxComputeInvocationsPerWorkgroup:         256,
		MaxComputeWorkgroupSizeX:                  256,
		MaxComputeWorkgroupSizeY:                  256,
		MaxComputeWorkgroupSizeZ:                  64,
		MaxComputeWorkgroupsPerDimension:          65535,
	}
}

// AdapterInfo 对应 GPUAdapterInfo。
type AdapterInfo struct {
	Vendor          string
	Architecture    string
	Device          string
	Description     string
	SubgroupMinSize uint32
	SubgroupMaxSize uint32
	BackendType     BackendType
}

// InstanceDescriptor 配置 Instance 创建。
type InstanceDescriptor struct {
	Backends []BackendType
}

// RequestAdapterOptions 对应 GPURequestAdapterOptions。
type RequestAdapterOptions struct {
	PowerPreference      PowerPreference
	ForceFallbackAdapter bool
	CompatibleSurface    Surface
	XRCompatible         bool
}

// DeviceDescriptor 对应 GPUDeviceDescriptor。
type DeviceDescriptor struct {
	Label            string
	RequiredFeatures []FeatureName
	RequiredLimits   *Limits
	DefaultQueue     QueueDescriptor
}

// QueueDescriptor 对应 GPUQueueDescriptor。
type QueueDescriptor struct {
	Label string
}

// BufferDescriptor 对应 GPUBufferDescriptor。
type BufferDescriptor struct {
	Label            string
	Size             uint64
	Usage            BufferUsage
	MappedAtCreation bool
}

// TextureDescriptor 对应 GPUTextureDescriptor。
type TextureDescriptor struct {
	Label         string
	Size          Extent3D
	MipLevelCount uint32
	SampleCount   uint32
	Dimension     TextureDimension
	Format        TextureFormat
	Usage         TextureUsage
	ViewFormats   []TextureFormat
}

// TextureViewDescriptor 对应 GPUTextureViewDescriptor。
type TextureViewDescriptor struct {
	Label           string
	Format          TextureFormat
	Dimension       TextureViewDimension
	BaseMipLevel    uint32
	MipLevelCount   uint32
	BaseArrayLayer  uint32
	ArrayLayerCount uint32
	Aspect          TextureAspect
	Usage           TextureUsage
}

// SamplerDescriptor 对应 GPUSamplerDescriptor。
type SamplerDescriptor struct {
	Label         string
	AddressModeU  AddressMode
	AddressModeV  AddressMode
	AddressModeW  AddressMode
	MagFilter     FilterMode
	MinFilter     FilterMode
	MipmapFilter  MipmapFilterMode
	LodMinClamp   float32
	LodMaxClamp   float32
	Compare       CompareFunction
	MaxAnisotropy uint16
}

// BindGroupLayoutEntry 对应 GPUBindGroupLayoutEntry。
type BindGroupLayoutEntry struct {
	Binding        uint32
	Visibility     ShaderStage
	Buffer         *BufferBindingLayout
	Sampler        *SamplerBindingLayout
	Texture        *TextureBindingLayout
	StorageTexture *StorageTextureBindingLayout
}

// BufferBindingLayout 对应 GPUBufferBindingLayout。
type BufferBindingLayout struct {
	Type             BufferBindingType
	HasDynamicOffset bool
	MinBindingSize   uint64
}

// SamplerBindingLayout 对应 GPUSamplerBindingLayout。
type SamplerBindingLayout struct {
	Type SamplerBindingType
}

// TextureBindingLayout 对应 GPUTextureBindingLayout。
type TextureBindingLayout struct {
	SampleType    TextureSampleType
	ViewDimension TextureViewDimension
	Multisampled  bool
}

// StorageTextureBindingLayout 对应 GPUStorageTextureBindingLayout。
type StorageTextureBindingLayout struct {
	Access        StorageTextureAccess
	Format        TextureFormat
	ViewDimension TextureViewDimension
}

// BindGroupLayoutDescriptor 对应 GPUBindGroupLayoutDescriptor。
type BindGroupLayoutDescriptor struct {
	Label   string
	Entries []BindGroupLayoutEntry
}

// BindGroupEntry 对应 GPUBindGroupEntry。
type BindGroupEntry struct {
	Binding     uint32
	Buffer      Buffer
	Offset      uint64
	Size        uint64
	Sampler     Sampler
	TextureView TextureView
}

// BindGroupDescriptor 对应 GPUBindGroupDescriptor。
type BindGroupDescriptor struct {
	Label   string
	Layout  BindGroupLayout
	Entries []BindGroupEntry
}

// PipelineLayoutDescriptor 对应 GPUPipelineLayoutDescriptor。
type PipelineLayoutDescriptor struct {
	Label            string
	BindGroupLayouts []BindGroupLayout
	ImmediateSize    uint32
}

// ShaderModuleDescriptor 对应 GPUShaderModuleDescriptor。
type ShaderModuleDescriptor struct {
	Label string
	Code  string
	Hints []ShaderModuleCompilationHint
}

// ShaderModuleCompilationHint 对应 GPUShaderModuleCompilationHint。
type ShaderModuleCompilationHint struct {
	EntryPoint string
	Layout     PipelineLayout
}

// ConstantEntry 为管线可覆盖常量。
type ConstantEntry struct {
	Key   string
	Value float64
}

// VertexState 对应 GPUVertexState。
type VertexState struct {
	Module     ShaderModule
	EntryPoint string
	Constants  []ConstantEntry
	Buffers    []VertexBufferLayout
}

// VertexBufferLayout 对应 GPUVertexBufferLayout。
type VertexBufferLayout struct {
	ArrayStride uint64
	StepMode    VertexStepMode
	Attributes  []VertexAttribute
}

// VertexAttribute 对应 GPUVertexAttribute。
type VertexAttribute struct {
	Format         VertexFormat
	Offset         uint64
	ShaderLocation uint32
}

// PrimitiveState 对应 GPUPrimitiveState。
type PrimitiveState struct {
	Topology         PrimitiveTopology
	StripIndexFormat IndexFormat
	FrontFace        FrontFace
	CullMode         CullMode
	UnclippedDepth   bool
}

// StencilFaceState 对应 GPUStencilFaceState。
type StencilFaceState struct {
	Compare     CompareFunction
	FailOp      StencilOperation
	DepthFailOp StencilOperation
	PassOp      StencilOperation
}

// DepthStencilState 对应 GPUDepthStencilState。
type DepthStencilState struct {
	Format              TextureFormat
	DepthWriteEnabled   bool
	DepthCompare        CompareFunction
	StencilFront        StencilFaceState
	StencilBack         StencilFaceState
	StencilReadMask     uint32
	StencilWriteMask    uint32
	DepthBias           int32
	DepthBiasSlopeScale float32
	DepthBiasClamp      float32
}

// MultisampleState 对应 GPUMultisampleState。
type MultisampleState struct {
	Count                  uint32
	Mask                   uint32
	AlphaToCoverageEnabled bool
}

// FragmentState 对应 GPUFragmentState。
type FragmentState struct {
	Module     ShaderModule
	EntryPoint string
	Constants  []ConstantEntry
	Targets    []ColorTargetState
}

// ColorTargetState 对应 GPUColorTargetState。
type ColorTargetState struct {
	Format    TextureFormat
	Blend     *BlendState
	WriteMask ColorWriteFlags
}

// BlendState 对应 GPUBlendState。
type BlendState struct {
	Color BlendComponent
	Alpha BlendComponent
}

// BlendComponent 对应 GPUBlendComponent。
type BlendComponent struct {
	Operation BlendOperation
	SrcFactor BlendFactor
	DstFactor BlendFactor
}

// RenderPipelineDescriptor 对应 GPURenderPipelineDescriptor。
type RenderPipelineDescriptor struct {
	Label        string
	Layout       PipelineLayout // nil 表示 auto
	Vertex       VertexState
	Primitive    PrimitiveState
	DepthStencil *DepthStencilState
	Multisample  MultisampleState
	Fragment     *FragmentState
}

// ComputePipelineDescriptor 对应 GPUComputePipelineDescriptor。
type ComputePipelineDescriptor struct {
	Label   string
	Layout  PipelineLayout
	Compute ProgrammableStage
}

// ProgrammableStage 对应 GPUProgrammableStage。
type ProgrammableStage struct {
	Module     ShaderModule
	EntryPoint string
	Constants  []ConstantEntry
}

// CommandEncoderDescriptor 对应 GPUCommandEncoderDescriptor。
type CommandEncoderDescriptor struct {
	Label string
}

// RenderPassColorAttachment 对应 GPURenderPassColorAttachment。
type RenderPassColorAttachment struct {
	View          TextureView
	DepthSlice    uint32
	ResolveTarget TextureView
	LoadOp        LoadOp
	StoreOp       StoreOp
	ClearValue    Color
}

// RenderPassDepthStencilAttachment 对应 GPURenderPassDepthStencilAttachment。
type RenderPassDepthStencilAttachment struct {
	View              TextureView
	DepthLoadOp       LoadOp
	DepthStoreOp      StoreOp
	DepthClearValue   float32
	DepthReadOnly     bool
	StencilLoadOp     LoadOp
	StencilStoreOp    StoreOp
	StencilClearValue uint32
	StencilReadOnly   bool
}

// RenderPassTimestampWrites 对应 GPURenderPassTimestampWrites。
type RenderPassTimestampWrites struct {
	QuerySet                  QuerySet
	BeginningOfPassWriteIndex uint32
	EndOfPassWriteIndex       uint32
}

// RenderPassDescriptor 对应 GPURenderPassDescriptor。
type RenderPassDescriptor struct {
	Label                  string
	ColorAttachments       []RenderPassColorAttachment
	DepthStencilAttachment *RenderPassDepthStencilAttachment
	OcclusionQuerySet      QuerySet
	TimestampWrites        *RenderPassTimestampWrites
	MaxDrawCount           uint64
}

// ComputePassTimestampWrites 对应 GPUComputePassTimestampWrites。
type ComputePassTimestampWrites struct {
	QuerySet                  QuerySet
	BeginningOfPassWriteIndex uint32
	EndOfPassWriteIndex       uint32
}

// ComputePassDescriptor 对应 GPUComputePassDescriptor。
type ComputePassDescriptor struct {
	Label           string
	TimestampWrites *ComputePassTimestampWrites
}

// RenderBundleEncoderDescriptor 对应 GPURenderBundleEncoderDescriptor。
type RenderBundleEncoderDescriptor struct {
	Label              string
	ColorFormats       []TextureFormat
	DepthStencilFormat TextureFormat
	SampleCount        uint32
	DepthReadOnly      bool
	StencilReadOnly    bool
}

// RenderBundleDescriptor 对应 GPURenderBundleDescriptor。
type RenderBundleDescriptor struct {
	Label string
}

// QuerySetDescriptor 对应 GPUQuerySetDescriptor。
type QuerySetDescriptor struct {
	Label string
	Type  QueryType
	Count uint32
}

// ImageCopyBuffer 对应 GPUImageCopyBuffer / TexelCopyBufferInfo。
type ImageCopyBuffer struct {
	Offset       uint64
	BytesPerRow  uint32
	RowsPerImage uint32
	Buffer       Buffer
}

// ImageCopyTexture 对应 GPUImageCopyTexture / TexelCopyTextureInfo。
type ImageCopyTexture struct {
	Texture  Texture
	MipLevel uint32
	Origin   Origin3D
	Aspect   TextureAspect
}

// SurfaceConfiguration 对应 GPUCanvasConfiguration。
type SurfaceConfiguration struct {
	Device      Device
	Format      TextureFormat
	Usage       TextureUsage
	ViewFormats []TextureFormat
	AlphaMode   SurfaceAlphaMode
	Width       uint32
	Height      uint32
	PresentMode PresentMode
}

// SurfaceCapabilities 描述 Surface 所支持的能力。
type SurfaceCapabilities struct {
	Formats      []TextureFormat
	PresentModes []PresentMode
	AlphaModes   []CompositeAlphaMode
	Usages       TextureUsage
}

// CompilationMessage 对应 GPUCompilationMessage。
type CompilationMessage struct {
	Message string
	Type    CompilationMessageType
	LineNum uint64
	LinePos uint64
	Offset  uint64
	Length  uint64
}

// CompilationInfo 对应 GPUCompilationInfo。
type CompilationInfo struct {
	Messages []CompilationMessage
}

// SurfaceDescriptor 描述原生 Surface 来源。
type SurfaceDescriptor struct {
	Label  string
	Handle SurfaceHandle
}

// SurfaceHandle 持有平台原生窗口/画布引用。
type SurfaceHandle struct {
	// Windows 平台：HWND
	HWND uintptr
	// Linux 平台：X11
	Display uintptr
	Window  uintptr
	// macOS 平台：NSWindow / CAMetalLayer
	NSWindow   uintptr
	MetalLayer uintptr
	// WASM：js 后端按 id 保存的 canvas 元素
	CanvasID string
}
