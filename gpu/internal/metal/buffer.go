//go:build darwin

package metal

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	mtlResourceStorageModeShared   = 0
	mtlVertexFormatFloat2          = 29
	mtlVertexStepFunctionPerVertex = 1
)

func (this *Device) CreateBuffer(size uint64, usage uint32, mapped bool) (hal.Buffer, error) {
	_ = usage
	_ = mapped
	if this == nil || this.mtlDevice == 0 || this.inst == nil {
		return nil, fmt.Errorf("metal: nil device")
	}
	if size == 0 {
		size = 1
	}
	i := this.inst
	buf := i.msg(this.mtlDevice, i.selNewBufferWithLength, uintptr(size), mtlResourceStorageModeShared)
	if buf == 0 {
		return nil, fmt.Errorf("metal: newBufferWithLength failed")
	}
	return &Buffer{size: size, mtlBuffer: buf, dev: this}, nil
}

func (this *Queue) WriteBuffer(buffer hal.Buffer, offset uint64, data []byte) error {
	if this == nil || this.dev == nil || this.dev.inst == nil {
		return fmt.Errorf("metal: nil queue")
	}
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.mtlBuffer == 0 {
		return fmt.Errorf("metal: invalid buffer")
	}
	if len(data) == 0 {
		return nil
	}
	if offset+uint64(len(data)) > buf.size {
		return fmt.Errorf("metal: WriteBuffer out of range")
	}
	contents := this.dev.inst.msg(buf.mtlBuffer, this.dev.inst.selContents)
	if contents == 0 {
		return fmt.Errorf("metal: buffer contents nil")
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(contents+uintptr(offset))), len(data))
	copy(dst, data)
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
	return fmt.Errorf("metal: WriteTexture not implemented")
}

type Buffer struct {
	size      uint64
	mtlBuffer uintptr
	dev       *Device
}

func (this *Buffer) Size() uint64 { return this.size }
func (this *Buffer) Destroy() {
	if this == nil || this.dev == nil || this.dev.inst == nil {
		return
	}
	if this.mtlBuffer != 0 {
		this.dev.inst.msg(this.mtlBuffer, this.dev.inst.selRelease)
		this.mtlBuffer = 0
	}
}
func (this *Buffer) Map(offset, size uint64) ([]byte, error) {
	if this == nil || this.dev == nil || this.dev.inst == nil || this.mtlBuffer == 0 {
		return nil, fmt.Errorf("metal: invalid buffer")
	}
	if size == 0 {
		if offset >= this.size {
			return nil, fmt.Errorf("metal: Map out of range")
		}
		size = this.size - offset
	}
	if offset+size > this.size {
		return nil, fmt.Errorf("metal: Map out of range")
	}
	contents := this.dev.inst.msg(this.mtlBuffer, this.dev.inst.selContents)
	if contents == 0 {
		return nil, fmt.Errorf("metal: buffer contents nil")
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(contents+uintptr(offset))), int(size)), nil
}
func (this *Buffer) Unmap() {}
