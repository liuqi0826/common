//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/gpu/wgsl"
)

const (
	vkStructureTypeComputePipelineCreateInfo = 29
	vkStructureTypeBufferCopy                = 0 // 未使用；VkBufferCopy 无 sType
	vkStructureTypeMemoryBarrier             = 46
	vkStructureTypeBufferMemoryBarrier       = 44

	vkDescriptorTypeStorageBuffer = 7
	vkPipelineBindPointCompute    = 1

	vkAccessShaderWriteBit   = 0x00000040
	vkAccessTransferReadBit  = 0x00000800
	vkAccessTransferWriteBit = 0x00001000
	vkAccessHostReadBit      = 0x00002000

	vkPipelineStageComputeShaderBit = 0x00000800
	vkPipelineStageTransferBit      = 0x00001000
	vkPipelineStageHostBit          = 0x00004000

	vkBufferUsageStorageBufferBit = 0x00000020

	usageCopySrc = 0x0004
	usageStorage = 0x0080
	usageMapRead = 0x0001
)

type vkComputePipelineCreateInfo struct {
	SType              uint32
	_                  uint32
	PNext              uintptr
	Flags              uint32
	_                  uint32
	Stage              vkPipelineShaderStageCreateInfo
	Layout             uintptr
	BasePipelineHandle uintptr
	BasePipelineIndex  int32
	_                  uint32
}

type vkBufferCopy struct {
	SrcOffset uint64
	DstOffset uint64
	Size      uint64
}

type vkMemoryBarrier struct {
	SType         uint32
	_             uint32
	PNext         uintptr
	SrcAccessMask uint32
	DstAccessMask uint32
}

type ComputePipeline struct {
	dev          *Device
	shaderModule uintptr
	layout       uintptr
	setLayout    uintptr
	pipeline     uintptr
}

func (this *ComputePipeline) Destroy() {
	if this == nil || this.dev == nil {
		return
	}
	d := this.dev
	if this.pipeline != 0 {
		vkCall(d.destroyPipeline, d.device, this.pipeline, 0)
		this.pipeline = 0
	}
	if this.layout != 0 {
		vkCall(d.destroyPipelineLayout, d.device, this.layout, 0)
		this.layout = 0
	}
	if this.setLayout != 0 {
		vkCall(d.destroyDescriptorSetLayout, d.device, this.setLayout, 0)
		this.setLayout = 0
	}
	if this.shaderModule != 0 {
		vkCall(d.destroyShaderModule, d.device, this.shaderModule, 0)
		this.shaderModule = 0
	}
}

func (this *Device) CreateComputePipeline(code, entry string, _ hal.PipelineLayout) (hal.ComputePipeline, error) {
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	if entry == "" {
		entry = "cs_main"
	}
	mod, err := wgsl.Parse(code)
	if err != nil {
		return nil, fmt.Errorf("vulkan compute wgsl: %w", err)
	}
	ir, err := mod.LowerIR()
	if err != nil {
		return nil, fmt.Errorf("vulkan compute ir: %w", err)
	}
	spv, err := ir.LowerSPIRV()
	if err != nil {
		return nil, fmt.Errorf("vulkan compute spirv: %w", err)
	}
	words := spv.Bytes()
	if len(words) == 0 || len(words)%4 != 0 {
		return nil, fmt.Errorf("vulkan: invalid compute SPIR-V size %d", len(words))
	}

	smCI := vkShaderModuleCreateInfo{
		SType:    vkStructureTypeShaderModuleCreateInfo,
		CodeSize: uintptr(len(words)),
		PCode:    ptr(unsafe.Pointer(&words[0])),
	}
	var sm uintptr
	r, _ := vkCall(this.createShaderModule, this.device, ptr(unsafe.Pointer(&smCI)), 0, ptr(unsafe.Pointer(&sm)))
	keep(smCI, words)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateShaderModule (compute): %w", err)
	}

	binding := vkDescriptorSetLayoutBinding{
		Binding:         0,
		DescriptorType:  vkDescriptorTypeStorageBuffer,
		DescriptorCount: 1,
		StageFlags:      0x00000020, // VK_SHADER_STAGE_COMPUTE_BIT（计算着色器阶段）
	}
	dslCI := vkDescriptorSetLayoutCreateInfo{
		SType:        vkStructureTypeDescriptorSetLayoutCreateInfo,
		BindingCount: 1,
		PBindings:    ptr(unsafe.Pointer(&binding)),
	}
	var setLayout uintptr
	r, _ = vkCall(this.createDescriptorSetLayout, this.device, ptr(unsafe.Pointer(&dslCI)), 0, ptr(unsafe.Pointer(&setLayout)))
	keep(dslCI, binding)
	if err := vkResult(r); err != nil {
		vkCall(this.destroyShaderModule, this.device, sm, 0)
		return nil, fmt.Errorf("vkCreateDescriptorSetLayout (compute): %w", err)
	}

	plCI := vkPipelineLayoutCreateInfo{
		SType:          vkStructureTypePipelineLayoutCreateInfo,
		SetLayoutCount: 1,
		PSetLayouts:    ptr(unsafe.Pointer(&setLayout)),
	}
	var layout uintptr
	r, _ = vkCall(this.createPipelineLayout, this.device, ptr(unsafe.Pointer(&plCI)), 0, ptr(unsafe.Pointer(&layout)))
	keep(plCI, setLayout)
	if err := vkResult(r); err != nil {
		vkCall(this.destroyDescriptorSetLayout, this.device, setLayout, 0)
		vkCall(this.destroyShaderModule, this.device, sm, 0)
		return nil, fmt.Errorf("vkCreatePipelineLayout (compute): %w", err)
	}

	csName, csBuf := cstr(entry)
	stage := vkPipelineShaderStageCreateInfo{
		SType:  vkStructureTypePipelineShaderStageCreateInfo,
		Stage:  0x00000020, // 计算着色器阶段
		Module: sm,
		PName:  ptr(unsafe.Pointer(csName)),
	}
	cpCI := vkComputePipelineCreateInfo{
		SType:             vkStructureTypeComputePipelineCreateInfo,
		Stage:             stage,
		Layout:            layout,
		BasePipelineIndex: -1,
	}
	var pipe uintptr
	r, _ = vkCall(this.createComputePipelines, this.device, 0, 1, ptr(unsafe.Pointer(&cpCI)), 0, ptr(unsafe.Pointer(&pipe)))
	keep(stage, csBuf, cpCI)
	if err := vkResult(r); err != nil {
		vkCall(this.destroyPipelineLayout, this.device, layout, 0)
		vkCall(this.destroyDescriptorSetLayout, this.device, setLayout, 0)
		vkCall(this.destroyShaderModule, this.device, sm, 0)
		return nil, fmt.Errorf("vkCreateComputePipelines: %w", err)
	}
	return &ComputePipeline{
		dev: this, shaderModule: sm, layout: layout, setLayout: setLayout, pipeline: pipe,
	}, nil
}

type ComputePass struct {
	enc         *CommandEncoder
	pipeline    *ComputePipeline
	bindGroup   *bindGroup
	dx, dy, dz  uint32
	hasDispatch bool
}

func (this *ComputePass) SetPipeline(pipe hal.ComputePipeline) {
	if cp, ok := pipe.(*ComputePipeline); ok {
		this.pipeline = cp
	}
}

func (this *ComputePass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	_ = dynamicOffsets
	if index != 0 {
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok || bg == nil {
		this.bindGroup = nil
		return
	}
	this.bindGroup = bg
}

func (this *ComputePass) Dispatch(x, y, z uint32) {
	if x == 0 {
		x = 1
	}
	if y == 0 {
		y = 1
	}
	if z == 0 {
		z = 1
	}
	this.dx, this.dy, this.dz = x, y, z
	this.hasDispatch = true
}

func (this *ComputePass) End() {}

type bufferCopy struct {
	src, dst             *Buffer
	srcOff, dstOff, size uint64
}

func (this *Device) ensureComputePool() error {
	if this.computePool != 0 {
		return nil
	}
	ci := vkCommandPoolCreateInfo{
		SType:            vkStructureTypeCommandPoolCreateInfo,
		Flags:            vkCommandPoolCreateResetCommandBufferBit,
		QueueFamilyIndex: this.gfxFamily,
	}
	var pool uintptr
	r, _ := vkCall(this.createCommandPool, this.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&pool)))
	keep(ci)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkCreateCommandPool (compute): %w", err)
	}
	this.computePool = pool
	return nil
}

func (this *CommandEncoder) recordComputeWork() error {
	d := this.dev
	if err := d.ensureComputePool(); err != nil {
		return err
	}
	alloc := vkCommandBufferAllocateInfo{
		SType:              vkStructureTypeCommandBufferAllocateInfo,
		CommandPool:        d.computePool,
		Level:              vkCommandBufferLevelPrimary,
		CommandBufferCount: 1,
	}
	var cmd uintptr
	r, _ := vkCall(d.allocateCommandBuffers, d.device, ptr(unsafe.Pointer(&alloc)), ptr(unsafe.Pointer(&cmd)))
	keep(alloc)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkAllocateCommandBuffers (compute): %w", err)
	}
	begin := vkCommandBufferBeginInfo{SType: vkStructureTypeCommandBufferBeginInfo}
	r, _ = vkCall(d.beginCommandBuffer, cmd, ptr(unsafe.Pointer(&begin)))
	keep(begin)
	if err := vkResult(r); err != nil {
		return err
	}

	this.resetTimestampPools(cmd)
	this.recordTimestampWrites(cmd, false)

	cp := this.compute
	if cp != nil && cp.hasDispatch && cp.pipeline != nil && cp.pipeline.pipeline != 0 {
		vkCall(d.cmdBindPipeline, cmd, vkPipelineBindPointCompute, cp.pipeline.pipeline)
		if cp.bindGroup != nil && cp.bindGroup.set != 0 {
			set := cp.bindGroup.set
			vkCall(d.cmdBindDescriptorSets, cmd, vkPipelineBindPointCompute, cp.pipeline.layout, 0, 1, ptr(unsafe.Pointer(&set)), 0, 0)
			keep(set)
		}
		vkCall(d.cmdDispatch, cmd, uintptr(cp.dx), uintptr(cp.dy), uintptr(cp.dz))
	}

	this.recordTimestampWrites(cmd, true)
	this.timestamps = nil

	if len(this.copies) > 0 {
		barrier := vkMemoryBarrier{
			SType:         vkStructureTypeMemoryBarrier,
			SrcAccessMask: vkAccessShaderWriteBit,
			DstAccessMask: vkAccessTransferReadBit,
		}
		vkCall(d.cmdPipelineBarrier, cmd,
			uintptr(vkPipelineStageComputeShaderBit),
			uintptr(vkPipelineStageTransferBit),
			0, 1, ptr(unsafe.Pointer(&barrier)), 0, 0, 0, 0)
		keep(barrier)
		for _, c := range this.copies {
			region := vkBufferCopy{SrcOffset: c.srcOff, DstOffset: c.dstOff, Size: c.size}
			vkCall(d.cmdCopyBuffer, cmd, c.src.buffer, c.dst.buffer, 1, ptr(unsafe.Pointer(&region)))
			keep(region)
		}
		hostBarrier := vkMemoryBarrier{
			SType:         vkStructureTypeMemoryBarrier,
			SrcAccessMask: vkAccessTransferWriteBit,
			DstAccessMask: vkAccessHostReadBit,
		}
		vkCall(d.cmdPipelineBarrier, cmd,
			uintptr(vkPipelineStageTransferBit),
			uintptr(vkPipelineStageHostBit),
			0, 1, ptr(unsafe.Pointer(&hostBarrier)), 0, 0, 0, 0)
		keep(hostBarrier)
	}

	this.recordQueryResolves(cmd)

	r, _ = vkCall(d.endCommandBuffer, cmd)
	if err := vkResult(r); err != nil {
		return err
	}
	this.cmd = cmd
	this.needsSubmit = true
	return nil
}
