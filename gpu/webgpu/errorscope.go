package webgpu

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type errorScope struct {
	filter ErrorType
	err    *Error // 仅保留首次捕获的错误
}

func (this *device) PushErrorScope(filter ErrorType) {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.scopes = append(this.scopes, errorScope{filter: filter})
}

func (this *device) PopErrorScope(ctx context.Context) (*Error, error) {
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	if len(this.scopes) == 0 {
		return nil, ErrOperationError
	}
	top := this.scopes[len(this.scopes)-1]
	this.scopes = this.scopes[:len(this.scopes)-1]
	return top.err, nil
}

func (this *device) SetUncapturedErrorCallback(fn func(*Error)) {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.onError = fn
}

// reportError 写入最内层匹配的 scope，或触发未捕获错误回调。
func (this *device) reportError(typ ErrorType, message string) {
	if message == "" {
		message = typ.String()
	}
	e := &Error{Type: typ, Message: message}
	this.mu.Lock()
	for i := len(this.scopes) - 1; i >= 0; i-- {
		if this.scopes[i].filter != typ {
			continue
		}
		if this.scopes[i].err == nil {
			this.scopes[i].err = e
		}
		this.mu.Unlock()
		return
	}
	cb := this.onError
	this.mu.Unlock()
	if cb != nil {
		cb(e)
	}
}

func (this *device) wrapErr(err error) error {
	if err == nil {
		return nil
	}
	typ, msg := classifyError(err)
	this.reportError(typ, msg)
	return err
}

func (this *device) validationError(msg string) error {
	this.reportError(ErrorTypeValidation, msg)
	return fmt.Errorf("%w: %s", ErrValidation, msg)
}

func classifyError(err error) (ErrorType, string) {
	msg := err.Error()
	switch {
	case errors.Is(err, ErrValidation):
		return ErrorTypeValidation, msg
	case errors.Is(err, ErrOutOfMemory):
		return ErrorTypeOutOfMemory, msg
	case errors.Is(err, ErrInternal), errors.Is(err, ErrNotImplemented):
		return ErrorTypeInternal, msg
	}
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "out of memory"), strings.Contains(low, "oom"):
		return ErrorTypeOutOfMemory, msg
	case strings.Contains(low, "valid"), strings.Contains(low, "nil descriptor"), strings.Contains(low, "out of range"):
		return ErrorTypeValidation, msg
	default:
		return ErrorTypeInternal, msg
	}
}

// String 返回 WebGPU GPUErrorFilter / 错误种类名称。
func (this ErrorType) String() string {
	switch this {
	case ErrorTypeValidation:
		return "validation"
	case ErrorTypeOutOfMemory:
		return "out-of-memory"
	case ErrorTypeInternal:
		return "internal"
	default:
		return "unknown"
	}
}
