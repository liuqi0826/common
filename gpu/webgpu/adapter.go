package webgpu

import (
	"context"
	"fmt"

	"github.com/liuqi0826/common/gpu/internal/backend"
)

type adapter struct {
	b backend.Adapter
}

func (this *adapter) RequestDevice(ctx context.Context, desc *DeviceDescriptor) (Device, error) {
	supported := this.Limits()
	var required *Limits
	if desc != nil {
		required = desc.RequiredLimits
	}
	negotiated, err := NegotiateDeviceLimits(supported, required)
	if err != nil {
		return nil, err
	}
	available := this.Features()
	var enabled []FeatureName
	if desc != nil {
		for _, f := range desc.RequiredFeatures {
			ok := false
			for _, x := range available {
				if x == f {
					ok = true
					break
				}
			}
			if !ok {
				return nil, fmt.Errorf("%w: required feature %q not supported", ErrValidation, f)
			}
			enabled = append(enabled, f)
		}
	}
	bd := &backend.DeviceDescriptor{}
	if desc != nil {
		bd.Label = desc.Label
		for _, f := range desc.RequiredFeatures {
			bd.RequiredFeatures = append(bd.RequiredFeatures, string(f))
		}
	}
	d, err := this.b.RequestDevice(ctx, bd)
	if err != nil {
		return nil, err
	}
	dev := newDevice(d)
	dev.limits = negotiated
	dev.features = enabled
	return dev, nil
}

func (this *adapter) Features() []FeatureName {
	fs := this.b.Features()
	out := make([]FeatureName, len(fs))
	for i, f := range fs {
		out[i] = FeatureName(f)
	}
	return out
}

func (this *adapter) HasFeature(f FeatureName) bool {
	for _, x := range this.Features() {
		if x == f {
			return true
		}
	}
	return false
}

func (this *adapter) Limits() Limits {
	l := this.b.Limits()
	out := DefaultLimits()
	if l.MaxTextureDimension2D != 0 {
		out.MaxTextureDimension2D = l.MaxTextureDimension2D
	}
	if l.MaxBufferSize != 0 {
		out.MaxBufferSize = l.MaxBufferSize
	}
	if l.MaxBindGroups != 0 {
		out.MaxBindGroups = l.MaxBindGroups
	}
	if l.MaxColorAttachments != 0 {
		out.MaxColorAttachments = l.MaxColorAttachments
	}
	return out
}

func (this *adapter) Info() AdapterInfo {
	info := this.b.Info()
	return AdapterInfo{
		Vendor:       info.Vendor,
		Architecture: info.Architecture,
		Device:       info.Device,
		Description:  info.Description,
		BackendType:  BackendType(info.BackendType),
	}
}

func (this *adapter) IsFallbackAdapter() bool {
	return this.b.IsFallbackAdapter()
}

type surface struct {
	b backend.Surface
}

func (this *surface) Configure(config *SurfaceConfiguration) error {
	if config == nil || config.Device == nil {
		return ErrValidation
	}
	d, ok := config.Device.(*device)
	if !ok {
		return ErrValidation
	}
	usage := uint32(config.Usage)
	if usage == 0 {
		usage = uint32(TextureUsageRenderAttachment)
	}
	w, h := config.Width, config.Height
	if w == 0 {
		w = 1
	}
	if h == 0 {
		h = 1
	}
	format := string(config.Format)
	if format == "" {
		format = string(TextureFormatBGRA8Unorm)
	}
	return this.b.Configure(d.b, format, w, h, usage)
}

func (this *surface) Unconfigure() {
	this.b.Unconfigure()
}

func (this *surface) GetCurrentTexture() (SurfaceTexture, error) {
	tex, status, err := this.b.GetCurrentTexture()
	if err != nil {
		return SurfaceTexture{}, err
	}
	return SurfaceTexture{
		Texture: &texture{b: tex},
		Status:  SurfaceGetCurrentTextureStatus(status),
	}, nil
}

func (this *surface) GetCapabilities(adapter Adapter) SurfaceCapabilities {
	c := this.b.Capabilities()
	out := SurfaceCapabilities{Usages: TextureUsageRenderAttachment | TextureUsageCopySrc}
	for _, f := range c.Formats {
		out.Formats = append(out.Formats, TextureFormat(f))
	}
	for _, p := range c.PresentModes {
		out.PresentModes = append(out.PresentModes, PresentMode(p))
	}
	for _, a := range c.AlphaModes {
		out.AlphaModes = append(out.AlphaModes, CompositeAlphaMode(a))
	}
	if len(out.Formats) == 0 {
		out.Formats = []TextureFormat{TextureFormatBGRA8Unorm}
	}
	if len(out.PresentModes) == 0 {
		out.PresentModes = []PresentMode{PresentModeFifo}
	}
	return out
}

func (this *surface) Present() error {
	return this.b.Present()
}
