//go:build (linux && !android) || windows

package vulkan

// 管线 / 着色器 / 绘制相关常量与结构体（Vulkan 三角形，L2）。

const (
	vkStructureTypeShaderModuleCreateInfo               = 16
	vkStructureTypePipelineShaderStageCreateInfo        = 18
	vkStructureTypePipelineVertexInputStateCreateInfo   = 19
	vkStructureTypePipelineInputAssemblyStateCreateInfo = 20
	vkStructureTypePipelineViewportStateCreateInfo      = 22
	vkStructureTypePipelineRasterizationStateCreateInfo = 23
	vkStructureTypePipelineMultisampleStateCreateInfo   = 24
	vkStructureTypePipelineColorBlendStateCreateInfo    = 26
	vkStructureTypePipelineDynamicStateCreateInfo       = 27
	vkStructureTypeGraphicsPipelineCreateInfo           = 28
	vkStructureTypePipelineLayoutCreateInfo             = 30

	vkShaderStageVertexBit   = 0x00000001
	vkShaderStageFragmentBit = 0x00000010

	vkPrimitiveTopologyTriangleList = 3
	vkPolygonModeFill               = 0
	vkCullModeNone                  = 0
	vkFrontFaceCounterClockwise     = 0
	vkSampleCount1Bit               = 0x00000001

	vkColorComponentRBit = 0x00000001
	vkColorComponentGBit = 0x00000002
	vkColorComponentBBit = 0x00000004
	vkColorComponentABit = 0x00000008

	vkDynamicStateViewport = 0
	vkDynamicStateScissor  = 1
)

type vkShaderModuleCreateInfo struct {
	SType    uint32
	_        uint32
	PNext    uintptr
	Flags    uint32
	_        uint32
	CodeSize uintptr
	PCode    uintptr
}

type vkPipelineShaderStageCreateInfo struct {
	SType               uint32
	_                   uint32
	PNext               uintptr
	Flags               uint32
	Stage               uint32
	Module              uintptr
	PName               uintptr
	PSpecializationInfo uintptr
}

type vkPipelineVertexInputStateCreateInfo struct {
	SType                           uint32
	_                               uint32
	PNext                           uintptr
	Flags                           uint32
	VertexBindingDescriptionCount   uint32
	PVertexBindingDescriptions      uintptr
	VertexAttributeDescriptionCount uint32
	_                               uint32
	PVertexAttributeDescriptions    uintptr
}

type vkPipelineInputAssemblyStateCreateInfo struct {
	SType                  uint32
	_                      uint32
	PNext                  uintptr
	Flags                  uint32
	Topology               uint32
	PrimitiveRestartEnable uint32
}

type vkViewport struct {
	X        float32
	Y        float32
	Width    float32
	Height   float32
	MinDepth float32
	MaxDepth float32
}

type vkPipelineViewportStateCreateInfo struct {
	SType         uint32
	_             uint32
	PNext         uintptr
	Flags         uint32
	ViewportCount uint32
	PViewports    uintptr
	ScissorCount  uint32
	_             uint32
	PScissors     uintptr
}

type vkPipelineRasterizationStateCreateInfo struct {
	SType                   uint32
	_                       uint32
	PNext                   uintptr
	Flags                   uint32
	DepthClampEnable        uint32
	RasterizerDiscardEnable uint32
	PolygonMode             uint32
	CullMode                uint32
	FrontFace               uint32
	DepthBiasEnable         uint32
	DepthBiasConstantFactor float32
	DepthBiasClamp          float32
	DepthBiasSlopeFactor    float32
	LineWidth               float32
}

type vkPipelineMultisampleStateCreateInfo struct {
	SType                 uint32
	_                     uint32
	PNext                 uintptr
	Flags                 uint32
	RasterizationSamples  uint32
	SampleShadingEnable   uint32
	MinSampleShading      float32
	PSampleMask           uintptr
	AlphaToCoverageEnable uint32
	AlphaToOneEnable      uint32
}

type vkPipelineColorBlendAttachmentState struct {
	BlendEnable         uint32
	SrcColorBlendFactor uint32
	DstColorBlendFactor uint32
	ColorBlendOp        uint32
	SrcAlphaBlendFactor uint32
	DstAlphaBlendFactor uint32
	AlphaBlendOp        uint32
	ColorWriteMask      uint32
}

type vkPipelineColorBlendStateCreateInfo struct {
	SType           uint32
	_               uint32
	PNext           uintptr
	Flags           uint32
	LogicOpEnable   uint32
	LogicOp         uint32
	AttachmentCount uint32
	PAttachments    uintptr
	BlendConstants  [4]float32
}

type vkPipelineDynamicStateCreateInfo struct {
	SType             uint32
	_                 uint32
	PNext             uintptr
	Flags             uint32
	DynamicStateCount uint32
	PDynamicStates    uintptr
}

type vkPipelineLayoutCreateInfo struct {
	SType                  uint32
	_                      uint32
	PNext                  uintptr
	Flags                  uint32
	SetLayoutCount         uint32
	PSetLayouts            uintptr
	PushConstantRangeCount uint32
	_                      uint32
	PPushConstantRanges    uintptr
}

type vkGraphicsPipelineCreateInfo struct {
	SType               uint32
	_                   uint32
	PNext               uintptr
	Flags               uint32
	StageCount          uint32
	PStages             uintptr
	PVertexInputState   uintptr
	PInputAssemblyState uintptr
	PTessellationState  uintptr
	PViewportState      uintptr
	PRasterizationState uintptr
	PMultisampleState   uintptr
	PDepthStencilState  uintptr
	PColorBlendState    uintptr
	PDynamicState       uintptr
	Layout              uintptr
	RenderPass          uintptr
	Subpass             uint32
	_                   uint32
	BasePipelineHandle  uintptr
	BasePipelineIndex   int32
	_                   uint32
}
