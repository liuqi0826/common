//go:build windows

package d3d12

import "unsafe"

const (
	d3dFeatureLevel11_0 = 0xb000
	d3dFeatureLevel11_1 = 0xb100
	d3dFeatureLevel12_0 = 0xc000
	d3dFeatureLevel12_1 = 0xc100
	d3dFeatureLevel12_2 = 0xd000

	dxgiFormatB8G8R8A8Unorm = 87
	dxgiFormatR8G8B8A8Unorm = 28

	dxgiUsageRenderTargetOutput = 0x20
	dxgiSwapEffectFlipDiscard   = 4
	dxgiScalingStretch          = 0
	dxgiAlphaModeUnspecified    = 0
	dxgiMwaNoAltEnter           = 0x1

	d3d12CommandListTypeDirect = 0

	// 描述符堆类型，对应 D3D12_DESCRIPTOR_HEAP_TYPE（d3d12.h）
	d3d12DescriptorHeapTypeCBVSRVUAV = 0
	d3d12DescriptorHeapTypeSampler   = 1
	d3d12DescriptorHeapTypeRTV       = 2
	d3d12DescriptorHeapTypeDSV       = 3

	d3d12ResourceStatePresent         = 0
	d3d12ResourceStateRenderTarget    = 4
	d3d12ResourceStateDepthWrite      = 0x10
	d3d12ResourceStateUnorderedAccess = 8
	d3d12ResourceStateNonPixelShader  = 0x40
	d3d12ResourceStatePixelShader     = 0x80
	d3d12ResourceStateCopyDest        = 0x400
	d3d12ResourceStateCopySource      = 0x800
	d3d12ResourceStateResolveDest     = 0x1000
	d3d12ResourceStateResolveSource   = 0x2000
	d3d12ResourceStateCommon          = 0

	d3d12ResourceStateShaderResource = d3d12ResourceStateNonPixelShader | d3d12ResourceStatePixelShader

	d3d12DescriptorHeapFlagNone          = 0
	d3d12DescriptorHeapFlagShaderVisible = 0x1

	d3d12TextureCopyTypeSubresourceIndex = 0
	d3d12TextureCopyTypePlacedFootprint  = 1

	d3d12TextureDataPitchAlignment = 256

	// webgpu TextureUsage 位
	texUsageCopySrc          = 0x01
	texUsageCopyDst          = 0x02
	texUsageTextureBinding   = 0x04
	texUsageStorageBinding   = 0x08
	texUsageRenderAttachment = 0x10

	d3d12FilterMinMagMipPoint         = 0
	d3d12FilterMinMagMipLinear        = 0x15
	d3d12FilterMinMagLinearMipPoint   = 0x14
	d3d12TextureAddressModeWrap       = 1
	d3d12TextureAddressModeMirror     = 2
	d3d12TextureAddressModeClamp      = 3
	d3d12TextureAddressModeBorder     = 4

	d3d12RootParameterTypeDescriptorTable = 0
	d3d12RootParameterTypeCBV             = 2

	d3d12DescriptorRangeTypeSRV     = 0
	d3d12DescriptorRangeTypeUAV     = 1
	d3d12DescriptorRangeTypeCBV     = 2
	d3d12DescriptorRangeTypeSampler = 3
	d3d12DescriptorRangeOffsetAppend = 0xffffffff

	d3d12CullModeNone  = 1
	d3d12CullModeFront = 2
	d3d12CullModeBack  = 3

	d3d12BlendZero            = 1
	d3d12BlendOne             = 2
	d3d12BlendSrcColor        = 3
	d3d12BlendInvSrcColor     = 4
	d3d12BlendSrcAlpha        = 5
	d3d12BlendInvSrcAlpha     = 6
	d3d12BlendDestAlpha       = 7
	d3d12BlendInvDestAlpha    = 8
	d3d12BlendDestColor       = 9
	d3d12BlendInvDestColor    = 10
	d3d12BlendSrcAlphaSat     = 11
	d3d12BlendBlendFactor     = 14
	d3d12BlendInvBlendFactor  = 15
	d3d12BlendOpAdd           = 1
	d3d12BlendOpSubtract      = 2
	d3d12BlendOpRevSubtract   = 3
	d3d12BlendOpMin           = 4
	d3d12BlendOpMax           = 5
	d3d12LogicOpNoop          = 4
	d3d12ColorWriteEnableAll  = 0xf

	d3d12ResourceFlagNone                 = 0
	d3d12ResourceFlagAllowUnorderedAccess = 0x8
	d3d12ResourceFlagAllowDepthStencil    = 0x2
	d3d12ResourceFlagAllowRenderTarget    = 0x1

	d3d12ResourceDimensionTexture2D = 3

	dxgiFormatD32Float       = 40
	dxgiFormatD24UnormS8Uint = 45

	d3d12StencilOpKeep    = 1
	d3d12StencilOpZero    = 2
	d3d12StencilOpReplace = 3
	d3d12StencilOpIncrSat = 4
	d3d12StencilOpDecrSat = 5
	d3d12StencilOpInvert  = 6
	d3d12StencilOpIncr    = 7
	d3d12StencilOpDecr    = 8

	d3d12ComparisonNever        = 1
	d3d12ComparisonLess         = 2
	d3d12ComparisonEqual        = 3
	d3d12ComparisonLessEqual    = 4
	d3d12ComparisonGreater      = 5
	d3d12ComparisonNotEqual     = 6
	d3d12ComparisonGreaterEqual = 7
	d3d12ComparisonAlways       = 8

	d3d12DepthWriteMaskZero = 0
	d3d12DepthWriteMaskAll  = 1

	d3d12ClearFlagDepth   = 0x1
	d3d12ClearFlagStencil = 0x2

	d3d12HeapTypeDefault  = 1
	d3d12HeapTypeUpload   = 2
	d3d12HeapTypeReadback = 3

	d3d12ResourceBarrierTypeTransition  = 0
	d3d12ResourceBarrierFlagNone        = 0
	d3d12ResourceBarrierAllSubresources = 0xffffffff

	d3d12FenceFlagNone = 0

	d3d12QueryHeapTypeOcclusion = 0
	d3d12QueryHeapTypeTimestamp = 1
	d3d12QueryTypeOcclusion     = 0
	d3d12QueryTypeTimestamp     = 2

	bufferCount = 2
)

type d3d12GPUDescriptorHandle struct {
	Ptr uint64
}

type d3d12Box struct {
	Left   uint32
	Top    uint32
	Front  uint32
	Right  uint32
	Bottom uint32
	Back   uint32
}

// d3d12SubresourceFootprint 与 D3D12_SUBRESOURCE_FOOTPRINT 布局一致。
type d3d12SubresourceFootprint struct {
	Format   uint32
	Width    uint32
	Height   uint32
	Depth    uint32
	RowPitch uint32
}

// d3d12PlacedSubresourceFootprint 与 D3D12_PLACED_SUBRESOURCE_FOOTPRINT 布局一致。
type d3d12PlacedSubresourceFootprint struct {
	Offset    uint64
	Footprint d3d12SubresourceFootprint
}

// d3d12TextureCopyLocation 与 MSVC x64 的 D3D12_TEXTURE_COPY_LOCATION 布局一致。
type d3d12TextureCopyLocation struct {
	PResource       unsafe.Pointer
	Type            uint32
	_               uint32
	PlacedFootprint d3d12PlacedSubresourceFootprint
}

type d3d12SamplerDesc struct {
	Filter         uint32
	AddressU       uint32
	AddressV       uint32
	AddressW       uint32
	MipLODBias     float32
	MaxAnisotropy  uint32
	ComparisonFunc uint32
	BorderColor    [4]float32
	MinLOD         float32
	MaxLOD         float32
}

type d3d12DescriptorRange struct {
	RangeType                         uint32
	NumDescriptors                    uint32
	BaseShaderRegister                uint32
	RegisterSpace                     uint32
	OffsetInDescriptorsFromTableStart uint32
}

type d3d12QueryHeapDesc struct {
	Type     uint32
	Count    uint32
	NodeMask uint32
}

type d3d12Viewport struct {
	TopLeftX float32
	TopLeftY float32
	Width    float32
	Height   float32
	MinDepth float32
	MaxDepth float32
}

type d3d12Rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type dxgiSampleDesc struct {
	Count   uint32
	Quality uint32
}

type dxgiSwapChainDesc1 struct {
	Width       uint32
	Height      uint32
	Format      uint32
	Stereo      int32
	SampleDesc  dxgiSampleDesc
	BufferUsage uint32
	BufferCount uint32
	Scaling     uint32
	SwapEffect  uint32
	AlphaMode   uint32
	Flags       uint32
}

type d3d12CommandQueueDesc struct {
	Type     int32
	Priority int32
	Flags    uint32
	NodeMask uint32
}

type d3d12DescriptorHeapDesc struct {
	Type           int32
	NumDescriptors uint32
	Flags          uint32
	NodeMask       uint32
}

type d3d12CPUDescriptorHandle struct {
	Ptr uintptr
}

// d3d12ResourceBarrier 与 MSVC x64 的 D3D12_RESOURCE_BARRIER 布局一致（32 字节）。
type d3d12ResourceBarrier struct {
	Type        int32
	Flags       int32
	PResource   unsafe.Pointer
	Subresource uint32
	StateBefore uint32
	StateAfter  uint32
	_           uint32
}

type luid struct {
	LowPart  uint32
	HighPart int32
}

type dxgiAdapterDesc1 struct {
	Description           [128]uint16
	VendorId              uint32
	DeviceId              uint32
	SubSysId              uint32
	Revision              uint32
	DedicatedVideoMemory  uintptr
	DedicatedSystemMemory uintptr
	SharedSystemMemory    uintptr
	AdapterLuid           luid
	Flags                 uint32
}
