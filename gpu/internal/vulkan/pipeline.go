//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/gpu/wgsl"
)

// 与 examples/triangle 及 wgsl.TestLowerSPIRVTriangle 一致的三角形 WGSL。
const triangleWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) vi: u32) -> @builtin(position) vec4f {
  var pos = array<vec2f, 3>(
    vec2f(0.0, 0.5),
    vec2f(-0.5, -0.5),
    vec2f(0.5, -0.5)
  );
  return vec4f(pos[vi], 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(1.0, 0.2, 0.1, 1.0);
}
`

// Pipeline 持有 Vulkan 图形管线对象。
type Pipeline struct {
	dev              *Device
	shaderModule     uintptr
	layout           uintptr
	ownsLayout       bool // 为 false 表示 layout 来自 CreatePipelineLayout
	pipeline         uintptr
	compatRenderPass uintptr // 若由 CreateRenderPipeline 创建则由其持有
}

// Destroy 释放管线对象。
func (this *Pipeline) Destroy() {
	if this == nil || this.dev == nil || this.dev.device == 0 {
		return
	}
	d := this.dev
	if this.pipeline != 0 && d.destroyPipeline != 0 {
		vkCall(d.destroyPipeline, d.device, this.pipeline, 0)
		this.pipeline = 0
	}
	if this.ownsLayout && this.layout != 0 && d.destroyPipelineLayout != 0 {
		vkCall(d.destroyPipelineLayout, d.device, this.layout, 0)
		this.layout = 0
	}
	if this.shaderModule != 0 && d.destroyShaderModule != 0 {
		vkCall(d.destroyShaderModule, d.device, this.shaderModule, 0)
		this.shaderModule = 0
	}
	if this.compatRenderPass != 0 && d.destroyRenderPass != 0 {
		vkCall(d.destroyRenderPass, d.device, this.compatRenderPass, 0)
		this.compatRenderPass = 0
	}
}

// createTrianglePipeline 基于固定三角形 WGSL，为给定 render pass 构建图形管线。
func (this *Device) createTrianglePipeline(renderPass uintptr) (*Pipeline, error) {
	return this.createGraphicsPipeline(triangleWGSL, "vs_main", "fs_main", renderPass, nil, nil)
}

func (this *Device) createCompatibleRenderPass(vkFmt uint32) (uintptr, error) {
	att := vkAttachmentDescription{
		Format:         vkFmt,
		Samples:        1,
		LoadOp:         vkAttachmentLoadOpClear,
		StoreOp:        vkAttachmentStoreOpStore,
		StencilLoadOp:  vkAttachmentLoadOpDontCare,
		StencilStoreOp: vkAttachmentStoreOpDontCare,
		InitialLayout:  vkImageLayoutUndefined,
		FinalLayout:    vkImageLayoutPresentSrcKHR,
	}
	ref := vkAttachmentReference{Attachment: 0, Layout: vkImageLayoutColorAttachmentOptimal}
	sub := vkSubpassDescription{
		PipelineBindPoint:    vkPipelineBindPointGraphics,
		ColorAttachmentCount: 1,
		PColorAttachments:    ptr(unsafe.Pointer(&ref)),
	}
	dep := vkSubpassDependency{
		SrcSubpass:    vkSubpassExternal,
		DstSubpass:    0,
		SrcStageMask:  vkPipelineStageColorAttachmentOutputBit,
		DstStageMask:  vkPipelineStageColorAttachmentOutputBit,
		DstAccessMask: vkAccessColorAttachmentWriteBit,
	}
	ci := vkRenderPassCreateInfo{
		SType:           vkStructureTypeRenderPassCreateInfo,
		AttachmentCount: 1,
		PAttachments:    ptr(unsafe.Pointer(&att)),
		SubpassCount:    1,
		PSubpasses:      ptr(unsafe.Pointer(&sub)),
		DependencyCount: 1,
		PDependencies:   ptr(unsafe.Pointer(&dep)),
	}
	var rp uintptr
	r, _ := vkCall(this.createRenderPass, this.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&rp)))
	keep(att, ref, sub, dep, ci)
	if err := vkResult(r); err != nil {
		return 0, fmt.Errorf("vkCreateRenderPass (compat): %w", err)
	}
	return rp, nil
}

func formatToVk(format string) uint32 {
	switch format {
	case "rgba8unorm":
		return vkFormatR8G8B8A8Unorm
	default:
		return vkFormatB8G8R8A8Unorm
	}
}

func shaderModuleWGSL(vertex, fragment hal.ShaderModule) (string, error) {
	var vCode, fCode string
	if vertex != nil {
		sm, ok := vertex.(*ShaderModule)
		if !ok {
			return "", fmt.Errorf("vulkan: vertex module type %T", vertex)
		}
		vCode = sm.code
	}
	if fragment != nil {
		sm, ok := fragment.(*ShaderModule)
		if !ok {
			return "", fmt.Errorf("vulkan: fragment module type %T", fragment)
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
		return "", fmt.Errorf("vulkan: CreateRenderPipeline needs WGSL shader module code")
	}
}

// CreateRenderPipeline 将 WGSL 编译为 SPIR-V 并构建图形管线（对外 API 路径）。
func (this *Device) CreateRenderPipeline(desc *hal.RenderPipelineDescriptor) (hal.RenderPipeline, error) {
	if desc == nil {
		return nil, fmt.Errorf("vulkan: nil RenderPipelineDescriptor")
	}
	code, err := shaderModuleWGSL(desc.VertexModule, desc.FragmentModule)
	if err != nil {
		return nil, err
	}
	vsEntry := desc.VertexEntry
	if vsEntry == "" {
		vsEntry = "vs_main"
	}
	fsEntry := desc.FragmentEntry
	if fsEntry == "" {
		fsEntry = "fs_main"
	}
	rp, err := this.createCompatibleRenderPass(formatToVk(desc.TargetFormat))
	if err != nil {
		return nil, err
	}
	pipe, err := this.createGraphicsPipeline(code, vsEntry, fsEntry, rp, desc.VertexBuffers, desc.Layout)
	if err != nil {
		vkCall(this.destroyRenderPass, this.device, rp, 0)
		return nil, err
	}
	pipe.compatRenderPass = rp
	return &RenderPipeline{pipe: pipe}, nil
}

func (this *Device) createGraphicsPipeline(wgslSrc, vsEntry, fsEntry string, renderPass uintptr, vertexBuffers []hal.VertexBufferLayout, halLayout hal.PipelineLayout) (*Pipeline, error) {
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	if renderPass == 0 {
		return nil, fmt.Errorf("vulkan: nil renderPass")
	}
	if vsEntry == "" {
		vsEntry = "vs_main"
	}
	if fsEntry == "" {
		fsEntry = "fs_main"
	}
	mod, err := wgsl.Parse(wgslSrc)
	if err != nil {
		return nil, fmt.Errorf("vulkan wgsl: %w", err)
	}
	ir, err := mod.LowerIR()
	if err != nil {
		return nil, fmt.Errorf("vulkan ir: %w", err)
	}
	spv, err := ir.LowerSPIRV()
	if err != nil {
		return nil, fmt.Errorf("vulkan spirv: %w", err)
	}
	code := spv.Bytes()
	if len(code) == 0 || len(code)%4 != 0 {
		return nil, fmt.Errorf("vulkan: invalid SPIR-V size %d", len(code))
	}

	smCI := vkShaderModuleCreateInfo{
		SType:    vkStructureTypeShaderModuleCreateInfo,
		CodeSize: uintptr(len(code)),
		PCode:    ptr(unsafe.Pointer(&code[0])),
	}
	var sm uintptr
	r, _ := vkCall(this.createShaderModule, this.device, ptr(unsafe.Pointer(&smCI)), 0, ptr(unsafe.Pointer(&sm)))
	keep(smCI, code)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateShaderModule: %w", err)
	}

	plCI := vkPipelineLayoutCreateInfo{SType: vkStructureTypePipelineLayoutCreateInfo}
	var layout uintptr
	ownsLayout := true
	if pl, ok := halLayout.(*pipelineLayout); ok && pl != nil && pl.layout != 0 {
		layout = pl.layout
		ownsLayout = false
	} else {
		r, _ = vkCall(this.createPipelineLayout, this.device, ptr(unsafe.Pointer(&plCI)), 0, ptr(unsafe.Pointer(&layout)))
		keep(plCI)
		if err := vkResult(r); err != nil {
			vkCall(this.destroyShaderModule, this.device, sm, 0)
			return nil, fmt.Errorf("vkCreatePipelineLayout: %w", err)
		}
	}

	vsName, vsBuf := cstr(vsEntry)
	fsName, fsBuf := cstr(fsEntry)
	stages := [2]vkPipelineShaderStageCreateInfo{
		{
			SType:  vkStructureTypePipelineShaderStageCreateInfo,
			Stage:  vkShaderStageVertexBit,
			Module: sm,
			PName:  ptr(unsafe.Pointer(vsName)),
		},
		{
			SType:  vkStructureTypePipelineShaderStageCreateInfo,
			Stage:  vkShaderStageFragmentBit,
			Module: sm,
			PName:  ptr(unsafe.Pointer(fsName)),
		},
	}

	var bindings []vkVertexInputBindingDescription
	var attrs []vkVertexInputAttributeDescription
	for i, vb := range vertexBuffers {
		bindings = append(bindings, vkVertexInputBindingDescription{
			Binding:   uint32(i),
			Stride:    uint32(vb.ArrayStride),
			InputRate: vkVertexInputRateVertex,
		})
		for _, a := range vb.Attributes {
			fmtVK, err := vertexFormatToVk(a.Format)
			if err != nil {
				if ownsLayout {
					vkCall(this.destroyPipelineLayout, this.device, layout, 0)
				}
				vkCall(this.destroyShaderModule, this.device, sm, 0)
				return nil, err
			}
			attrs = append(attrs, vkVertexInputAttributeDescription{
				Location: a.ShaderLocation,
				Binding:  uint32(i),
				Format:   fmtVK,
				Offset:   uint32(a.Offset),
			})
		}
	}
	vertexInput := vkPipelineVertexInputStateCreateInfo{SType: vkStructureTypePipelineVertexInputStateCreateInfo}
	if len(bindings) > 0 {
		vertexInput.VertexBindingDescriptionCount = uint32(len(bindings))
		vertexInput.PVertexBindingDescriptions = ptr(unsafe.Pointer(&bindings[0]))
	}
	if len(attrs) > 0 {
		vertexInput.VertexAttributeDescriptionCount = uint32(len(attrs))
		vertexInput.PVertexAttributeDescriptions = ptr(unsafe.Pointer(&attrs[0]))
	}

	inputAsm := vkPipelineInputAssemblyStateCreateInfo{
		SType:    vkStructureTypePipelineInputAssemblyStateCreateInfo,
		Topology: vkPrimitiveTopologyTriangleList,
	}
	viewport := vkPipelineViewportStateCreateInfo{
		SType:         vkStructureTypePipelineViewportStateCreateInfo,
		ViewportCount: 1,
		ScissorCount:  1,
	}
	raster := vkPipelineRasterizationStateCreateInfo{
		SType:       vkStructureTypePipelineRasterizationStateCreateInfo,
		PolygonMode: vkPolygonModeFill,
		CullMode:    vkCullModeNone,
		FrontFace:   vkFrontFaceCounterClockwise,
		LineWidth:   1,
	}
	msaa := vkPipelineMultisampleStateCreateInfo{
		SType:                vkStructureTypePipelineMultisampleStateCreateInfo,
		RasterizationSamples: vkSampleCount1Bit,
	}
	blendAtt := vkPipelineColorBlendAttachmentState{
		ColorWriteMask: vkColorComponentRBit | vkColorComponentGBit | vkColorComponentBBit | vkColorComponentABit,
	}
	blend := vkPipelineColorBlendStateCreateInfo{
		SType:           vkStructureTypePipelineColorBlendStateCreateInfo,
		AttachmentCount: 1,
		PAttachments:    ptr(unsafe.Pointer(&blendAtt)),
	}
	dynStates := [2]uint32{vkDynamicStateViewport, vkDynamicStateScissor}
	dyn := vkPipelineDynamicStateCreateInfo{
		SType:             vkStructureTypePipelineDynamicStateCreateInfo,
		DynamicStateCount: 2,
		PDynamicStates:    ptr(unsafe.Pointer(&dynStates[0])),
	}
	gpCI := vkGraphicsPipelineCreateInfo{
		SType:               vkStructureTypeGraphicsPipelineCreateInfo,
		StageCount:          2,
		PStages:             ptr(unsafe.Pointer(&stages[0])),
		PVertexInputState:   ptr(unsafe.Pointer(&vertexInput)),
		PInputAssemblyState: ptr(unsafe.Pointer(&inputAsm)),
		PViewportState:      ptr(unsafe.Pointer(&viewport)),
		PRasterizationState: ptr(unsafe.Pointer(&raster)),
		PMultisampleState:   ptr(unsafe.Pointer(&msaa)),
		PColorBlendState:    ptr(unsafe.Pointer(&blend)),
		PDynamicState:       ptr(unsafe.Pointer(&dyn)),
		Layout:              layout,
		RenderPass:          renderPass,
		Subpass:             0,
		BasePipelineIndex:   -1,
	}
	var pipe uintptr
	r, _ = vkCall(this.createGraphicsPipelines, this.device, 0, 1, ptr(unsafe.Pointer(&gpCI)), 0, ptr(unsafe.Pointer(&pipe)))
	keep(stages, vsBuf, fsBuf, bindings, attrs, vertexInput, inputAsm, viewport, raster, msaa, blendAtt, blend, dynStates, dyn, gpCI)
	if err := vkResult(r); err != nil {
		if ownsLayout {
			vkCall(this.destroyPipelineLayout, this.device, layout, 0)
		}
		vkCall(this.destroyShaderModule, this.device, sm, 0)
		return nil, fmt.Errorf("vkCreateGraphicsPipelines: %w", err)
	}
	return &Pipeline{dev: this, pipeline: pipe, layout: layout, ownsLayout: ownsLayout, shaderModule: sm}, nil
}

func vertexFormatToVk(format string) (uint32, error) {
	switch format {
	case "float32x2":
		return vkFormatR32G32Sfloat, nil
	default:
		return 0, fmt.Errorf("vulkan: unsupported vertex format %q", format)
	}
}
