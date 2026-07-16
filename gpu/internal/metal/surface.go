//go:build darwin

package metal

import (
	"fmt"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

// M1 clear 路径所用的 Metal 常量。
const (
	mtlPixelFormatBGRA8Unorm = 80
	mtlPixelFormatRGBA8Unorm = 70
	mtlLoadActionClear       = 2
	mtlLoadActionLoad        = 1
	mtlStoreActionStore      = 0
)

// Surface 通过 CAMetalLayer 呈现（M1）。
type Surface struct {
	inst     *Instance
	nsWindow uintptr
	layer    uintptr

	device     *Device
	format     uint32
	formatName string
	width      uint32
	height     uint32
	configured bool

	drawable     uintptr
	acquired     *Texture
	pendingClear *RenderPass
}

func (this *Instance) CreateSurface(desc *hal.SurfaceDescriptor) (hal.Surface, error) {
	if desc == nil || (desc.Handle.NSWindow == 0 && desc.Handle.MetalLayer == 0) {
		return nil, fmt.Errorf("metal: surface requires NSWindow or CAMetalLayer")
	}
	return &Surface{
		inst:     this,
		nsWindow: desc.Handle.NSWindow,
		layer:    desc.Handle.MetalLayer,
	}, nil
}

func (this *Surface) Configure(device hal.Device, format string, width, height, usage uint32) error {
	dev, ok := device.(*Device)
	if !ok || dev == nil || dev.mtlDevice == 0 {
		return fmt.Errorf("metal: Configure needs metal Device")
	}
	if this.inst == nil {
		this.inst = dev.inst
	}
	i := this.inst
	this.device = dev
	this.formatName = format
	if width == 0 {
		width = 1
	}
	if height == 0 {
		height = 1
	}
	this.width, this.height = width, height

	pix := uint32(mtlPixelFormatBGRA8Unorm)
	if format == "rgba8unorm" {
		pix = mtlPixelFormatRGBA8Unorm
	}
	this.format = pix

	if this.layer == 0 {
		layerClass := i.class("CAMetalLayer")
		if layerClass == 0 {
			return fmt.Errorf("metal: CAMetalLayer class not found")
		}
		this.layer = i.msg(layerClass, i.selLayer)
		if this.layer == 0 {
			return fmt.Errorf("metal: [CAMetalLayer layer] failed")
		}
		i.msg(this.layer, i.selRetain)
	}

	i.msg(this.layer, i.selSetDevice, dev.mtlDevice)
	i.msg(this.layer, i.selSetPixelFormat, uintptr(pix))
	i.msg(this.layer, i.selSetFramebufferOnly, 1)
	msgSendDrawableSize(i.msgSend, this.layer, i.selSetDrawableSize, float64(width), float64(height))

	if this.nsWindow != 0 {
		view := i.msg(this.nsWindow, i.selContentView)
		if view != 0 {
			i.msg(view, i.selSetWantsLayer, 1)
			i.msg(view, i.selSetLayer, this.layer)
		}
		i.msg(this.nsWindow, i.selMakeKeyAndOrderFront, 0)
	}

	this.configured = true
	this.drawable = 0
	this.acquired = nil
	return nil
}

func (this *Surface) Unconfigure() {
	this.configured = false
	this.acquired = nil
	this.drawable = 0
	this.pendingClear = nil
}

func (this *Surface) GetCurrentTexture() (hal.Texture, string, error) {
	if !this.configured || this.device == nil || this.layer == 0 {
		return nil, "error", fmt.Errorf("metal: surface not configured")
	}
	i := this.inst
	drawable := i.msg(this.layer, i.selNextDrawable)
	if drawable == 0 {
		return nil, "error", fmt.Errorf("metal: nextDrawable returned nil")
	}
	tex := i.msg(drawable, i.selTexture)
	if tex == 0 {
		return nil, "error", fmt.Errorf("metal: drawable.texture nil")
	}
	this.drawable = drawable
	out := &Texture{
		width:      this.width,
		height:     this.height,
		format:     this.formatName,
		mtlTexture: tex,
		drawable:   drawable,
		surface:    this,
	}
	this.acquired = out
	return out, "success", nil
}

func (this *Surface) recordClear(pass *RenderPass) error {
	if this.acquired == nil || this.drawable == 0 {
		return fmt.Errorf("metal: no acquired drawable")
	}
	this.pendingClear = pass
	return nil
}

func (this *Surface) Present() error {
	if !this.configured || this.device == nil || this.drawable == 0 {
		return fmt.Errorf("metal: nothing to present")
	}
	i := this.inst
	dev := this.device

	cmdBuf := i.msg(dev.mtlQueue, i.selCommandBuffer)
	if cmdBuf == 0 {
		return fmt.Errorf("metal: commandBuffer nil")
	}

	rpdClass := i.class("MTLRenderPassDescriptor")
	rpd := i.msg(rpdClass, i.selRenderPassDesc)
	if rpd == 0 {
		return fmt.Errorf("metal: renderPassDescriptor nil")
	}
	atts := i.msg(rpd, i.selColorAttachments)
	att := i.msg(atts, i.selObjectAtIndexed, 0)
	if att == 0 {
		return fmt.Errorf("metal: colorAttachment[0] nil")
	}
	i.msg(att, i.selSetTexture, this.acquired.mtlTexture)
	load := uintptr(mtlLoadActionLoad)
	if this.pendingClear == nil || this.pendingClear.loadClear {
		load = mtlLoadActionClear
	}
	i.msg(att, i.selSetLoadAction, load)
	i.msg(att, i.selSetStoreAction, mtlStoreActionStore)
	r, g, b, a := 0.0, 0.0, 0.0, 1.0
	if this.pendingClear != nil {
		r, g, b, a = this.pendingClear.clearR, this.pendingClear.clearG, this.pendingClear.clearB, this.pendingClear.clearA
	}
	msgSendClearColor(i.msgSend, att, i.selSetClearColor, r, g, b, a)

	pass := this.pendingClear
	if pass != nil && pass.occlusionQS != nil && pass.occlusionQS.buf != nil && pass.occlusionQS.buf.mtlBuffer != 0 {
		i.msg(rpd, i.selSetVisibilityResultBuffer, pass.occlusionQS.buf.mtlBuffer)
	}

	enc := i.msg(cmdBuf, i.selRenderEncoderDesc, rpd)
	if enc == 0 {
		return fmt.Errorf("metal: renderCommandEncoder nil")
	}
	if pass != nil && pass.pipeline != nil && pass.pipeline.pipe != nil &&
		pass.pipeline.pipe.pso != 0 && pass.hasDraw {
		pipe := pass.pipeline.pipe
		i.msg(enc, i.selSetRenderPipelineState, pipe.pso)
		for slot, vb := range pass.vertexSlots {
			if !vb.bound || vb.buf == nil || vb.buf.mtlBuffer == 0 {
				continue
			}
			i.msg(enc, i.selSetVertexBuffer, vb.buf.mtlBuffer, uintptr(vb.offset), uintptr(slot))
		}
		for _, bg := range pass.bindGroups {
			if !bg.bound || bg.group == nil || bg.group.buffer == nil || bg.group.buffer.mtlBuffer == 0 {
				continue
			}
			g := bg.group
			i.msg(enc, i.selSetFragmentBuffer, g.buffer.mtlBuffer, uintptr(g.offset), uintptr(g.index))
		}
		if pass.occlusionStarted && pass.occlusionQS != nil {
			off := uintptr(pass.occlusionIndex) * 8
			i.msg(enc, i.selSetVisibilityResultMode, mtlVisibilityResultModeCounting, off)
		}
		start := uintptr(pass.drawFirstVertex)
		count := uintptr(pass.drawVertexCount)
		if count == 0 {
			count = 3
		}
		i.msg(enc, i.selDrawPrimitives, mtlPrimitiveTypeTriangle, start, count)
		if pass.occlusionStarted && pass.occlusionQS != nil {
			i.msg(enc, i.selSetVisibilityResultMode, mtlVisibilityResultModeDisabled, 0)
		}
	}
	i.msg(enc, i.selEndEncoding)
	if pass != nil && pass.enc != nil {
		pass.enc.recordQueryResolves(cmdBuf)
	}
	i.msg(cmdBuf, i.selPresentDrawable, this.drawable)
	i.msg(cmdBuf, i.selCommit)
	i.msg(cmdBuf, i.selWaitUntilCompleted)

	this.drawable = 0
	this.acquired = nil
	this.pendingClear = nil
	return nil
}

// ClearAndPresent 获取 drawable、清屏并 present（M1 辅助 / 测试）。
func (this *Surface) ClearAndPresent(clearR, clearG, clearB, clearA float32) error {
	tex, _, err := this.GetCurrentTexture()
	if err != nil {
		return err
	}
	view, err := tex.CreateView()
	if err != nil {
		return err
	}
	enc, err := this.device.CreateCommandEncoder()
	if err != nil {
		return err
	}
	pass := enc.BeginRenderPass([]hal.TextureView{view}, float64(clearR), float64(clearG), float64(clearB), float64(clearA), true, nil, 0, false, 0, false, nil)
	pass.End()
	if _, err := enc.Finish(); err != nil {
		return err
	}
	return this.Present()
}

func (this *Surface) Capabilities() hal.SurfaceCapabilities {
	return hal.SurfaceCapabilities{
		Formats: []string{"bgra8unorm"}, PresentModes: []string{"fifo"}, AlphaModes: []string{"opaque"},
	}
}
