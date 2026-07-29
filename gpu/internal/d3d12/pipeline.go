//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	d3dRootSignatureVersion1 = 0x1

	d3d12RootSignatureFlagAllowInputAssemblerInputLayout = 0x1
	d3d12RootSignatureFlagNone                           = 0

	d3d12FillModeSolid = 3

	d3d12PrimitiveTopologyTypeTriangle = 3

	// 图元拓扑，对应 D3D_PRIMITIVE_TOPOLOGY（d3dcommon.h），供 IASetPrimitiveTopology 使用
	d3dPrimitiveTopologyTriangleList = 4

	triangleHLSL = `
struct PSInput {
  float4 pos : SV_POSITION;
  float4 color : COLOR;
};

PSInput VSMain(uint vid : SV_VertexID) {
  float2 positions[3] = {
    float2( 0.0f,  0.5f),
    float2(-0.5f, -0.5f),
    float2( 0.5f, -0.5f)
  };
  float4 colors[3] = {
    float4(1.0f, 0.0f, 0.0f, 1.0f),
    float4(0.0f, 1.0f, 0.0f, 1.0f),
    float4(0.0f, 0.0f, 1.0f, 1.0f)
  };
  PSInput o;
  o.pos = float4(positions[vid], 0.0f, 1.0f);
  o.color = colors[vid];
  return o;
}

float4 PSMain(PSInput i) : SV_TARGET {
  return i.color;
}
`
)

type d3d12RootSignatureDesc struct {
	NumParameters     uint32
	PParameters       unsafe.Pointer
	NumStaticSamplers uint32
	PStaticSamplers   unsafe.Pointer
	Flags             uint32
}

type d3d12ShaderBytecode struct {
	PShaderBytecode unsafe.Pointer
	BytecodeLength  uintptr
}

type d3d12StreamOutputDesc struct {
	PSODeclaration   unsafe.Pointer
	NumEntries       uint32
	PBufferStrides   unsafe.Pointer
	NumStrides       uint32
	RasterizedStream uint32
}

type d3d12RenderTargetBlendDesc struct {
	BlendEnable           int32
	LogicOpEnable         int32
	SrcBlend              uint32
	DestBlend             uint32
	BlendOp               uint32
	SrcBlendAlpha         uint32
	DestBlendAlpha        uint32
	BlendOpAlpha          uint32
	LogicOp               uint32
	RenderTargetWriteMask uint8
	_                     [3]byte
}

type d3d12BlendDesc struct {
	AlphaToCoverageEnable  int32
	IndependentBlendEnable int32
	RenderTarget           [8]d3d12RenderTargetBlendDesc
}

type d3d12RasterizerDesc struct {
	FillMode              uint32
	CullMode              uint32
	FrontCounterClockwise int32
	DepthBias             int32
	DepthBiasClamp        float32
	SlopeScaledDepthBias  float32
	DepthClipEnable       int32
	MultisampleEnable     int32
	AntialiasedLineEnable int32
	ForcedSampleCount     uint32
	ConservativeRaster    uint32
}

type d3d12DepthStencilOpDesc struct {
	StencilFailOp      uint32
	StencilDepthFailOp uint32
	StencilPassOp      uint32
	StencilFunc        uint32
}

type d3d12DepthStencilDesc struct {
	DepthEnable      int32
	DepthWriteMask   uint32
	DepthFunc        uint32
	StencilEnable    int32
	StencilReadMask  uint8
	StencilWriteMask uint8
	_                [2]byte
	FrontFace        d3d12DepthStencilOpDesc
	BackFace         d3d12DepthStencilOpDesc
}

type d3d12InputLayoutDesc struct {
	PInputElementDescs unsafe.Pointer
	NumElements        uint32
	_                  uint32 // 填充，使后续字段在部分布局上按 8 字节对齐
}

type d3d12CachedPipelineState struct {
	PCachedBlob           unsafe.Pointer
	CachedBlobSizeInBytes uintptr
}

// d3d12GraphicsPipelineStateDesc 与 MSVC x64 的 D3D12_GRAPHICS_PIPELINE_STATE_DESC 布局一致。
type d3d12GraphicsPipelineStateDesc struct {
	PRootSignature        unsafe.Pointer
	VS                    d3d12ShaderBytecode
	PS                    d3d12ShaderBytecode
	DS                    d3d12ShaderBytecode
	HS                    d3d12ShaderBytecode
	GS                    d3d12ShaderBytecode
	StreamOutput          d3d12StreamOutputDesc
	BlendState            d3d12BlendDesc
	SampleMask            uint32
	RasterizerState       d3d12RasterizerDesc
	DepthStencilState     d3d12DepthStencilDesc
	InputLayout           d3d12InputLayoutDesc
	IBStripCutValue       uint32
	PrimitiveTopologyType uint32
	NumRenderTargets      uint32
	RTVFormats            [8]uint32
	DSVFormat             uint32
	SampleDesc            dxgiSampleDesc
	NodeMask              uint32
	CachedPSO             d3d12CachedPipelineState
	Flags                 uint32
}

// Pipeline 持有 root signature + 图形 PSO（W2.1）。
type Pipeline struct {
	rootSig unsafe.Pointer
	pso     unsafe.Pointer
	vsBlob  unsafe.Pointer
	psBlob  unsafe.Pointer
}

func (this *Pipeline) Destroy() {
	if this == nil {
		return
	}
	release(this.pso)
	this.pso = nil
	release(this.rootSig)
	this.rootSig = nil
	release(this.vsBlob)
	this.vsBlob = nil
	release(this.psBlob)
	this.psBlob = nil
}

func defaultBlendDesc() d3d12BlendDesc {
	var b d3d12BlendDesc
	rt := d3d12RenderTargetBlendDesc{
		SrcBlend:              d3d12BlendOne,
		DestBlend:             d3d12BlendZero,
		BlendOp:               d3d12BlendOpAdd,
		SrcBlendAlpha:         d3d12BlendOne,
		DestBlendAlpha:        d3d12BlendZero,
		BlendOpAlpha:          d3d12BlendOpAdd,
		LogicOp:               d3d12LogicOpNoop,
		RenderTargetWriteMask: d3d12ColorWriteEnableAll,
	}
	for i := range b.RenderTarget {
		b.RenderTarget[i] = rt
	}
	return b
}

func defaultRasterizerDesc() d3d12RasterizerDesc {
	return d3d12RasterizerDesc{
		FillMode:        d3d12FillModeSolid,
		CullMode:        d3d12CullModeNone,
		DepthClipEnable: 1,
	}
}

func (this *Device) createEmptyRootSignature() (unsafe.Pointer, error) {
	serialize, err := this.inst.d3d12Lib.Sym("D3D12SerializeRootSignature")
	if err != nil {
		return nil, fmt.Errorf("d3d12: D3D12SerializeRootSignature: %w", err)
	}
	desc := d3d12RootSignatureDesc{
		Flags: d3d12RootSignatureFlagAllowInputAssemblerInputLayout,
	}
	var blob, errBlob unsafe.Pointer
	r, _ := call(serialize,
		uintptr(unsafe.Pointer(&desc)),
		uintptr(d3dRootSignatureVersion1),
		uintptr(unsafe.Pointer(&blob)),
		uintptr(unsafe.Pointer(&errBlob)),
	)
	runtime.KeepAlive(desc)
	if err := hresult(r); err != nil {
		msg := blobErrorText(errBlob)
		release(errBlob)
		if msg != "" {
			return nil, fmt.Errorf("d3d12: SerializeRootSignature: %w: %s", err, msg)
		}
		return nil, fmtErr("SerializeRootSignature", err)
	}
	release(errBlob)

	ptr := blobPointer(blob)
	size := blobSize(blob)
	var rootSig unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateRootSignature)
	r, _ = call(fn,
		uintptr(this.device),
		0, // 节点掩码 nodeMask
		uintptr(ptr),
		size,
		uintptr(unsafe.Pointer(&iidID3D12RootSignature)),
		uintptr(unsafe.Pointer(&rootSig)),
	)
	runtime.KeepAlive(blob)
	release(blob)
	if err := hresult(r); err != nil {
		return nil, fmtErr("CreateRootSignature", err)
	}
	if rootSig == nil {
		return nil, fmt.Errorf("d3d12: CreateRootSignature returned nil")
	}
	return rootSig, nil
}

// CreateTrianglePipeline 创建 W2.1/W2.2 的 SV_VertexID 三角形 PSO（BGRA8 RTV）。
func (this *Device) CreateTrianglePipeline() (*Pipeline, error) {
	return this.createTrianglePipeline(dxgiFormatB8G8R8A8Unorm)
}

// createTrianglePipeline 用遗留硬编码彩色三角形 HLSL 创建 PSO（W2）。
func (this *Device) createTrianglePipeline(rtvFormat uint32) (*Pipeline, error) {
	return this.createPipelineFromHLSL(triangleHLSL, "VSMain", "PSMain", "vs_5_0", "ps_5_0", rtvFormat, nil, false, nil)
}

// createPipelineFromHLSL 用 D3DCompile 编译 HLSL 并构建图形 PSO。
// withCBV 选择参数 0 为 CBV（b0）的 root signature，供 N2 的 uniform 使用。
func (this *Device) createPipelineFromHLSL(source, vsEntry, psEntry, vsProfile, psProfile string, rtvFormat uint32, vertexBuffers []hal.VertexBufferLayout, withCBV bool, pipeDesc *hal.RenderPipelineDescriptor) (*Pipeline, error) {
	if rtvFormat == 0 {
		rtvFormat = dxgiFormatB8G8R8A8Unorm
	}
	if vsProfile == "" {
		vsProfile = "vs_5_0"
	}
	if psProfile == "" {
		psProfile = "ps_5_0"
	}
	vsBlob, err := compileHLSL(source, vsEntry, vsProfile)
	if err != nil {
		return nil, err
	}
	psBlob, err := compileHLSL(source, psEntry, psProfile)
	if err != nil {
		release(vsBlob)
		return nil, err
	}
	var rootSig unsafe.Pointer
	if pipeDesc != nil && pipeDesc.Layout != nil {
		rootSig, err = this.createRootSignatureFromLayout(pipeDesc.Layout, withCBV)
	} else if withCBV {
		rootSig, err = this.createRootSignatureWithCBV()
	} else {
		rootSig, err = this.createEmptyRootSignature()
	}
	if err != nil {
		release(psBlob)
		release(vsBlob)
		return nil, err
	}

	elems, nameKeep, err := buildInputLayout(vertexBuffers)
	if err != nil {
		release(rootSig)
		release(psBlob)
		release(vsBlob)
		return nil, err
	}

	psoDesc := d3d12GraphicsPipelineStateDesc{
		PRootSignature: rootSig,
		VS: d3d12ShaderBytecode{
			PShaderBytecode: blobPointer(vsBlob),
			BytecodeLength:  blobSize(vsBlob),
		},
		PS: d3d12ShaderBytecode{
			PShaderBytecode: blobPointer(psBlob),
			BytecodeLength:  blobSize(psBlob),
		},
		BlendState:            defaultBlendDesc(),
		SampleMask:            0xffffffff,
		RasterizerState:       defaultRasterizerDesc(),
		PrimitiveTopologyType: d3d12PrimitiveTopologyTypeTriangle,
		NumRenderTargets:      1,
		SampleDesc:            dxgiSampleDesc{Count: 1},
	}
	psoDesc.RTVFormats[0] = rtvFormat
	sampleCount := uint32(1)
	sampleMask := uint32(0xffffffff)
	if pipeDesc != nil {
		if pipeDesc.SampleCount > 1 {
			sampleCount = pipeDesc.SampleCount
		}
		if pipeDesc.SampleMask != 0 {
			sampleMask = pipeDesc.SampleMask
		}
		if pipeDesc.Blend != nil {
			psoDesc.BlendState = mapBlendDesc(pipeDesc.Blend)
		}
		rs := psoDesc.RasterizerState
		rs.CullMode = mapCullMode(pipeDesc.CullMode)
		psoDesc.RasterizerState = rs
	}
	psoDesc.SampleDesc = dxgiSampleDesc{Count: sampleCount}
	psoDesc.SampleMask = sampleMask
	if sampleCount > 1 {
		rs := psoDesc.RasterizerState
		rs.MultisampleEnable = 1
		psoDesc.RasterizerState = rs
	}
	if pipeDesc != nil && pipeDesc.DepthFormat != "" {
		dsvFormat, ok := mapDepthFormat(pipeDesc.DepthFormat)
		if !ok {
			release(rootSig)
			release(psBlob)
			release(vsBlob)
			return nil, fmt.Errorf("d3d12: unsupported depth format %q", pipeDesc.DepthFormat)
		}
		depthEnable := int32(0)
		depthWriteMask := uint32(d3d12DepthWriteMaskZero)
		depthFunc := uint32(d3d12ComparisonAlways)
		if pipeDesc.DepthCompare != "" || pipeDesc.DepthWriteEnabled {
			depthEnable = 1
			depthFunc = mapCompareFunction(pipeDesc.DepthCompare)
			if pipeDesc.DepthWriteEnabled {
				depthWriteMask = d3d12DepthWriteMaskAll
			}
		}
		readMask := uint8(0xff)
		writeMask := uint8(0xff)
		if pipeDesc.StencilReadMask != 0 {
			readMask = uint8(pipeDesc.StencilReadMask)
		}
		if pipeDesc.StencilWriteMask != 0 {
			writeMask = uint8(pipeDesc.StencilWriteMask)
		}
		psoDesc.DepthStencilState = d3d12DepthStencilDesc{
			DepthEnable:      depthEnable,
			DepthWriteMask:   depthWriteMask,
			DepthFunc:        depthFunc,
			StencilEnable:    0,
			StencilReadMask:  readMask,
			StencilWriteMask: writeMask,
		}
		if pipeDesc.StencilEnabled {
			psoDesc.DepthStencilState.StencilEnable = 1
			psoDesc.DepthStencilState.FrontFace = mapStencilFace(pipeDesc.StencilFront)
			psoDesc.DepthStencilState.BackFace = mapStencilFace(pipeDesc.StencilBack)
		}
		psoDesc.DSVFormat = dsvFormat
	}
	if len(elems) > 0 {
		psoDesc.InputLayout = d3d12InputLayoutDesc{
			PInputElementDescs: unsafe.Pointer(&elems[0]),
			NumElements:        uint32(len(elems)),
		}
	}

	var pso unsafe.Pointer
	fn := slot(this.device, idxDeviceCreateGraphicsPipelineState)
	r, _ := call(fn,
		uintptr(this.device),
		uintptr(unsafe.Pointer(&psoDesc)),
		uintptr(unsafe.Pointer(&iidID3D12PipelineState)),
		uintptr(unsafe.Pointer(&pso)),
	)
	runtime.KeepAlive(psoDesc)
	runtime.KeepAlive(vsBlob)
	runtime.KeepAlive(psBlob)
	runtime.KeepAlive(elems)
	runtime.KeepAlive(nameKeep)
	if err := hresult(r); err != nil {
		release(rootSig)
		release(psBlob)
		release(vsBlob)
		return nil, fmtErr("CreateGraphicsPipelineState", err)
	}
	if pso == nil {
		release(rootSig)
		release(psBlob)
		release(vsBlob)
		return nil, fmt.Errorf("d3d12: CreateGraphicsPipelineState returned nil")
	}
	if _, err := mustQI(pso, &iidID3D12PipelineState, "ID3D12PipelineState"); err != nil {
		release(pso)
		release(rootSig)
		release(psBlob)
		release(vsBlob)
		return nil, err
	}

	return &Pipeline{
		rootSig: rootSig,
		pso:     pso,
		vsBlob:  vsBlob,
		psBlob:  psBlob,
	}, nil
}

func mapCullMode(mode string) uint32 {
	switch mode {
	case "front":
		return d3d12CullModeFront
	case "back":
		return d3d12CullModeBack
	case "none", "":
		return d3d12CullModeNone
	default:
		return d3d12CullModeNone
	}
}

func mapBlendFactor(name string) uint32 {
	switch name {
	case "zero":
		return d3d12BlendZero
	case "one", "":
		return d3d12BlendOne
	case "src":
		return d3d12BlendSrcColor
	case "one-minus-src":
		return d3d12BlendInvSrcColor
	case "src-alpha":
		return d3d12BlendSrcAlpha
	case "one-minus-src-alpha":
		return d3d12BlendInvSrcAlpha
	case "dst":
		return d3d12BlendDestColor
	case "one-minus-dst":
		return d3d12BlendInvDestColor
	case "dst-alpha":
		return d3d12BlendDestAlpha
	case "one-minus-dst-alpha":
		return d3d12BlendInvDestAlpha
	case "src-alpha-saturated":
		return d3d12BlendSrcAlphaSat
	default:
		return d3d12BlendOne
	}
}

func mapBlendOp(name string) uint32 {
	switch name {
	case "subtract":
		return d3d12BlendOpSubtract
	case "reverse-subtract":
		return d3d12BlendOpRevSubtract
	case "min":
		return d3d12BlendOpMin
	case "max":
		return d3d12BlendOpMax
	case "add", "":
		return d3d12BlendOpAdd
	default:
		return d3d12BlendOpAdd
	}
}

func mapBlendDesc(blend *hal.BlendState) d3d12BlendDesc {
	b := defaultBlendDesc()
	if blend == nil {
		return b
	}
	rt := b.RenderTarget[0]
	rt.BlendEnable = 1
	rt.SrcBlend = mapBlendFactor(blend.Color.SrcFactor)
	rt.DestBlend = mapBlendFactor(blend.Color.DstFactor)
	rt.BlendOp = mapBlendOp(blend.Color.Operation)
	rt.SrcBlendAlpha = mapBlendFactor(blend.Alpha.SrcFactor)
	rt.DestBlendAlpha = mapBlendFactor(blend.Alpha.DstFactor)
	rt.BlendOpAlpha = mapBlendOp(blend.Alpha.Operation)
	for i := range b.RenderTarget {
		b.RenderTarget[i] = rt
	}
	return b
}

func mapCompareFunction(name string) uint32 {
	switch name {
	case "never":
		return d3d12ComparisonNever
	case "less":
		return d3d12ComparisonLess
	case "equal":
		return d3d12ComparisonEqual
	case "less-equal":
		return d3d12ComparisonLessEqual
	case "greater":
		return d3d12ComparisonGreater
	case "not-equal":
		return d3d12ComparisonNotEqual
	case "greater-equal":
		return d3d12ComparisonGreaterEqual
	case "always", "":
		return d3d12ComparisonAlways
	default:
		return d3d12ComparisonLess
	}
}

func mapDepthFormat(name string) (uint32, bool) {
	switch name {
	case "depth32float":
		return dxgiFormatD32Float, true
	case "depth24plus-stencil8":
		return dxgiFormatD24UnormS8Uint, true
	default:
		return 0, false
	}
}

func mapStencilOp(name string) uint32 {
	switch name {
	case "zero":
		return d3d12StencilOpZero
	case "replace":
		return d3d12StencilOpReplace
	case "invert":
		return d3d12StencilOpInvert
	case "increment-clamp":
		return d3d12StencilOpIncrSat
	case "decrement-clamp":
		return d3d12StencilOpDecrSat
	case "increment-wrap":
		return d3d12StencilOpIncr
	case "decrement-wrap":
		return d3d12StencilOpDecr
	case "keep", "":
		return d3d12StencilOpKeep
	default:
		return d3d12StencilOpKeep
	}
}

func mapStencilFace(f hal.StencilFaceState) d3d12DepthStencilOpDesc {
	return d3d12DepthStencilOpDesc{
		StencilFailOp:      mapStencilOp(f.FailOp),
		StencilDepthFailOp: mapStencilOp(f.DepthFailOp),
		StencilPassOp:      mapStencilOp(f.PassOp),
		StencilFunc:        mapCompareFunction(f.Compare),
	}
}
