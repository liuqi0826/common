//go:build darwin

package metal

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/gpu/wgsl"
)

const (
	mtlPrimitiveTypeTriangle = 3
)

// 与 examples/triangle 及 LowerMSL 测试匹配的三角形 WGSL。
const triangleWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) vi: u32) -> @builtin(position) vec4f {
  var pos = array<vec2f, 3>(
    vec2f(0.0, 0.5),
    vec2f(-0.5, -0.5),
    vec2f(0.5, -0.5)
  );
  return vec4f(pos[vi], 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(1.0, 0.2, 0.1, 1.0);
}
`

// Pipeline 持有 MTLRenderPipelineState。
type Pipeline struct {
	dev      *Device
	library  uintptr
	vsFn     uintptr
	fsFn     uintptr
	pso      uintptr
	pixelFmt uint32
}

// Destroy 释放 Metal pipeline 对象。
func (this *Pipeline) Destroy() {
	if this == nil || this.dev == nil || this.dev.inst == nil {
		return
	}
	i := this.dev.inst
	if this.pso != 0 {
		i.msg(this.pso, i.selRelease)
		this.pso = 0
	}
	if this.fsFn != 0 {
		i.msg(this.fsFn, i.selRelease)
		this.fsFn = 0
	}
	if this.vsFn != 0 {
		i.msg(this.vsFn, i.selRelease)
		this.vsFn = 0
	}
	if this.library != 0 {
		i.msg(this.library, i.selRelease)
		this.library = 0
	}
}

func (this *Instance) nsString(s string) uintptr {
	cls := this.class("NSString")
	if cls == 0 {
		return 0
	}
	b := append([]byte(s), 0)
	ns := this.msg(cls, this.selStringWithUTF8, uintptr(unsafe.Pointer(&b[0])))
	runtime.KeepAlive(b)
	return ns
}

func (this *Instance) nsErrorString(errObj uintptr) string {
	if errObj == 0 {
		return "unknown Metal error"
	}
	desc := this.msg(errObj, this.selLocalizedDesc)
	if desc == 0 {
		return "Metal error (no description)"
	}
	cstr := this.msg(desc, this.selUTF8String)
	if cstr == 0 {
		return "Metal error"
	}
	return goString(cstr)
}

func formatToMTL(format string) uint32 {
	switch format {
	case "rgba8unorm":
		return mtlPixelFormatRGBA8Unorm
	default:
		return mtlPixelFormatBGRA8Unorm
	}
}

func shaderModuleWGSL(vertex, fragment hal.ShaderModule) (string, error) {
	var vCode, fCode string
	if vertex != nil {
		sm, ok := vertex.(*ShaderModule)
		if !ok {
			return "", fmt.Errorf("metal: vertex module type %T", vertex)
		}
		vCode = sm.code
	}
	if fragment != nil {
		sm, ok := fragment.(*ShaderModule)
		if !ok {
			return "", fmt.Errorf("metal: fragment module type %T", fragment)
		}
		fCode = sm.code
	}
	switch {
	case vCode != "" && fCode != "" && vCode != fCode:
		return vCode + "\n" + fCode, nil
	case vCode != "":
		return vCode, nil
	case fCode != "":
		return fCode, nil
	default:
		return "", fmt.Errorf("metal: CreateRenderPipeline needs WGSL shader module code")
	}
}

// CreateRenderPipeline 编译 WGSL→MSL 并构建 MTLRenderPipelineState（公开 API 路径）。
func (this *Device) CreateRenderPipeline(desc *hal.RenderPipelineDescriptor) (hal.RenderPipeline, error) {
	if desc == nil {
		return nil, fmt.Errorf("metal: nil RenderPipelineDescriptor")
	}
	code, err := shaderModuleWGSL(desc.VertexModule, desc.FragmentModule)
	if err != nil {
		return nil, err
	}
	vsEntry := desc.VertexEntry
	if vsEntry == "" {
		vsEntry = "vs_main"
	}
	fsEntry := desc.FragmentEntry
	if fsEntry == "" {
		fsEntry = "fs_main"
	}
	pipe, err := this.createGraphicsPipeline(code, vsEntry, fsEntry, formatToMTL(desc.TargetFormat), desc.VertexBuffers)
	if err != nil {
		return nil, err
	}
	return &RenderPipeline{pipe: pipe}, nil
}

// createTrianglePipeline 由固定三角形 WGSL 构建 MTLRenderPipelineState。
func (this *Device) createTrianglePipeline(pixelFormat uint32) (*Pipeline, error) {
	return this.createGraphicsPipeline(triangleWGSL, "vs_main", "fs_main", pixelFormat, nil)
}

func (this *Device) createGraphicsPipeline(wgslSrc, vsEntry, fsEntry string, pixelFormat uint32, vertexBuffers []hal.VertexBufferLayout) (*Pipeline, error) {
	if this == nil || this.mtlDevice == 0 || this.inst == nil {
		return nil, fmt.Errorf("metal: nil device")
	}
	if pixelFormat == 0 {
		pixelFormat = mtlPixelFormatBGRA8Unorm
	}
	if vsEntry == "" {
		vsEntry = "vs_main"
	}
	if fsEntry == "" {
		fsEntry = "fs_main"
	}
	i := this.inst

	mod, err := wgsl.Parse(wgslSrc)
	if err != nil {
		return nil, fmt.Errorf("metal wgsl: %w", err)
	}
	ir, err := mod.LowerIR()
	if err != nil {
		return nil, fmt.Errorf("metal ir: %w", err)
	}
	msl, err := ir.LowerMSL()
	if err != nil {
		return nil, fmt.Errorf("metal msl: %w", err)
	}
	nsSrc := i.nsString(msl.Source)
	if nsSrc == 0 {
		return nil, fmt.Errorf("metal: NSString for MSL failed")
	}

	var libErr uintptr
	library := i.msg(this.mtlDevice, i.selNewLibraryWithSource, nsSrc, 0, uintptr(unsafe.Pointer(&libErr)))
	runtime.KeepAlive(msl.Source)
	if library == 0 {
		return nil, fmt.Errorf("metal: newLibraryWithSource: %s", i.nsErrorString(libErr))
	}

	vsName := i.nsString(vsEntry)
	fsName := i.nsString(fsEntry)
	vsFn := i.msg(library, i.selNewFunctionWithName, vsName)
	fsFn := i.msg(library, i.selNewFunctionWithName, fsName)
	if vsFn == 0 || fsFn == 0 {
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: newFunctionWithName failed (vs=%#x fs=%#x)", vsFn, fsFn)
	}

	descClass := i.class("MTLRenderPipelineDescriptor")
	if descClass == 0 {
		i.msg(fsFn, i.selRelease)
		i.msg(vsFn, i.selRelease)
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: MTLRenderPipelineDescriptor class missing")
	}
	desc := i.msg(i.msg(descClass, i.selAlloc), i.selInit)
	if desc == 0 {
		i.msg(fsFn, i.selRelease)
		i.msg(vsFn, i.selRelease)
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: pipeline descriptor alloc/init failed")
	}
	i.msg(desc, i.selSetVertexFunction, vsFn)
	i.msg(desc, i.selSetFragmentFunction, fsFn)
	atts := i.msg(desc, i.selColorAttachments)
	att := i.msg(atts, i.selObjectAtIndexed, 0)
	if att == 0 {
		i.msg(desc, i.selRelease)
		i.msg(fsFn, i.selRelease)
		i.msg(vsFn, i.selRelease)
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: pipeline colorAttachments[0] nil")
	}
	i.msg(att, i.selSetPixelFormat, uintptr(pixelFormat))

	if len(vertexBuffers) > 0 {
		if err := i.applyVertexDescriptor(desc, vertexBuffers); err != nil {
			i.msg(desc, i.selRelease)
			i.msg(fsFn, i.selRelease)
			i.msg(vsFn, i.selRelease)
			i.msg(library, i.selRelease)
			return nil, err
		}
	}

	var psoErr uintptr
	pso := i.msg(this.mtlDevice, i.selNewRenderPipelineState, desc, uintptr(unsafe.Pointer(&psoErr)))
	i.msg(desc, i.selRelease)
	if pso == 0 {
		i.msg(fsFn, i.selRelease)
		i.msg(vsFn, i.selRelease)
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: newRenderPipelineState: %s", i.nsErrorString(psoErr))
	}

	return &Pipeline{
		dev:      this,
		library:  library,
		vsFn:     vsFn,
		fsFn:     fsFn,
		pso:      pso,
		pixelFmt: pixelFormat,
	}, nil
}

func (this *Instance) applyVertexDescriptor(pipeDesc uintptr, vertexBuffers []hal.VertexBufferLayout) error {
	vdClass := this.class("MTLVertexDescriptor")
	if vdClass == 0 {
		return fmt.Errorf("metal: MTLVertexDescriptor class missing")
	}
	vd := this.msg(this.msg(vdClass, this.selAlloc), this.selInit)
	if vd == 0 {
		return fmt.Errorf("metal: MTLVertexDescriptor alloc/init failed")
	}
	layouts := this.msg(vd, this.selLayouts)
	attrs := this.msg(vd, this.selAttributes)
	if layouts == 0 || attrs == 0 {
		this.msg(vd, this.selRelease)
		return fmt.Errorf("metal: vertex descriptor layouts/attributes nil")
	}
	for bi, vb := range vertexBuffers {
		layout := this.msg(layouts, this.selObjectAtIndexed, uintptr(bi))
		if layout == 0 {
			this.msg(vd, this.selRelease)
			return fmt.Errorf("metal: vertex layout[%d] nil", bi)
		}
		this.msg(layout, this.selSetStride, uintptr(vb.ArrayStride))
		this.msg(layout, this.selSetStepFunction, mtlVertexStepFunctionPerVertex)
		this.msg(layout, this.selSetStepRate, 1)
		for _, a := range vb.Attributes {
			fmtMTL, err := vertexFormatToMTL(a.Format)
			if err != nil {
				this.msg(vd, this.selRelease)
				return err
			}
			attr := this.msg(attrs, this.selObjectAtIndexed, uintptr(a.ShaderLocation))
			if attr == 0 {
				this.msg(vd, this.selRelease)
				return fmt.Errorf("metal: vertex attribute[%d] nil", a.ShaderLocation)
			}
			this.msg(attr, this.selSetFormat, uintptr(fmtMTL))
			this.msg(attr, this.selSetOffset, uintptr(a.Offset))
			this.msg(attr, this.selSetBufferIndex, uintptr(bi))
		}
	}
	this.msg(pipeDesc, this.selSetVertexDescriptor, vd)
	this.msg(vd, this.selRelease)
	return nil
}

func vertexFormatToMTL(format string) (uint32, error) {
	switch format {
	case "float32x2":
		return mtlVertexFormatFloat2, nil
	default:
		return 0, fmt.Errorf("metal: unsupported vertex format %q", format)
	}
}
