//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	d3d12HeapFlagNone = 0

	d3d12ResourceDimensionBuffer = 1
	d3d12TextureLayoutRowMajor   = 1

	d3d12ResourceStateGenericRead = 0x00000AC3

	d3d12InputClassificationPerVertexData   = 0
	d3d12InputClassificationPerInstanceData = 1

	dxgiFormatR32G32Float    = 16
	dxgiFormatR32G32B32Float = 6
	dxgiFormatR32Float       = 41
	dxgiFormatR32Uint        = 42
	dxgiFormatR16Uint        = 57

	// webgpu BufferUsage 位（镜像）
	usageCopySrc  = 0x0004
	usageCopyDst  = 0x0008
	usageUniform  = 0x0040
	usageStorage  = 0x0080
	usageMapRead  = 0x0001
	usageMapWrite = 0x0002
)

type d3d12HeapProperties struct {
	Type                 uint32
	CPUPageProperty      uint32
	MemoryPoolPreference uint32
	CreationNodeMask     uint32
	VisibleNodeMask      uint32
}

type d3d12ResourceDesc struct {
	Dimension        uint32
	_                uint32
	Alignment        uint64
	Width            uint64
	Height           uint32
	DepthOrArraySize uint16
	MipLevels        uint16
	Format           uint32
	SampleDesc       dxgiSampleDesc
	Layout           uint32
	Flags            uint32
}

type d3d12InputElementDesc struct {
	SemanticName         uintptr
	SemanticIndex        uint32
	Format               uint32
	InputSlot            uint32
	AlignedByteOffset    uint32
	InputSlotClass       uint32
	InstanceDataStepRate uint32
}

type d3d12VertexBufferView struct {
	BufferLocation uint64
	SizeInBytes    uint32
	StrideInBytes  uint32
}

type d3d12IndexBufferView struct {
	BufferLocation uint64
	SizeInBytes    uint32
	Format         uint32
}

type d3d12Range struct {
	Begin uintptr
	End   uintptr
}

func (this *Device) CreateBuffer(size uint64, usage uint32, mapped bool) (hal.Buffer, error) {
	if this == nil || this.device == nil {
		return nil, fmt.Errorf("d3d12: nil device")
	}
	if size == 0 {
		size = 1
	}
	const cbvAlign = 256
	if usage&usageUniform != 0 {
		size = (size + cbvAlign - 1) &^ (cbvAlign - 1)
		if size == 0 {
			size = cbvAlign
		}
	}

	heapType := uint32(d3d12HeapTypeUpload)
	initState := uint32(d3d12ResourceStateGenericRead)
	flags := uint32(d3d12ResourceFlagNone)
	switch {
	case usage&usageStorage != 0:
		heapType = d3d12HeapTypeDefault
		// COMMON 可使缓冲区状态提升以用于 root UAV；若设显式 UAV 初始状态，
		// 再做 UAV→COPY_SOURCE 转换，此路径上 Close 会失败。
		initState = d3d12ResourceStateCommon
		flags = d3d12ResourceFlagAllowUnorderedAccess
		// 结构化 UAV 缓冲区：保持较宽裕的最小尺寸。
		if size < 256 {
			size = 256
		}
	case usage&usageMapRead != 0:
		heapType = d3d12HeapTypeReadback
		initState = d3d12ResourceStateCopyDest
	default:
		heapType = d3d12HeapTypeUpload
		initState = d3d12ResourceStateGenericRead
	}

	heap := d3d12HeapProperties{Type: heapType, CreationNodeMask: 1, VisibleNodeMask: 1}
	desc := d3d12ResourceDesc{
		Dimension:        d3d12ResourceDimensionBuffer,
		Width:            size,
		Height:           1,
		DepthOrArraySize: 1,
		MipLevels:        1,
		SampleDesc:       dxgiSampleDesc{Count: 1},
		Layout:           d3d12TextureLayoutRowMajor,
		Flags:            flags,
	}
	var res unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateCommittedResource)
	r, _ := call(fn,
		uintptr(this.device),
		uintptr(unsafe.Pointer(&heap)),
		uintptr(d3d12HeapFlagNone),
		uintptr(unsafe.Pointer(&desc)),
		uintptr(initState),
		0,
		uintptr(unsafe.Pointer(&iidID3D12Resource)),
		uintptr(unsafe.Pointer(&res)),
	)
	runtime.KeepAlive(heap)
	runtime.KeepAlive(desc)
	if err := hresult(r); err != nil {
		return nil, fmtErr("CreateCommittedResource", err)
	}
	if res == nil {
		return nil, fmt.Errorf("d3d12: CreateCommittedResource returned nil")
	}
	_ = mapped
	_ = usageCopySrc
	_ = usageCopyDst
	_ = usageMapWrite
	b := &Buffer{
		size:     size,
		resource: res,
		gpuVA:    resourceGetGPUVirtualAddress(res),
		state:    initState,
		usage:    usage,
	}
	return b, nil
}

func writeUploadBuffer(q *Queue, buffer hal.Buffer, offset uint64, data []byte) error {
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.resource == nil {
		return fmt.Errorf("d3d12: invalid buffer")
	}
	if len(data) == 0 {
		return nil
	}
	if offset+uint64(len(data)) > buf.size {
		return fmt.Errorf("d3d12: WriteBuffer out of range")
	}
	if buf.usage&usageStorage != 0 || buf.usage&usageMapRead != 0 {
		return fmt.Errorf("d3d12: WriteBuffer only supports UPLOAD heaps")
	}
	// 出参加在堆上，避免栈帧移动导致 Map 写丢指针（见 resourceMap 注释）。
	mapped := new(unsafe.Pointer)
	writeRange := &d3d12Range{Begin: 0, End: 0} // 仅写入、不读回
	if err := resourceMap(buf.resource, 0, writeRange, mapped); err != nil {
		return fmtErr("Map(upload)", err)
	}
	ptr := *mapped
	if ptr == nil {
		resourceUnmap(buf.resource, 0, nil)
		return fmt.Errorf("d3d12: Map returned nil pointer")
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ptr)+uintptr(offset))), len(data))
	copy(dst, data)
	written := &d3d12Range{Begin: uintptr(offset), End: uintptr(offset) + uintptr(len(data))}
	resourceUnmap(buf.resource, 0, written)
	runtime.KeepAlive(mapped)
	runtime.KeepAlive(data)
	return nil
}

func (this *Buffer) Map(offset, size uint64) ([]byte, error) {
	if this == nil || this.resource == nil {
		return nil, fmt.Errorf("d3d12: nil buffer")
	}
	if this.usage&usageMapRead == 0 {
		return nil, fmt.Errorf("d3d12: Map requires MAP_READ buffer")
	}
	if size == 0 {
		if offset >= this.size {
			return nil, fmt.Errorf("d3d12: Map out of range")
		}
		size = this.size - offset
	}
	if offset+size > this.size {
		return nil, fmt.Errorf("d3d12: Map out of range")
	}
	mapped := new(unsafe.Pointer)
	readRange := &d3d12Range{Begin: uintptr(offset), End: uintptr(offset + size)}
	if err := resourceMap(this.resource, 0, readRange, mapped); err != nil {
		return nil, fmtErr("Map(readback)", err)
	}
	ptr := *mapped
	if ptr == nil {
		resourceUnmap(this.resource, 0, nil)
		return nil, fmt.Errorf("d3d12: Map returned nil pointer")
	}
	this.mapped = true
	out := make([]byte, size)
	src := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ptr)+uintptr(offset))), size)
	copy(out, src)
	runtime.KeepAlive(mapped)
	return out, nil
}

func (this *Buffer) Unmap() {
	if this == nil || this.resource == nil || !this.mapped {
		return
	}
	resourceUnmap(this.resource, 0, nil)
	this.mapped = false
}

func vertexFormatToDXGI(format string) (uint32, error) {
	switch format {
	case "float32", "float32x1":
		return dxgiFormatR32Float, nil
	case "float32x2":
		return dxgiFormatR32G32Float, nil
	case "float32x3":
		return dxgiFormatR32G32B32Float, nil
	default:
		return 0, fmt.Errorf("d3d12: unsupported vertex format %q", format)
	}
}

func buildInputLayout(layouts []hal.VertexBufferLayout) ([]d3d12InputElementDesc, [][]byte, error) {
	var elems []d3d12InputElementDesc
	var keepNames [][]byte
	for slot, layout := range layouts {
		for _, attr := range layout.Attributes {
			dxgi, err := vertexFormatToDXGI(attr.Format)
			if err != nil {
				return nil, nil, err
			}
			name := append([]byte("ATTRIBUTE"), 0)
			keepNames = append(keepNames, name)
			class := uint32(d3d12InputClassificationPerVertexData)
			step := uint32(0)
			if layout.StepMode == "instance" {
				class = uint32(d3d12InputClassificationPerInstanceData)
				step = 1
			}
			elems = append(elems, d3d12InputElementDesc{
				SemanticName:         uintptr(unsafe.Pointer(&name[0])),
				SemanticIndex:        attr.ShaderLocation,
				Format:               dxgi,
				InputSlot:            uint32(slot),
				AlignedByteOffset:    uint32(attr.Offset),
				InputSlotClass:       class,
				InstanceDataStepRate: step,
			})
		}
	}
	return elems, keepNames, nil
}
