//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	vkStructureTypeBufferCreateInfo   = 12
	vkStructureTypeMemoryAllocateInfo = 13

	vkBufferUsageTransferSrcBit   = 0x00000001
	vkBufferUsageTransferDstBit   = 0x00000002
	vkBufferUsageUniformBufferBit = 0x00000010
	vkBufferUsageIndexBufferBit   = 0x00000040
	vkBufferUsageVertexBufferBit  = 0x00000080

	vkMemoryPropertyDeviceLocalBit  = 0x00000001
	vkMemoryPropertyHostVisibleBit  = 0x00000002
	vkMemoryPropertyHostCoherentBit = 0x00000004

	vkFormatR32G32Sfloat = 103

	vkVertexInputRateVertex = 0

	vkIndexTypeUint16 = 0
	vkIndexTypeUint32 = 1

	// WebGPU 用途位标志
	usageVertex  = 0x0020
	usageIndex   = 0x0010
	usageCopyDst = 0x0008
	usageUniform = 0x0040
)

type vkBufferCreateInfo struct {
	SType                 uint32
	_                     uint32
	PNext                 uintptr
	Flags                 uint32
	_                     uint32
	Size                  uint64
	Usage                 uint32
	SharingMode           uint32
	QueueFamilyIndexCount uint32
	_                     uint32
	PQueueFamilyIndices   uintptr
}

type vkMemoryRequirements struct {
	Size           uint64
	Alignment      uint64
	MemoryTypeBits uint32
	_              uint32
}

type vkMemoryAllocateInfo struct {
	SType           uint32
	_               uint32
	PNext           uintptr
	AllocationSize  uint64
	MemoryTypeIndex uint32
	_               uint32
}

type vkVertexInputBindingDescription struct {
	Binding   uint32
	Stride    uint32
	InputRate uint32
}

type vkVertexInputAttributeDescription struct {
	Location uint32
	Binding  uint32
	Format   uint32
	Offset   uint32
}

// VkPhysicalDeviceMemoryProperties 较大；读入固定暂存区。
const (
	vkMaxMemoryTypes = 32
	vkMaxMemoryHeaps = 16
)

type vkMemoryType struct {
	PropertyFlags uint32
	HeapIndex     uint32
}

type vkMemoryHeap struct {
	Size  uint64
	Flags uint32
	_     uint32
}

type vkPhysicalDeviceMemoryProperties struct {
	MemoryTypeCount uint32
	MemoryTypes     [vkMaxMemoryTypes]vkMemoryType
	MemoryHeapCount uint32
	MemoryHeaps     [vkMaxMemoryHeaps]vkMemoryHeap
}

func (this *Device) CreateBuffer(size uint64, usage uint32, mapped bool) (hal.Buffer, error) {
	_ = mapped
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	if size == 0 {
		size = 1
	}
	vkUsage := uint32(0)
	if usage&usageVertex != 0 {
		vkUsage |= vkBufferUsageVertexBufferBit
	}
	if usage&usageIndex != 0 {
		vkUsage |= vkBufferUsageIndexBufferBit
	}
	if usage&usageUniform != 0 {
		vkUsage |= vkBufferUsageUniformBufferBit
	}
	if usage&usageStorage != 0 {
		vkUsage |= vkBufferUsageStorageBufferBit
	}
	if usage&usageCopyDst != 0 {
		vkUsage |= vkBufferUsageTransferDstBit
	}
	if usage&usageCopySrc != 0 {
		vkUsage |= vkBufferUsageTransferSrcBit
	}
	if usage&usageQueryResolve != 0 || usage&usageMapRead != 0 {
		vkUsage |= vkBufferUsageTransferDstBit
	}
	if vkUsage == 0 {
		vkUsage = vkBufferUsageVertexBufferBit | vkBufferUsageTransferDstBit
	}

	bci := vkBufferCreateInfo{
		SType:       vkStructureTypeBufferCreateInfo,
		Size:        size,
		Usage:       vkUsage,
		SharingMode: vkSharingModeExclusive,
	}
	var buf uintptr
	r, _ := vkCall(this.createBuffer, this.device, ptr(unsafe.Pointer(&bci)), 0, ptr(unsafe.Pointer(&buf)))
	keep(bci)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateBuffer: %w", err)
	}

	var req vkMemoryRequirements
	vkCall(this.getBufferMemoryRequirements, this.device, buf, ptr(unsafe.Pointer(&req)))
	keep(req)

	memType, err := this.findHostVisibleMemoryType(req.MemoryTypeBits)
	if err != nil {
		vkCall(this.destroyBuffer, this.device, buf, 0)
		return nil, err
	}
	mai := vkMemoryAllocateInfo{
		SType:           vkStructureTypeMemoryAllocateInfo,
		AllocationSize:  req.Size,
		MemoryTypeIndex: memType,
	}
	var mem uintptr
	r, _ = vkCall(this.allocateMemory, this.device, ptr(unsafe.Pointer(&mai)), 0, ptr(unsafe.Pointer(&mem)))
	keep(mai)
	if err := vkResult(r); err != nil {
		vkCall(this.destroyBuffer, this.device, buf, 0)
		return nil, fmt.Errorf("vkAllocateMemory: %w", err)
	}
	r, _ = vkCall(this.bindBufferMemory, this.device, buf, mem, 0)
	if err := vkResult(r); err != nil {
		vkCall(this.freeMemory, this.device, mem, 0)
		vkCall(this.destroyBuffer, this.device, buf, 0)
		return nil, fmt.Errorf("vkBindBufferMemory: %w", err)
	}
	return &Buffer{size: size, buffer: buf, memory: mem, dev: this, usage: usage}, nil
}

func (this *Device) findHostVisibleMemoryType(typeBits uint32) (uint32, error) {
	var props vkPhysicalDeviceMemoryProperties
	vkCall(this.inst.getPhysicalDeviceMemoryProps, this.physical, ptr(unsafe.Pointer(&props)))
	keep(props)
	want := uint32(vkMemoryPropertyHostVisibleBit | vkMemoryPropertyHostCoherentBit)
	for i := uint32(0); i < props.MemoryTypeCount; i++ {
		if typeBits&(1<<i) == 0 {
			continue
		}
		if props.MemoryTypes[i].PropertyFlags&want == want {
			return i, nil
		}
	}
	// 回退：仅要求主机可见。
	for i := uint32(0); i < props.MemoryTypeCount; i++ {
		if typeBits&(1<<i) == 0 {
			continue
		}
		if props.MemoryTypes[i].PropertyFlags&vkMemoryPropertyHostVisibleBit != 0 {
			return i, nil
		}
	}
	return 0, fmt.Errorf("vulkan: no HOST_VISIBLE memory type")
}

func (this *Queue) WriteBuffer(buffer hal.Buffer, offset uint64, data []byte) error {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.buffer == 0 || buf.memory == 0 {
		return fmt.Errorf("vulkan: invalid buffer")
	}
	if len(data) == 0 {
		return nil
	}
	if offset+uint64(len(data)) > buf.size {
		return fmt.Errorf("vulkan: WriteBuffer out of range")
	}
	var mapped unsafe.Pointer
	r, _ := vkCall(buf.dev.mapMemory, buf.dev.device, buf.memory, 0, uintptr(buf.size), 0, ptr(unsafe.Pointer(&mapped)))
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkMapMemory: %w", err)
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(mapped)+uintptr(offset))), len(data))
	copy(dst, data)
	vkCall(buf.dev.unmapMemory, buf.dev.device, buf.memory)
	keep(data)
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
	return fmt.Errorf("vulkan: WriteTexture not implemented")
}

type Buffer struct {
	size   uint64
	buffer uintptr // VkBuffer
	memory uintptr // VkDeviceMemory
	dev    *Device
	usage  uint32
	mapped []byte
}

func (this *Buffer) Size() uint64 { return this.size }
func (this *Buffer) Destroy() {
	if this == nil || this.dev == nil {
		return
	}
	this.Unmap()
	if this.buffer != 0 {
		vkCall(this.dev.destroyBuffer, this.dev.device, this.buffer, 0)
		this.buffer = 0
	}
	if this.memory != 0 {
		vkCall(this.dev.freeMemory, this.dev.device, this.memory, 0)
		this.memory = 0
	}
}
func (this *Buffer) Map(offset, size uint64) ([]byte, error) {
	if this == nil || this.dev == nil || this.memory == 0 {
		return nil, fmt.Errorf("vulkan: invalid buffer")
	}
	if size == 0 {
		if offset >= this.size {
			return nil, fmt.Errorf("vulkan: Map out of range")
		}
		size = this.size - offset
	}
	if offset+size > this.size {
		return nil, fmt.Errorf("vulkan: Map out of range")
	}
	var mapped unsafe.Pointer
	r, _ := vkCall(this.dev.mapMemory, this.dev.device, this.memory, 0, uintptr(this.size), 0, ptr(unsafe.Pointer(&mapped)))
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkMapMemory: %w", err)
	}
	this.mapped = unsafe.Slice((*byte)(mapped), int(this.size))
	return this.mapped[offset : offset+size], nil
}
func (this *Buffer) Unmap() {
	if this == nil || this.dev == nil || this.mapped == nil {
		return
	}
	vkCall(this.dev.unmapMemory, this.dev.device, this.memory)
	this.mapped = nil
}
