package webgpu

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func testDevice(t *testing.T) Device {
	t.Helper()
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &DeviceDescriptor{Label: "errorscope"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dev.Destroy)
	return dev
}

func TestErrorScopePopEmpty(t *testing.T) {
	dev := testDevice(t)
	_, err := dev.PopErrorScope(context.Background())
	if !errors.Is(err, ErrOperationError) {
		t.Fatalf("empty pop: %v, want ErrOperationError", err)
	}
}

func TestErrorScopeCapturesValidation(t *testing.T) {
	dev := testDevice(t)
	dev.PushErrorScope(ErrorTypeValidation)
	_, err := dev.CreateBuffer(nil)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("CreateBuffer(nil): %v", err)
	}
	got, err := dev.PopErrorScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected captured validation error")
	}
	if got.Type != ErrorTypeValidation {
		t.Fatalf("type=%v, want validation", got.Type)
	}
	if got.Message == "" {
		t.Fatal("empty message")
	}
}

func TestErrorScopeNoError(t *testing.T) {
	dev := testDevice(t)
	dev.PushErrorScope(ErrorTypeValidation)
	buf, err := dev.CreateBuffer(&BufferDescriptor{Size: 16, Usage: BufferUsageCopyDst})
	if err != nil {
		t.Fatal(err)
	}
	buf.Destroy()
	got, err := dev.PopErrorScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("expected nil, got %#v", got)
	}
}

func TestErrorScopeFirstErrorWins(t *testing.T) {
	dev := testDevice(t)
	dev.PushErrorScope(ErrorTypeValidation)
	_, _ = dev.CreateBuffer(nil)
	_, _ = dev.CreateShaderModule(nil)
	got, err := dev.PopErrorScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Type != ErrorTypeValidation {
		t.Fatalf("got %#v", got)
	}
	if got.Message != "CreateBuffer: nil descriptor" {
		t.Fatalf("message=%q, want first CreateBuffer error", got.Message)
	}
}

func TestErrorScopeFilterSkipsOtherTypes(t *testing.T) {
	dev := testDevice(t)
	dev.PushErrorScope(ErrorTypeOutOfMemory)
	_, _ = dev.CreateBuffer(nil) // 校验错误 — 不应被 OOM scope 捕获
	got, err := dev.PopErrorScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("OOM scope should not capture validation, got %#v", got)
	}
}

func TestErrorScopeNestedFilters(t *testing.T) {
	dev := testDevice(t)
	dev.PushErrorScope(ErrorTypeValidation)
	dev.PushErrorScope(ErrorTypeOutOfMemory)
	_, _ = dev.CreateBuffer(nil)
	oom, err := dev.PopErrorScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if oom != nil {
		t.Fatalf("inner OOM scope: %#v", oom)
	}
	val, err := dev.PopErrorScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if val == nil || val.Type != ErrorTypeValidation {
		t.Fatalf("outer validation: %#v", val)
	}
}

func TestErrorScopeUncapturedCallback(t *testing.T) {
	dev := testDevice(t)
	var n atomic.Int32
	dev.SetUncapturedErrorCallback(func(e *Error) {
		if e != nil && e.Type == ErrorTypeValidation {
			n.Add(1)
		}
	})
	_, _ = dev.CreateBuffer(nil)
	if n.Load() != 1 {
		t.Fatalf("uncaptured callback count=%d, want 1", n.Load())
	}

	// 已捕获的错误不得触发未捕获回调。
	dev.PushErrorScope(ErrorTypeValidation)
	_, _ = dev.CreateBuffer(nil)
	_, _ = dev.PopErrorScope(context.Background())
	if n.Load() != 1 {
		t.Fatalf("after scoped error count=%d, want still 1", n.Load())
	}
}

func TestErrorTypeString(t *testing.T) {
	if ErrorTypeValidation.String() != "validation" {
		t.Fatal(ErrorTypeValidation.String())
	}
	if ErrorTypeOutOfMemory.String() != "out-of-memory" {
		t.Fatal(ErrorTypeOutOfMemory.String())
	}
	if ErrorTypeInternal.String() != "internal" {
		t.Fatal(ErrorTypeInternal.String())
	}
}
