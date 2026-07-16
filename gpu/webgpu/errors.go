package webgpu

import "errors"

var (
	ErrNotImplemented     = errors.New("webgpu: not implemented")
	ErrInvalidOperation   = errors.New("webgpu: invalid operation")
	ErrValidation         = errors.New("webgpu: validation error")
	ErrOutOfMemory        = errors.New("webgpu: out of memory")
	ErrInternal           = errors.New("webgpu: internal error")
	ErrDeviceLost         = errors.New("webgpu: device lost")
	ErrOperationError     = errors.New("webgpu: operation error")
	ErrSurfaceUnavailable = errors.New("webgpu: surface unavailable")
)

// ErrorType 对应 GPUErrorFilter / 错误种类。
type ErrorType uint32

const (
	ErrorTypeValidation ErrorType = iota
	ErrorTypeOutOfMemory
	ErrorTypeInternal
	ErrorTypeUnknown
)

// Error 为带类型与消息的 WebGPU 风格错误。
type Error struct {
	Type    ErrorType
	Message string
}

func (this *Error) Error() string {
	if this == nil {
		return "<nil>"
	}
	return this.Message
}
