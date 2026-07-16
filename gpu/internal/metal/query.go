//go:build darwin

package metal

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	mtlVisibilityResultModeDisabled = 0
	mtlVisibilityResultModeCounting = 2

	mtlCounterSamplingPointAtDispatchBoundary = 2
	mtlCounterSamplingPointAtBlitBoundary     = 4

	mtlStorageModeShared = 0
)

// QuerySet 包装 visibility MTLBuffer（occlusion）或 MTLCounterSampleBuffer（timestamp）。
type QuerySet struct {
	dev              *Device
	buf              *Buffer // occlusion 可见性缓冲
	counterSampleBuf uintptr // timestamp MTLCounterSampleBuffer
	typ              string
	count            uint32
}

func (this *QuerySet) Destroy() {
	if this == nil {
		return
	}
	if this.buf != nil {
		this.buf.Destroy()
		this.buf = nil
	}
	if this.counterSampleBuf != 0 && this.dev != nil && this.dev.inst != nil {
		this.dev.inst.msg(this.counterSampleBuf, this.dev.inst.selRelease)
		this.counterSampleBuf = 0
	}
}

func (this *QuerySet) Type() string  { return this.typ }
func (this *QuerySet) Count() uint32 { return this.count }

type queryResolve struct {
	qs     *QuerySet
	first  uint32
	count  uint32
	dest   *Buffer
	offset uint64
}

type timestampWrite struct {
	qs           *QuerySet
	index        uint32
	afterCompute bool
}

func (this *Instance) findTimestampSupport(dev uintptr) (counterSet uintptr, canSample bool) {
	if this == nil || dev == 0 || this.selCounterSets == 0 {
		return 0, false
	}
	sets := this.msg(dev, this.selCounterSets)
	if sets == 0 {
		return 0, false
	}
	n := this.msg(sets, this.selCount)
	for idx := uintptr(0); idx < n; idx++ {
		cs := this.msg(sets, this.selObjectAtIndexed, idx)
		if cs == 0 {
			continue
		}
		ns := this.msg(cs, this.selName)
		if ns == 0 {
			continue
		}
		cstr := this.msg(ns, this.selUTF8String)
		if goString(cstr) == "timestamp" {
			counterSet = cs
			break
		}
	}
	if counterSet == 0 {
		return 0, false
	}
	// sampleCountersInBuffer 需要在 dispatch 或 blit 边界采样。
	if this.selSupportsCounterSampling == 0 {
		return counterSet, false
	}
	dispatchOK := this.msg(dev, this.selSupportsCounterSampling, mtlCounterSamplingPointAtDispatchBoundary) != 0
	blitOK := this.msg(dev, this.selSupportsCounterSampling, mtlCounterSamplingPointAtBlitBoundary) != 0
	return counterSet, dispatchOK || blitOK
}

func (this *Device) CreateQuerySet(typ string, count uint32) (hal.QuerySet, error) {
	if this == nil || this.mtlDevice == 0 || this.inst == nil {
		return nil, fmt.Errorf("metal: nil device")
	}
	if count == 0 {
		return nil, fmt.Errorf("metal: CreateQuerySet count must be > 0")
	}
	switch typ {
	case "occlusion":
		size := uint64(count) * 8
		raw, err := this.CreateBuffer(size, 0, false)
		if err != nil {
			return nil, err
		}
		buf := raw.(*Buffer)
		if contents := this.inst.msg(buf.mtlBuffer, this.inst.selContents); contents != 0 {
			dst := unsafe.Slice((*byte)(unsafe.Pointer(contents)), int(size))
			for i := range dst {
				dst[i] = 0
			}
		}
		return &QuerySet{dev: this, buf: buf, typ: typ, count: count}, nil
	case "timestamp":
		if !this.timestampSupported || this.timestampCounterSet == 0 {
			return nil, fmt.Errorf("metal: timestamp queries not supported")
		}
		i := this.inst
		descClass := i.class("MTLCounterSampleBufferDescriptor")
		if descClass == 0 {
			return nil, fmt.Errorf("metal: MTLCounterSampleBufferDescriptor class missing")
		}
		desc := i.msg(i.msg(descClass, i.selAlloc), i.selInit)
		if desc == 0 {
			return nil, fmt.Errorf("metal: CounterSampleBufferDescriptor alloc failed")
		}
		i.msg(desc, i.selSetCounterSet, this.timestampCounterSet)
		i.msg(desc, i.selSetSampleCount, uintptr(count))
		i.msg(desc, i.selSetStorageMode, mtlStorageModeShared)
		var errObj uintptr
		csb := i.msg(this.mtlDevice, i.selNewCounterSampleBuffer, desc, uintptr(unsafe.Pointer(&errObj)))
		i.msg(desc, i.selRelease)
		if csb == 0 {
			msg := "unknown"
			if errObj != 0 {
				msg = i.nsErrorString(errObj)
			}
			return nil, fmt.Errorf("metal: newCounterSampleBufferWithDescriptor: %s", msg)
		}
		return &QuerySet{dev: this, counterSampleBuf: csb, typ: typ, count: count}, nil
	default:
		return nil, fmt.Errorf("metal: unsupported query type %q", typ)
	}
}

func (this *CommandEncoder) WriteTimestamp(qsIn hal.QuerySet, queryIndex uint32) error {
	if this == nil {
		return fmt.Errorf("metal: invalid command encoder")
	}
	q, ok := qsIn.(*QuerySet)
	if !ok || q == nil || q.counterSampleBuf == 0 {
		return fmt.Errorf("metal: invalid timestamp query set")
	}
	if q.typ != "timestamp" {
		return fmt.Errorf("metal: WriteTimestamp requires timestamp query set")
	}
	if queryIndex >= q.count {
		return fmt.Errorf("metal: WriteTimestamp out of range")
	}
	after := this.compute != nil && this.compute.hasDispatch
	this.timestamps = append(this.timestamps, timestampWrite{qs: q, index: queryIndex, afterCompute: after})
	return nil
}

func (this *CommandEncoder) ResolveQuerySet(qsIn hal.QuerySet, firstQuery, queryCount uint32, dest hal.Buffer, destOffset uint64) error {
	if this == nil {
		return fmt.Errorf("metal: invalid command encoder")
	}
	q, ok := qsIn.(*QuerySet)
	if !ok || q == nil {
		return fmt.Errorf("metal: invalid query set")
	}
	buf, ok := dest.(*Buffer)
	if !ok || buf == nil || buf.mtlBuffer == 0 {
		return fmt.Errorf("metal: invalid resolve destination")
	}
	if queryCount == 0 {
		return nil
	}
	if firstQuery+queryCount > q.count {
		return fmt.Errorf("metal: ResolveQuerySet out of range")
	}
	if destOffset%8 != 0 {
		return fmt.Errorf("metal: ResolveQuerySet destOffset must be 8-byte aligned")
	}
	need := uint64(queryCount) * 8
	if destOffset+need > buf.size {
		return fmt.Errorf("metal: ResolveQuerySet destination too small")
	}
	switch q.typ {
	case "occlusion":
		if q.buf == nil || q.buf.mtlBuffer == 0 {
			return fmt.Errorf("metal: invalid occlusion query set")
		}
	case "timestamp":
		if q.counterSampleBuf == 0 {
			return fmt.Errorf("metal: invalid timestamp query set")
		}
	default:
		return fmt.Errorf("metal: ResolveQuerySet unsupported type %q", q.typ)
	}
	this.resolves = append(this.resolves, queryResolve{
		qs: q, first: firstQuery, count: queryCount, dest: buf, offset: destOffset,
	})
	return nil
}

func (this *RenderPass) SetOcclusionQuerySet(qs hal.QuerySet) {
	if this == nil {
		return
	}
	q, ok := qs.(*QuerySet)
	if !ok || q == nil {
		this.occlusionQS = nil
		return
	}
	this.occlusionQS = q
}

func (this *RenderPass) BeginOcclusionQuery(queryIndex uint32) {
	if this == nil || this.occlusionQS == nil || this.occlusionQS.buf == nil {
		return
	}
	if queryIndex >= this.occlusionQS.count {
		return
	}
	this.occlusionIndex = queryIndex
	this.occlusionStarted = true
	this.occlusionEnded = false
}

func (this *RenderPass) EndOcclusionQuery() {
	if this == nil || !this.occlusionStarted {
		return
	}
	this.occlusionEnded = true
}

func (this *CommandEncoder) recordTimestampWrites(enc uintptr, afterCompute bool) {
	if this == nil || this.dev == nil || this.dev.inst == nil || enc == 0 {
		return
	}
	i := this.dev.inst
	for _, tw := range this.timestamps {
		if tw.afterCompute != afterCompute || tw.qs == nil || tw.qs.counterSampleBuf == 0 {
			continue
		}
		// barrier=YES，使与周围 GPU 工作的相对顺序明确。
		i.msg(enc, i.selSampleCountersInBuffer, tw.qs.counterSampleBuf, uintptr(tw.index), 1)
	}
}

func (this *CommandEncoder) recordQueryResolves(cmdBuf uintptr) {
	if this == nil || this.dev == nil || this.dev.inst == nil || len(this.resolves) == 0 {
		return
	}
	i := this.dev.inst
	blit := i.msg(cmdBuf, i.selBlitCommandEncoder)
	if blit == 0 {
		this.resolves = nil
		return
	}
	for _, r := range this.resolves {
		if r.qs == nil || r.dest == nil || r.dest.mtlBuffer == 0 {
			continue
		}
		switch r.qs.typ {
		case "occlusion":
			if r.qs.buf == nil || r.qs.buf.mtlBuffer == 0 {
				continue
			}
			srcOff := uint64(r.first) * 8
			size := uint64(r.count) * 8
			i.msg(blit, i.selCopyFromBuffer,
				r.qs.buf.mtlBuffer, uintptr(srcOff),
				r.dest.mtlBuffer, uintptr(r.offset),
				uintptr(size),
			)
		case "timestamp":
			if r.qs.counterSampleBuf == 0 {
				continue
			}
			// NSRange {location, length} 在 arm64/amd64 上作为两个连续寄存器参数传递。
			i.msg(blit, i.selResolveCounters,
				r.qs.counterSampleBuf,
				uintptr(r.first), uintptr(r.count),
				r.dest.mtlBuffer, uintptr(r.offset),
			)
		}
	}
	i.msg(blit, i.selEndEncoding)
	this.resolves = nil
}
