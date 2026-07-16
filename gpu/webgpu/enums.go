package webgpu

// FeatureName 对应 GPUFeatureName。
type FeatureName string

const (
	FeatureDepthClipControl               FeatureName = "depth-clip-control"
	FeatureDepth32FloatStencil8           FeatureName = "depth32float-stencil8"
	FeatureTimestampQuery                 FeatureName = "timestamp-query"
	FeatureTextureCompressionBC           FeatureName = "texture-compression-bc"
	FeatureTextureCompressionBCSliced3D   FeatureName = "texture-compression-bc-sliced-3d"
	FeatureTextureCompressionETC2         FeatureName = "texture-compression-etc2"
	FeatureTextureCompressionASTC         FeatureName = "texture-compression-astc"
	FeatureTextureCompressionASTCSliced3D FeatureName = "texture-compression-astc-sliced-3d"
	FeatureIndirectFirstInstance          FeatureName = "indirect-first-instance"
	FeatureShaderF16                      FeatureName = "shader-f16"
	FeatureRG11B10UfloatRenderable        FeatureName = "rg11b10ufloat-renderable"
	FeatureBGRA8UnormStorage              FeatureName = "bgra8unorm-storage"
	FeatureFloat32Filterable              FeatureName = "float32-filterable"
	FeatureFloat32Blendable               FeatureName = "float32-blendable"
	FeatureClipDistances                  FeatureName = "clip-distances"
	FeatureDualSourceBlending             FeatureName = "dual-source-blending"
	FeatureSubgroups                      FeatureName = "subgroups"
	FeatureTextureFormatsTier1            FeatureName = "texture-formats-tier1"
	FeatureCoreFeaturesAndLimits          FeatureName = "core-features-and-limits"
)

// PowerPreference 对应 GPUPowerPreference。
type PowerPreference string

const (
	PowerPreferenceUndefined       PowerPreference = ""
	PowerPreferenceLowPower        PowerPreference = "low-power"
	PowerPreferenceHighPerformance PowerPreference = "high-performance"
)

// BackendType 标识原生后端。
type BackendType string

const (
	BackendUndefined BackendType = ""
	BackendD3D12     BackendType = "d3d12"
	BackendMetal     BackendType = "metal"
	BackendVulkan    BackendType = "vulkan"
	BackendWebGPU    BackendType = "webgpu"
	BackendNull      BackendType = "null"
)

// DeviceLostReason 对应 GPUDeviceLostReason。
type DeviceLostReason string

const (
	DeviceLostReasonUnknown     DeviceLostReason = "unknown"
	DeviceLostReasonDestroyed   DeviceLostReason = "destroyed"
	DeviceLostReasonForcedReset DeviceLostReason = "forced-reset"
)

// BufferMapState 对应 GPUBufferMapState。
type BufferMapState string

const (
	BufferMapStateUnmapped BufferMapState = "unmapped"
	BufferMapStatePending  BufferMapState = "pending"
	BufferMapStateMapped   BufferMapState = "mapped"
)

// TextureDimension 对应 GPUTextureDimension。
type TextureDimension string

const (
	TextureDimension1D TextureDimension = "1d"
	TextureDimension2D TextureDimension = "2d"
	TextureDimension3D TextureDimension = "3d"
)

// TextureViewDimension 对应 GPUTextureViewDimension。
type TextureViewDimension string

const (
	TextureViewDimensionUndefined TextureViewDimension = ""
	TextureViewDimension1D        TextureViewDimension = "1d"
	TextureViewDimension2D        TextureViewDimension = "2d"
	TextureViewDimension2DArray   TextureViewDimension = "2d-array"
	TextureViewDimensionCube      TextureViewDimension = "cube"
	TextureViewDimensionCubeArray TextureViewDimension = "cube-array"
	TextureViewDimension3D        TextureViewDimension = "3d"
)

// TextureAspect 对应 GPUTextureAspect。
type TextureAspect string

const (
	TextureAspectAll         TextureAspect = "all"
	TextureAspectStencilOnly TextureAspect = "stencil-only"
	TextureAspectDepthOnly   TextureAspect = "depth-only"
)

// AddressMode 对应 GPUAddressMode。
type AddressMode string

const (
	AddressModeClampToEdge  AddressMode = "clamp-to-edge"
	AddressModeRepeat       AddressMode = "repeat"
	AddressModeMirrorRepeat AddressMode = "mirror-repeat"
)

// FilterMode 对应 GPUFilterMode。
type FilterMode string

const (
	FilterModeNearest FilterMode = "nearest"
	FilterModeLinear  FilterMode = "linear"
)

// MipmapFilterMode 对应 GPUMipmapFilterMode。
type MipmapFilterMode string

const (
	MipmapFilterModeNearest MipmapFilterMode = "nearest"
	MipmapFilterModeLinear  MipmapFilterMode = "linear"
)

// CompareFunction 对应 GPUCompareFunction。
type CompareFunction string

const (
	CompareFunctionUndefined    CompareFunction = ""
	CompareFunctionNever        CompareFunction = "never"
	CompareFunctionLess         CompareFunction = "less"
	CompareFunctionEqual        CompareFunction = "equal"
	CompareFunctionLessEqual    CompareFunction = "less-equal"
	CompareFunctionGreater      CompareFunction = "greater"
	CompareFunctionNotEqual     CompareFunction = "not-equal"
	CompareFunctionGreaterEqual CompareFunction = "greater-equal"
	CompareFunctionAlways       CompareFunction = "always"
)

// PrimitiveTopology 对应 GPUPrimitiveTopology。
type PrimitiveTopology string

const (
	PrimitiveTopologyPointList     PrimitiveTopology = "point-list"
	PrimitiveTopologyLineList      PrimitiveTopology = "line-list"
	PrimitiveTopologyLineStrip     PrimitiveTopology = "line-strip"
	PrimitiveTopologyTriangleList  PrimitiveTopology = "triangle-list"
	PrimitiveTopologyTriangleStrip PrimitiveTopology = "triangle-strip"
)

// FrontFace 对应 GPUFrontFace。
type FrontFace string

const (
	FrontFaceCCW FrontFace = "ccw"
	FrontFaceCW  FrontFace = "cw"
)

// CullMode 对应 GPUCullMode。
type CullMode string

const (
	CullModeNone  CullMode = "none"
	CullModeFront CullMode = "front"
	CullModeBack  CullMode = "back"
)

// IndexFormat 对应 GPUIndexFormat。
type IndexFormat string

const (
	IndexFormatUndefined IndexFormat = ""
	IndexFormatUint16    IndexFormat = "uint16"
	IndexFormatUint32    IndexFormat = "uint32"
)

// VertexFormat 对应 GPUVertexFormat。
type VertexFormat string

const (
	VertexFormatUint8           VertexFormat = "uint8"
	VertexFormatUint8x2         VertexFormat = "uint8x2"
	VertexFormatUint8x4         VertexFormat = "uint8x4"
	VertexFormatSint8           VertexFormat = "sint8"
	VertexFormatSint8x2         VertexFormat = "sint8x2"
	VertexFormatSint8x4         VertexFormat = "sint8x4"
	VertexFormatUnorm8          VertexFormat = "unorm8"
	VertexFormatUnorm8x2        VertexFormat = "unorm8x2"
	VertexFormatUnorm8x4        VertexFormat = "unorm8x4"
	VertexFormatSnorm8          VertexFormat = "snorm8"
	VertexFormatSnorm8x2        VertexFormat = "snorm8x2"
	VertexFormatSnorm8x4        VertexFormat = "snorm8x4"
	VertexFormatUint16          VertexFormat = "uint16"
	VertexFormatUint16x2        VertexFormat = "uint16x2"
	VertexFormatUint16x4        VertexFormat = "uint16x4"
	VertexFormatSint16          VertexFormat = "sint16"
	VertexFormatSint16x2        VertexFormat = "sint16x2"
	VertexFormatSint16x4        VertexFormat = "sint16x4"
	VertexFormatUnorm16         VertexFormat = "unorm16"
	VertexFormatUnorm16x2       VertexFormat = "unorm16x2"
	VertexFormatUnorm16x4       VertexFormat = "unorm16x4"
	VertexFormatSnorm16         VertexFormat = "snorm16"
	VertexFormatSnorm16x2       VertexFormat = "snorm16x2"
	VertexFormatSnorm16x4       VertexFormat = "snorm16x4"
	VertexFormatFloat16         VertexFormat = "float16"
	VertexFormatFloat16x2       VertexFormat = "float16x2"
	VertexFormatFloat16x4       VertexFormat = "float16x4"
	VertexFormatFloat32         VertexFormat = "float32"
	VertexFormatFloat32x2       VertexFormat = "float32x2"
	VertexFormatFloat32x3       VertexFormat = "float32x3"
	VertexFormatFloat32x4       VertexFormat = "float32x4"
	VertexFormatUint32          VertexFormat = "uint32"
	VertexFormatUint32x2        VertexFormat = "uint32x2"
	VertexFormatUint32x3        VertexFormat = "uint32x3"
	VertexFormatUint32x4        VertexFormat = "uint32x4"
	VertexFormatSint32          VertexFormat = "sint32"
	VertexFormatSint32x2        VertexFormat = "sint32x2"
	VertexFormatSint32x3        VertexFormat = "sint32x3"
	VertexFormatSint32x4        VertexFormat = "sint32x4"
	VertexFormatUnorm10_10_10_2 VertexFormat = "unorm10-10-10-2"
)

// VertexStepMode 对应 GPUVertexStepMode。
type VertexStepMode string

const (
	VertexStepModeVertex   VertexStepMode = "vertex"
	VertexStepModeInstance VertexStepMode = "instance"
)

// LoadOp 对应 GPULoadOp。
type LoadOp string

const (
	LoadOpLoad  LoadOp = "load"
	LoadOpClear LoadOp = "clear"
)

// StoreOp 对应 GPUStoreOp。
type StoreOp string

const (
	StoreOpStore   StoreOp = "store"
	StoreOpDiscard StoreOp = "discard"
)

// BlendFactor 对应 GPUBlendFactor。
type BlendFactor string

const (
	BlendFactorZero              BlendFactor = "zero"
	BlendFactorOne               BlendFactor = "one"
	BlendFactorSrc               BlendFactor = "src"
	BlendFactorOneMinusSrc       BlendFactor = "one-minus-src"
	BlendFactorSrcAlpha          BlendFactor = "src-alpha"
	BlendFactorOneMinusSrcAlpha  BlendFactor = "one-minus-src-alpha"
	BlendFactorDst               BlendFactor = "dst"
	BlendFactorOneMinusDst       BlendFactor = "one-minus-dst"
	BlendFactorDstAlpha          BlendFactor = "dst-alpha"
	BlendFactorOneMinusDstAlpha  BlendFactor = "one-minus-dst-alpha"
	BlendFactorSrcAlphaSaturated BlendFactor = "src-alpha-saturated"
	BlendFactorConstant          BlendFactor = "constant"
	BlendFactorOneMinusConstant  BlendFactor = "one-minus-constant"
	BlendFactorSrc1              BlendFactor = "src1"
	BlendFactorOneMinusSrc1      BlendFactor = "one-minus-src1"
	BlendFactorSrc1Alpha         BlendFactor = "src1-alpha"
	BlendFactorOneMinusSrc1Alpha BlendFactor = "one-minus-src1-alpha"
)

// BlendOperation 对应 GPUBlendOperation。
type BlendOperation string

const (
	BlendOperationAdd             BlendOperation = "add"
	BlendOperationSubtract        BlendOperation = "subtract"
	BlendOperationReverseSubtract BlendOperation = "reverse-subtract"
	BlendOperationMin             BlendOperation = "min"
	BlendOperationMax             BlendOperation = "max"
)

// StencilOperation 对应 GPUStencilOperation。
type StencilOperation string

const (
	StencilOperationKeep           StencilOperation = "keep"
	StencilOperationZero           StencilOperation = "zero"
	StencilOperationReplace        StencilOperation = "replace"
	StencilOperationInvert         StencilOperation = "invert"
	StencilOperationIncrementClamp StencilOperation = "increment-clamp"
	StencilOperationDecrementClamp StencilOperation = "decrement-clamp"
	StencilOperationIncrementWrap  StencilOperation = "increment-wrap"
	StencilOperationDecrementWrap  StencilOperation = "decrement-wrap"
)

// TextureFormat 对应 GPUTextureFormat（含核心与扩展格式）。
type TextureFormat string

const (
	TextureFormatUndefined            TextureFormat = ""
	TextureFormatR8Unorm              TextureFormat = "r8unorm"
	TextureFormatR8Snorm              TextureFormat = "r8snorm"
	TextureFormatR8Uint               TextureFormat = "r8uint"
	TextureFormatR8Sint               TextureFormat = "r8sint"
	TextureFormatR16Uint              TextureFormat = "r16uint"
	TextureFormatR16Sint              TextureFormat = "r16sint"
	TextureFormatR16Float             TextureFormat = "r16float"
	TextureFormatRG8Unorm             TextureFormat = "rg8unorm"
	TextureFormatRG8Snorm             TextureFormat = "rg8snorm"
	TextureFormatRG8Uint              TextureFormat = "rg8uint"
	TextureFormatRG8Sint              TextureFormat = "rg8sint"
	TextureFormatR32Uint              TextureFormat = "r32uint"
	TextureFormatR32Sint              TextureFormat = "r32sint"
	TextureFormatR32Float             TextureFormat = "r32float"
	TextureFormatRG16Uint             TextureFormat = "rg16uint"
	TextureFormatRG16Sint             TextureFormat = "rg16sint"
	TextureFormatRG16Float            TextureFormat = "rg16float"
	TextureFormatRGBA8Unorm           TextureFormat = "rgba8unorm"
	TextureFormatRGBA8UnormSRGB       TextureFormat = "rgba8unorm-srgb"
	TextureFormatRGBA8Snorm           TextureFormat = "rgba8snorm"
	TextureFormatRGBA8Uint            TextureFormat = "rgba8uint"
	TextureFormatRGBA8Sint            TextureFormat = "rgba8sint"
	TextureFormatBGRA8Unorm           TextureFormat = "bgra8unorm"
	TextureFormatBGRA8UnormSRGB       TextureFormat = "bgra8unorm-srgb"
	TextureFormatRGB9E5Ufloat         TextureFormat = "rgb9e5ufloat"
	TextureFormatRGB10A2Uint          TextureFormat = "rgb10a2uint"
	TextureFormatRGB10A2Unorm         TextureFormat = "rgb10a2unorm"
	TextureFormatRG11B10Ufloat        TextureFormat = "rg11b10ufloat"
	TextureFormatRG32Uint             TextureFormat = "rg32uint"
	TextureFormatRG32Sint             TextureFormat = "rg32sint"
	TextureFormatRG32Float            TextureFormat = "rg32float"
	TextureFormatRGBA16Uint           TextureFormat = "rgba16uint"
	TextureFormatRGBA16Sint           TextureFormat = "rgba16sint"
	TextureFormatRGBA16Float          TextureFormat = "rgba16float"
	TextureFormatRGBA32Uint           TextureFormat = "rgba32uint"
	TextureFormatRGBA32Sint           TextureFormat = "rgba32sint"
	TextureFormatRGBA32Float          TextureFormat = "rgba32float"
	TextureFormatStencil8             TextureFormat = "stencil8"
	TextureFormatDepth16Unorm         TextureFormat = "depth16unorm"
	TextureFormatDepth24Plus          TextureFormat = "depth24plus"
	TextureFormatDepth24PlusStencil8  TextureFormat = "depth24plus-stencil8"
	TextureFormatDepth32Float         TextureFormat = "depth32float"
	TextureFormatDepth32FloatStencil8 TextureFormat = "depth32float-stencil8"
)

// BufferUsage 标志位。
type BufferUsage uint32

const (
	BufferUsageMapRead      BufferUsage = 0x0001
	BufferUsageMapWrite     BufferUsage = 0x0002
	BufferUsageCopySrc      BufferUsage = 0x0004
	BufferUsageCopyDst      BufferUsage = 0x0008
	BufferUsageIndex        BufferUsage = 0x0010
	BufferUsageVertex       BufferUsage = 0x0020
	BufferUsageUniform      BufferUsage = 0x0040
	BufferUsageStorage      BufferUsage = 0x0080
	BufferUsageIndirect     BufferUsage = 0x0100
	BufferUsageQueryResolve BufferUsage = 0x0200
)

// TextureUsage 标志位。
type TextureUsage uint32

const (
	TextureUsageCopySrc          TextureUsage = 0x01
	TextureUsageCopyDst          TextureUsage = 0x02
	TextureUsageTextureBinding   TextureUsage = 0x04
	TextureUsageStorageBinding   TextureUsage = 0x08
	TextureUsageRenderAttachment TextureUsage = 0x10
)

// MapMode 标志位。
type MapMode uint32

const (
	MapModeRead  MapMode = 0x0001
	MapModeWrite MapMode = 0x0002
)

// ShaderStage 标志位。
type ShaderStage uint32

const (
	ShaderStageVertex   ShaderStage = 0x1
	ShaderStageFragment ShaderStage = 0x2
	ShaderStageCompute  ShaderStage = 0x4
)

// ColorWriteFlags 颜色写入掩码。
type ColorWriteFlags uint32

const (
	ColorWriteRed   ColorWriteFlags = 0x1
	ColorWriteGreen ColorWriteFlags = 0x2
	ColorWriteBlue  ColorWriteFlags = 0x4
	ColorWriteAlpha ColorWriteFlags = 0x8
	ColorWriteAll   ColorWriteFlags = 0xF
)

// BufferBindingType 对应 GPUBufferBindingType。
type BufferBindingType string

const (
	BufferBindingTypeUniform         BufferBindingType = "uniform"
	BufferBindingTypeStorage         BufferBindingType = "storage"
	BufferBindingTypeReadOnlyStorage BufferBindingType = "read-only-storage"
)

// SamplerBindingType 对应 GPUSamplerBindingType。
type SamplerBindingType string

const (
	SamplerBindingTypeFiltering    SamplerBindingType = "filtering"
	SamplerBindingTypeNonFiltering SamplerBindingType = "non-filtering"
	SamplerBindingTypeComparison   SamplerBindingType = "comparison"
)

// TextureSampleType 对应 GPUTextureSampleType。
type TextureSampleType string

const (
	TextureSampleTypeFloat             TextureSampleType = "float"
	TextureSampleTypeUnfilterableFloat TextureSampleType = "unfilterable-float"
	TextureSampleTypeDepth             TextureSampleType = "depth"
	TextureSampleTypeSint              TextureSampleType = "sint"
	TextureSampleTypeUint              TextureSampleType = "uint"
)

// StorageTextureAccess 对应 GPUStorageTextureAccess。
type StorageTextureAccess string

const (
	StorageTextureAccessWriteOnly StorageTextureAccess = "write-only"
	StorageTextureAccessReadOnly  StorageTextureAccess = "read-only"
	StorageTextureAccessReadWrite StorageTextureAccess = "read-write"
)

// CompilationMessageType 对应 GPUCompilationMessageType。
type CompilationMessageType string

const (
	CompilationMessageTypeError   CompilationMessageType = "error"
	CompilationMessageTypeWarning CompilationMessageType = "warning"
	CompilationMessageTypeInfo    CompilationMessageType = "info"
)

// QueryType 对应 GPUQueryType。
type QueryType string

const (
	QueryTypeOcclusion QueryType = "occlusion"
	QueryTypeTimestamp QueryType = "timestamp"
)

// SurfaceAlphaMode 对应 GPUCanvasAlphaMode。
type SurfaceAlphaMode string

const (
	SurfaceAlphaModeOpaque        SurfaceAlphaMode = "opaque"
	SurfaceAlphaModePremultiplied SurfaceAlphaMode = "premultiplied"
)

// PresentMode 控制呈现时序。
type PresentMode string

const (
	PresentModeFifo        PresentMode = "fifo"
	PresentModeFifoRelaxed PresentMode = "fifo-relaxed"
	PresentModeImmediate   PresentMode = "immediate"
	PresentModeMailbox     PresentMode = "mailbox"
)

// CompositeAlphaMode 用于 Surface 的合成 alpha 模式。
type CompositeAlphaMode string

const (
	CompositeAlphaModeAuto            CompositeAlphaMode = "auto"
	CompositeAlphaModeOpaque          CompositeAlphaMode = "opaque"
	CompositeAlphaModePremultiplied   CompositeAlphaMode = "premultiplied"
	CompositeAlphaModeUnpremultiplied CompositeAlphaMode = "unpremultiplied"
	CompositeAlphaModeInherit         CompositeAlphaMode = "inherit"
)
