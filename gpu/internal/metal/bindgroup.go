//go:build darwin

package metal

import (
	"fmt"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

type bindGroupLayout struct {
	entries []hal.BindGroupLayoutEntry
}

type pipelineLayout struct {
	groups []hal.BindGroupLayout
}

type bindGroup struct {
	buffer *Buffer
	offset uint64
	size   uint64
	index  uint32 // Metal [[buffer(N)]] / setFragmentBuffer 索引
}

func (this *Device) CreateBindGroupLayout(entries []hal.BindGroupLayoutEntry) (hal.BindGroupLayout, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("metal: BindGroupLayout needs entries")
	}
	for _, e := range entries {
		switch e.BufferType {
		case "", "uniform", "storage":
			// 空类型 / uniform / storage 均允许
		default:
			return nil, fmt.Errorf("metal: unsupported buffer binding type %q", e.BufferType)
		}
	}
	return &bindGroupLayout{entries: append([]hal.BindGroupLayoutEntry(nil), entries...)}, nil
}

func (this *Device) CreatePipelineLayout(layouts []hal.BindGroupLayout) (hal.PipelineLayout, error) {
	return &pipelineLayout{groups: append([]hal.BindGroupLayout(nil), layouts...)}, nil
}

func (this *Device) CreateBindGroup(layout hal.BindGroupLayout, entries []hal.BindGroupEntry) (hal.BindGroup, error) {
	_ = layout
	if len(entries) == 0 {
		return nil, fmt.Errorf("metal: BindGroup needs at least one entry")
	}
	e := entries[0]
	buf, ok := e.Buffer.(*Buffer)
	if !ok || buf == nil || buf.mtlBuffer == 0 {
		return nil, fmt.Errorf("metal: BindGroup entry needs buffer")
	}
	size := e.Size
	if size == 0 {
		if e.Offset >= buf.size {
			return nil, fmt.Errorf("metal: BindGroup offset out of range")
		}
		size = buf.size - e.Offset
	}
	return &bindGroup{buffer: buf, offset: e.Offset, size: size, index: e.Binding}, nil
}

func (this *Device) CreateSampler(desc *hal.SamplerDescriptor) (hal.Sampler, error) {
	_ = desc
	return nil, fmt.Errorf("metal: CreateSampler not implemented")
}
