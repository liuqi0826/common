package webgpu

import (
	"context"

	"github.com/liuqi0826/common/gpu/internal/backend"
)

// CreateInstance 创建平台默认的 WebGPU Instance。
func CreateInstance(desc *InstanceDescriptor) (Instance, error) {
	b, err := backend.Create(descToBackend(desc))
	if err != nil {
		return nil, err
	}
	return &instance{b: b}, nil
}

func descToBackend(desc *InstanceDescriptor) *backend.InstanceConfig {
	cfg := &backend.InstanceConfig{}
	if desc == nil {
		return cfg
	}
	for _, b := range desc.Backends {
		cfg.Backends = append(cfg.Backends, string(b))
	}
	return cfg
}

type instance struct {
	b backend.Instance
}

func (this *instance) RequestAdapter(ctx context.Context, opts *RequestAdapterOptions) (Adapter, error) {
	bo := &backend.RequestAdapterOptions{}
	if opts != nil {
		bo.PowerPreference = string(opts.PowerPreference)
		bo.ForceFallbackAdapter = opts.ForceFallbackAdapter
		if opts.CompatibleSurface != nil {
			if s, ok := opts.CompatibleSurface.(*surface); ok {
				bo.CompatibleSurface = s.b
			}
		}
	}
	a, err := this.b.RequestAdapter(ctx, bo)
	if err != nil {
		return nil, err
	}
	return &adapter{b: a}, nil
}

func (this *instance) CreateSurface(desc *SurfaceDescriptor) (Surface, error) {
	if desc == nil {
		return nil, ErrValidation
	}
	bd := &backend.SurfaceDescriptor{
		Label: desc.Label,
		Handle: backend.SurfaceHandle{
			HWND:       desc.Handle.HWND,
			Display:    desc.Handle.Display,
			Window:     desc.Handle.Window,
			NSWindow:   desc.Handle.NSWindow,
			MetalLayer: desc.Handle.MetalLayer,
			CanvasID:   desc.Handle.CanvasID,
		},
	}
	s, err := this.b.CreateSurface(bd)
	if err != nil {
		return nil, err
	}
	return &surface{b: s}, nil
}

func (this *instance) HasWGSLLanguageFeature(feature string) bool {
	return this.b.HasWGSLLanguageFeature(feature)
}

func (this *instance) WGSLLanguageFeatures() []string {
	return this.b.WGSLLanguageFeatures()
}
