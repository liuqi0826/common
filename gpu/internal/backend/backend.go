// Package backend 选择平台 GPU 后端。
package backend

import "github.com/liuqi0826/common/gpu/internal/hal"

// 重新导出 HAL 类型，使 webgpu 只需依赖单一包。
type (
	InstanceConfig           = hal.InstanceConfig
	RequestAdapterOptions    = hal.RequestAdapterOptions
	SurfaceDescriptor        = hal.SurfaceDescriptor
	SurfaceHandle            = hal.SurfaceHandle
	Instance                 = hal.Instance
	Adapter                  = hal.Adapter
	DeviceDescriptor         = hal.DeviceDescriptor
	Limits                   = hal.Limits
	AdapterInfo              = hal.AdapterInfo
	Device                   = hal.Device
	Queue                    = hal.Queue
	Buffer                   = hal.Buffer
	Texture                  = hal.Texture
	TextureView              = hal.TextureView
	ShaderModule             = hal.ShaderModule
	RenderPipeline           = hal.RenderPipeline
	CommandEncoder           = hal.CommandEncoder
	RenderPassEncoder        = hal.RenderPassEncoder
	CommandBuffer            = hal.CommandBuffer
	RenderPipelineDescriptor = hal.RenderPipelineDescriptor
	StencilFaceState         = hal.StencilFaceState
	VertexBufferLayout       = hal.VertexBufferLayout
	VertexAttribute          = hal.VertexAttribute
	BindGroupLayout          = hal.BindGroupLayout
	PipelineLayout           = hal.PipelineLayout
	BindGroup                = hal.BindGroup
	BindGroupLayoutEntry     = hal.BindGroupLayoutEntry
	BindGroupEntry           = hal.BindGroupEntry
	Sampler                  = hal.Sampler
	SamplerDescriptor        = hal.SamplerDescriptor
	BlendState               = hal.BlendState
	BlendComponent           = hal.BlendComponent
	ComputePipeline          = hal.ComputePipeline
	ComputePassEncoder       = hal.ComputePassEncoder
	QuerySet                 = hal.QuerySet
	Surface                  = hal.Surface
	SurfaceCapabilities      = hal.SurfaceCapabilities
)
