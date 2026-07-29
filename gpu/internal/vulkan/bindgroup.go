//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	vkStructureTypeDescriptorSetLayoutCreateInfo = 32
	vkStructureTypeDescriptorPoolCreateInfo      = 33
	vkStructureTypeDescriptorSetAllocateInfo     = 34
	vkStructureTypeWriteDescriptorSet            = 35

	vkDescriptorTypeUniformBuffer = 6

	vkShaderStageAllGraphics = 0x0000001F
)

type vkDescriptorSetLayoutBinding struct {
	Binding            uint32
	DescriptorType     uint32
	DescriptorCount    uint32
	StageFlags         uint32
	PImmutableSamplers uintptr
}

type vkDescriptorSetLayoutCreateInfo struct {
	SType        uint32
	_            uint32
	PNext        uintptr
	Flags        uint32
	BindingCount uint32
	PBindings    uintptr
}

type vkDescriptorPoolSize struct {
	Type            uint32
	DescriptorCount uint32
}

type vkDescriptorPoolCreateInfo struct {
	SType         uint32
	_             uint32
	PNext         uintptr
	Flags         uint32
	MaxSets       uint32
	PoolSizeCount uint32
	_             uint32
	PPoolSizes    uintptr
}

type vkDescriptorSetAllocateInfo struct {
	SType              uint32
	_                  uint32
	PNext              uintptr
	DescriptorPool     uintptr
	DescriptorSetCount uint32
	_                  uint32
	PSetLayouts        uintptr
}

type vkDescriptorBufferInfo struct {
	Buffer uintptr
	Offset uint64
	Range  uint64
}

type vkWriteDescriptorSet struct {
	SType            uint32
	_                uint32
	PNext            uintptr
	DstSet           uintptr
	DstBinding       uint32
	DstArrayElement  uint32
	DescriptorCount  uint32
	DescriptorType   uint32
	PImageInfo       uintptr
	PBufferInfo      uintptr
	PTexelBufferView uintptr
}

type bindGroupLayout struct {
	dev     *Device
	layout  uintptr // VkDescriptorSetLayout（描述符集布局）
	entries []hal.BindGroupLayoutEntry
}

type pipelineLayout struct {
	dev    *Device
	layout uintptr // VkPipelineLayout（管线布局）
	groups []hal.BindGroupLayout
}

type bindGroup struct {
	dev  *Device
	set  uintptr // VkDescriptorSet（描述符集）
	pool uintptr // VkDescriptorPool（描述符池，由本对象持有）
}

func visibilityToVk(v uint32) uint32 {
	var flags uint32
	if v&0x1 != 0 { // 顶点阶段
		flags |= vkShaderStageVertexBit
	}
	if v&0x2 != 0 { // 片元阶段
		flags |= vkShaderStageFragmentBit
	}
	if flags == 0 {
		return vkShaderStageAllGraphics
	}
	return flags
}

func (this *Device) CreateBindGroupLayout(entries []hal.BindGroupLayoutEntry) (hal.BindGroupLayout, error) {
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("vulkan: BindGroupLayout needs entries")
	}
	bindings := make([]vkDescriptorSetLayoutBinding, 0, len(entries))
	for _, e := range entries {
		descType := uint32(vkDescriptorTypeUniformBuffer)
		switch e.BufferType {
		case "", "uniform":
			descType = vkDescriptorTypeUniformBuffer
		case "storage":
			descType = vkDescriptorTypeStorageBuffer
		default:
			return nil, fmt.Errorf("vulkan: unsupported buffer binding type %q", e.BufferType)
		}
		stage := visibilityToVk(e.Visibility)
		if e.Visibility&0x4 != 0 { // 计算阶段
			stage |= 0x00000020
		}
		bindings = append(bindings, vkDescriptorSetLayoutBinding{
			Binding:         e.Binding,
			DescriptorType:  descType,
			DescriptorCount: 1,
			StageFlags:      stage,
		})
	}
	ci := vkDescriptorSetLayoutCreateInfo{
		SType:        vkStructureTypeDescriptorSetLayoutCreateInfo,
		BindingCount: uint32(len(bindings)),
		PBindings:    ptr(unsafe.Pointer(&bindings[0])),
	}
	var layout uintptr
	r, _ := vkCall(this.createDescriptorSetLayout, this.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&layout)))
	keep(ci, bindings)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateDescriptorSetLayout: %w", err)
	}
	this.trackDescSetLayout(layout)
	return &bindGroupLayout{
		dev:     this,
		layout:  layout,
		entries: append([]hal.BindGroupLayoutEntry(nil), entries...),
	}, nil
}

func (this *Device) CreatePipelineLayout(layouts []hal.BindGroupLayout) (hal.PipelineLayout, error) {
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	setLayouts := make([]uintptr, len(layouts))
	for i, l := range layouts {
		bgl, ok := l.(*bindGroupLayout)
		if !ok || bgl == nil || bgl.layout == 0 {
			return nil, fmt.Errorf("vulkan: invalid BindGroupLayout at %d", i)
		}
		setLayouts[i] = bgl.layout
	}
	plCI := vkPipelineLayoutCreateInfo{SType: vkStructureTypePipelineLayoutCreateInfo}
	if len(setLayouts) > 0 {
		plCI.SetLayoutCount = uint32(len(setLayouts))
		plCI.PSetLayouts = ptr(unsafe.Pointer(&setLayouts[0]))
	}
	var layout uintptr
	r, _ := vkCall(this.createPipelineLayout, this.device, ptr(unsafe.Pointer(&plCI)), 0, ptr(unsafe.Pointer(&layout)))
	keep(plCI, setLayouts)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreatePipelineLayout: %w", err)
	}
	this.trackPipeLayout(layout)
	return &pipelineLayout{
		dev:    this,
		layout: layout,
		groups: append([]hal.BindGroupLayout(nil), layouts...),
	}, nil
}

func (this *Device) trackDescSetLayout(layout uintptr) {
	this.descSetLayouts = append(this.descSetLayouts, layout)
}
func (this *Device) trackPipeLayout(layout uintptr) {
	this.pipeLayouts = append(this.pipeLayouts, layout)
}
func (this *Device) trackDescPool(pool uintptr) {
	this.descPools = append(this.descPools, pool)
}

func (this *Device) CreateBindGroup(layout hal.BindGroupLayout, entries []hal.BindGroupEntry) (hal.BindGroup, error) {
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	bgl, ok := layout.(*bindGroupLayout)
	if !ok || bgl == nil || bgl.layout == 0 {
		return nil, fmt.Errorf("vulkan: invalid BindGroupLayout")
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("vulkan: BindGroup needs at least one entry")
	}

	poolSize := vkDescriptorPoolSize{
		Type:            vkDescriptorTypeUniformBuffer,
		DescriptorCount: uint32(len(entries)),
	}
	if len(bgl.entries) > 0 && bgl.entries[0].BufferType == "storage" {
		poolSize.Type = vkDescriptorTypeStorageBuffer
	}
	poolCI := vkDescriptorPoolCreateInfo{
		SType:         vkStructureTypeDescriptorPoolCreateInfo,
		MaxSets:       1,
		PoolSizeCount: 1,
		PPoolSizes:    ptr(unsafe.Pointer(&poolSize)),
	}
	var pool uintptr
	r, _ := vkCall(this.createDescriptorPool, this.device, ptr(unsafe.Pointer(&poolCI)), 0, ptr(unsafe.Pointer(&pool)))
	keep(poolCI, poolSize)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateDescriptorPool: %w", err)
	}
	this.trackDescPool(pool)

	setLayout := bgl.layout
	alloc := vkDescriptorSetAllocateInfo{
		SType:              vkStructureTypeDescriptorSetAllocateInfo,
		DescriptorPool:     pool,
		DescriptorSetCount: 1,
		PSetLayouts:        ptr(unsafe.Pointer(&setLayout)),
	}
	var set uintptr
	r, _ = vkCall(this.allocateDescriptorSets, this.device, ptr(unsafe.Pointer(&alloc)), ptr(unsafe.Pointer(&set)))
	keep(alloc, setLayout)
	if err := vkResult(r); err != nil {
		vkCall(this.destroyDescriptorPool, this.device, pool, 0)
		return nil, fmt.Errorf("vkAllocateDescriptorSets: %w", err)
	}

	for _, e := range entries {
		buf, ok := e.Buffer.(*Buffer)
		if !ok || buf == nil || buf.buffer == 0 {
			vkCall(this.destroyDescriptorPool, this.device, pool, 0)
			return nil, fmt.Errorf("vulkan: BindGroup entry needs buffer")
		}
		size := e.Size
		if size == 0 {
			if e.Offset >= buf.size {
				vkCall(this.destroyDescriptorPool, this.device, pool, 0)
				return nil, fmt.Errorf("vulkan: BindGroup offset out of range")
			}
			size = buf.size - e.Offset
		}
		info := vkDescriptorBufferInfo{
			Buffer: buf.buffer,
			Offset: e.Offset,
			Range:  size,
		}
		descType := uint32(vkDescriptorTypeUniformBuffer)
		for _, le := range bgl.entries {
			if le.Binding == e.Binding && le.BufferType == "storage" {
				descType = vkDescriptorTypeStorageBuffer
				break
			}
		}
		write := vkWriteDescriptorSet{
			SType:           vkStructureTypeWriteDescriptorSet,
			DstSet:          set,
			DstBinding:      e.Binding,
			DescriptorCount: 1,
			DescriptorType:  descType,
			PBufferInfo:     ptr(unsafe.Pointer(&info)),
		}
		vkCall(this.updateDescriptorSets, this.device, 1, ptr(unsafe.Pointer(&write)), 0, 0)
		keep(info, write, buf)
	}
	return &bindGroup{dev: this, set: set, pool: pool}, nil
}

func (this *Device) CreateSampler(desc *hal.SamplerDescriptor) (hal.Sampler, error) {
	_ = desc
	return nil, fmt.Errorf("vulkan: CreateSampler not implemented")
}
