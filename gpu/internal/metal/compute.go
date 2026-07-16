//go:build darwin

package metal

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/gpu/wgsl"
)

type mtlSize struct {
	Width, Height, Depth uintptr
}

// ComputePipeline 包装 MTLComputePipelineState。
type ComputePipeline struct {
	dev     *Device
	library uintptr
	fn      uintptr
	pso     uintptr
}

func (this *ComputePipeline) Destroy() {
	if this == nil || this.dev == nil || this.dev.inst == nil {
		return
	}
	i := this.dev.inst
	if this.pso != 0 {
		i.msg(this.pso, i.selRelease)
		this.pso = 0
	}
	if this.fn != 0 {
		i.msg(this.fn, i.selRelease)
		this.fn = 0
	}
	if this.library != 0 {
		i.msg(this.library, i.selRelease)
		this.library = 0
	}
}

func (this *Device) CreateComputePipeline(code, entry string, layout hal.PipelineLayout) (hal.ComputePipeline, error) {
	_ = layout
	if this == nil || this.mtlDevice == 0 || this.inst == nil {
		return nil, fmt.Errorf("metal: nil device")
	}
	if entry == "" {
		entry = "cs_main"
	}
	i := this.inst
	mod, err := wgsl.Parse(code)
	if err != nil {
		return nil, fmt.Errorf("metal compute wgsl: %w", err)
	}
	ir, err := mod.LowerIR()
	if err != nil {
		return nil, fmt.Errorf("metal compute ir: %w", err)
	}
	msl, err := ir.LowerMSL()
	if err != nil {
		return nil, fmt.Errorf("metal compute msl: %w", err)
	}
	nsSrc := i.nsString(msl.Source)
	if nsSrc == 0 {
		return nil, fmt.Errorf("metal: NSString for compute MSL failed")
	}
	var libErr uintptr
	library := i.msg(this.mtlDevice, i.selNewLibraryWithSource, nsSrc, 0, uintptr(unsafe.Pointer(&libErr)))
	runtime.KeepAlive(msl.Source)
	if library == 0 {
		return nil, fmt.Errorf("metal: newLibraryWithSource (compute): %s", i.nsErrorString(libErr))
	}
	fnName := i.nsString(entry)
	fn := i.msg(library, i.selNewFunctionWithName, fnName)
	if fn == 0 {
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: newFunctionWithName(%q) failed", entry)
	}
	var psoErr uintptr
	pso := i.msg(this.mtlDevice, i.selNewComputePipelineState, fn, uintptr(unsafe.Pointer(&psoErr)))
	if pso == 0 {
		i.msg(fn, i.selRelease)
		i.msg(library, i.selRelease)
		return nil, fmt.Errorf("metal: newComputePipelineState: %s", i.nsErrorString(psoErr))
	}
	return &ComputePipeline{dev: this, library: library, fn: fn, pso: pso}, nil
}

type ComputePass struct {
	enc         *CommandEncoder
	pipeline    *ComputePipeline
	bindGroup   *bindGroup
	dx, dy, dz  uint32
	hasDispatch bool
}

func (this *ComputePass) SetPipeline(pipe hal.ComputePipeline) {
	if cp, ok := pipe.(*ComputePipeline); ok {
		this.pipeline = cp
	}
}

func (this *ComputePass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	_ = dynamicOffsets
	if index != 0 {
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok || bg == nil {
		this.bindGroup = nil
		return
	}
	this.bindGroup = bg
}

func (this *ComputePass) Dispatch(x, y, z uint32) {
	if x == 0 {
		x = 1
	}
	if y == 0 {
		y = 1
	}
	if z == 0 {
		z = 1
	}
	this.dx, this.dy, this.dz = x, y, z
	this.hasDispatch = true
}

func (this *ComputePass) End() {}

type bufferCopy struct {
	src, dst             *Buffer
	srcOff, dstOff, size uint64
}

func (this *CommandEncoder) recordComputeWork() error {
	d := this.dev
	if d == nil || d.inst == nil || d.mtlQueue == 0 {
		return fmt.Errorf("metal: nil device for compute")
	}
	i := d.inst
	cmdBuf := i.msg(d.mtlQueue, i.selCommandBuffer)
	if cmdBuf == 0 {
		return fmt.Errorf("metal: compute commandBuffer nil")
	}

	cp := this.compute
	if cp != nil && cp.hasDispatch && cp.pipeline != nil && cp.pipeline.pso != 0 {
		enc := i.msg(cmdBuf, i.selComputeCommandEncoder)
		if enc == 0 {
			return fmt.Errorf("metal: computeCommandEncoder nil")
		}
		this.recordTimestampWrites(enc, false)
		i.msg(enc, i.selSetComputePipelineState, cp.pipeline.pso)
		if cp.bindGroup != nil && cp.bindGroup.buffer != nil && cp.bindGroup.buffer.mtlBuffer != 0 {
			g := cp.bindGroup
			i.msg(enc, i.selSetBuffer, g.buffer.mtlBuffer, uintptr(g.offset), uintptr(g.index))
		}
		tg := mtlSize{Width: uintptr(cp.dx), Height: uintptr(cp.dy), Depth: uintptr(cp.dz)}
		tptg := mtlSize{Width: 1, Height: 1, Depth: 1}
		i.msg(enc, i.selDispatchThreadgroups, uintptr(unsafe.Pointer(&tg)), uintptr(unsafe.Pointer(&tptg)))
		runtime.KeepAlive(tg)
		runtime.KeepAlive(tptg)
		this.recordTimestampWrites(enc, true)
		this.timestamps = nil
		i.msg(enc, i.selEndEncoding)
	} else if len(this.timestamps) > 0 {
		// 无 compute：在 blit encoder 上采样（需支持 blit-boundary）。
		blit := i.msg(cmdBuf, i.selBlitCommandEncoder)
		if blit == 0 {
			return fmt.Errorf("metal: blitCommandEncoder nil (timestamp)")
		}
		this.recordTimestampWrites(blit, false)
		this.recordTimestampWrites(blit, true)
		this.timestamps = nil
		i.msg(blit, i.selEndEncoding)
	}

	if len(this.copies) > 0 {
		blit := i.msg(cmdBuf, i.selBlitCommandEncoder)
		if blit == 0 {
			return fmt.Errorf("metal: blitCommandEncoder nil")
		}
		for _, c := range this.copies {
			i.msg(blit, i.selCopyFromBuffer,
				c.src.mtlBuffer, uintptr(c.srcOff),
				c.dst.mtlBuffer, uintptr(c.dstOff),
				uintptr(c.size),
			)
		}
		i.msg(blit, i.selEndEncoding)
	}

	this.recordQueryResolves(cmdBuf)

	this.cmdBuf = cmdBuf
	this.needsSubmit = true
	return nil
}
