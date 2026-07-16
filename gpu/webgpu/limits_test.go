package webgpu

import (
	"context"
	"testing"
	"time"
)

func TestNegotiateDeviceLimitsNilRequired(t *testing.T) {
	supported := DefaultLimits()
	supported.MaxBindGroups = 8
	got, err := NegotiateDeviceLimits(supported, nil)
	if err != nil {
		t.Fatal(err)
	}
	def := DefaultLimits()
	if got.MaxBindGroups != def.MaxBindGroups {
		t.Fatalf("nil required should keep default MaxBindGroups=%d, got %d", def.MaxBindGroups, got.MaxBindGroups)
	}
	if got.MaxTextureDimension2D != def.MaxTextureDimension2D {
		t.Fatalf("nil required MaxTextureDimension2D=%d, got %d", def.MaxTextureDimension2D, got.MaxTextureDimension2D)
	}
}

func TestNegotiateDeviceLimitsAcceptsWithinAdapter(t *testing.T) {
	supported := DefaultLimits()
	supported.MaxBindGroups = 4
	req := &Limits{MaxBindGroups: 4}
	got, err := NegotiateDeviceLimits(supported, req)
	if err != nil {
		t.Fatal(err)
	}
	if got.MaxBindGroups != 4 {
		t.Fatalf("MaxBindGroups=%d, want 4", got.MaxBindGroups)
	}
}

func TestNegotiateDeviceLimitsRejectsOverAdapter(t *testing.T) {
	supported := DefaultLimits()
	supported.MaxBindGroups = 4
	req := &Limits{MaxBindGroups: 99999}
	_, err := NegotiateDeviceLimits(supported, req)
	if err == nil {
		t.Fatal("expected error for MaxBindGroups > adapter")
	}
}

func TestNegotiateDeviceLimitsAlignmentMinimum(t *testing.T) {
	supported := DefaultLimits()
	supported.MinUniformBufferOffsetAlignment = 256
	req := &Limits{MinUniformBufferOffsetAlignment: 128}
	_, err := NegotiateDeviceLimits(supported, req)
	if err == nil {
		t.Fatal("expected error for alignment < adapter minimum")
	}
	req2 := &Limits{MinUniformBufferOffsetAlignment: 512}
	got, err := NegotiateDeviceLimits(supported, req2)
	if err != nil {
		t.Fatal(err)
	}
	if got.MinUniformBufferOffsetAlignment != 512 {
		t.Fatalf("alignment=%d, want 512", got.MinUniformBufferOffsetAlignment)
	}
}

func TestLimitsNegotiationRequestDevice(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	dev, err := adapter.RequestDevice(ctx, &DeviceDescriptor{Label: "n12-limits"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()
	def := DefaultLimits()
	if got := dev.Limits().MaxTextureDimension2D; got != def.MaxTextureDimension2D {
		t.Fatalf("nil RequiredLimits MaxTextureDimension2D=%d, want default %d", got, def.MaxTextureDimension2D)
	}

	ok, err := adapter.RequestDevice(ctx, &DeviceDescriptor{
		Label:          "n12-ok",
		RequiredLimits: &Limits{MaxBindGroups: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ok.Destroy()
	if ok.Limits().MaxBindGroups != 4 {
		t.Fatalf("MaxBindGroups=%d, want 4", ok.Limits().MaxBindGroups)
	}

	_, err = adapter.RequestDevice(ctx, &DeviceDescriptor{
		RequiredLimits: &Limits{MaxBindGroups: 99999},
	})
	if err == nil {
		t.Fatal("expected RequestDevice to fail on oversized RequiredLimits")
	}
}
