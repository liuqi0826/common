//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

const (
	vkStructureTypeQueryPoolCreateInfo = 41

	vkQueryTypeOcclusion = 0
	vkQueryTypeTimestamp = 2

	vkQueryResult64Bit   = 0x00000001
	vkQueryResultWaitBit = 0x00000002

	vkPipelineStageTopOfPipeBit    = 0x00000001
	vkPipelineStageBottomOfPipeBit = 0x00000010

	usageQueryResolve = 0x0200
)

type vkQueryPoolCreateInfo struct {
	SType              uint32
	_                  uint32
	PNext              uintptr
	Flags              uint32
	QueryType          uint32
	QueryCount         uint32
	PipelineStatistics uint32
}

// QuerySet 包装 VkQueryPool。
type QuerySet struct {
	dev   *Device
	pool  uintptr
	typ   string
	count uint32
}

func (this *QuerySet) Destroy() {
	if this == nil || this.dev == nil || this.pool == 0 {
		return
	}
	if this.dev.destroyQueryPool != 0 {
		vkCall(this.dev.deviceWaitIdle, this.dev.device)
		vkCall(this.dev.destroyQueryPool, this.dev.device, this.pool, 0)
	}
	this.pool = 0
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

func (this *Device) CreateQuerySet(typ string, count uint32) (hal.QuerySet, error) {
	if this == nil || this.device == 0 {
		return nil, fmt.Errorf("vulkan: nil device")
	}
	if count == 0 {
		return nil, fmt.Errorf("vulkan: CreateQuerySet count must be > 0")
	}
	var qtype uint32
	switch typ {
	case "occlusion":
		qtype = vkQueryTypeOcclusion
	case "timestamp":
		qtype = vkQueryTypeTimestamp
	default:
		return nil, fmt.Errorf("vulkan: unsupported query type %q", typ)
	}
	if this.createQueryPool == 0 {
		return nil, fmt.Errorf("vulkan: vkCreateQueryPool unavailable")
	}
	ci := vkQueryPoolCreateInfo{
		SType:      vkStructureTypeQueryPoolCreateInfo,
		QueryType:  qtype,
		QueryCount: count,
	}
	var pool uintptr
	r, _ := vkCall(this.createQueryPool, this.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&pool)))
	keep(ci)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateQueryPool: %w", err)
	}
	if pool == 0 {
		return nil, fmt.Errorf("vulkan: vkCreateQueryPool returned nil")
	}
	return &QuerySet{dev: this, pool: pool, typ: typ, count: count}, nil
}

func (this *CommandEncoder) ResolveQuerySet(qsIn hal.QuerySet, firstQuery, queryCount uint32, dest hal.Buffer, destOffset uint64) error {
	if this == nil || this.closed {
		return fmt.Errorf("vulkan: invalid command encoder")
	}
	q, ok := qsIn.(*QuerySet)
	if !ok || q == nil || q.pool == 0 {
		return fmt.Errorf("vulkan: invalid query set")
	}
	buf, ok := dest.(*Buffer)
	if !ok || buf == nil || buf.buffer == 0 {
		return fmt.Errorf("vulkan: invalid resolve destination")
	}
	if queryCount == 0 {
		return nil
	}
	if firstQuery+queryCount > q.count {
		return fmt.Errorf("vulkan: ResolveQuerySet out of range")
	}
	if destOffset%8 != 0 {
		return fmt.Errorf("vulkan: ResolveQuerySet destOffset must be 8-byte aligned")
	}
	need := uint64(queryCount) * 8
	if destOffset+need > buf.size {
		return fmt.Errorf("vulkan: ResolveQuerySet destination too small")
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
	if this == nil || this.occlusionQS == nil || this.occlusionQS.pool == 0 {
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

func (this *CommandEncoder) recordQueryResolves(cmd uintptr) {
	if this == nil || len(this.resolves) == 0 || this.dev == nil {
		return
	}
	d := this.dev
	for _, r := range this.resolves {
		if r.qs == nil || r.qs.pool == 0 || r.dest == nil || r.dest.buffer == 0 {
			continue
		}
		flags := uint32(vkQueryResult64Bit | vkQueryResultWaitBit)
		vkCall(d.cmdCopyQueryPoolResults, cmd,
			r.qs.pool,
			uintptr(r.first),
			uintptr(r.count),
			r.dest.buffer,
			uintptr(r.offset),
			8,
			uintptr(flags),
		)
		mb := vkMemoryBarrier{
			SType:         vkStructureTypeMemoryBarrier,
			SrcAccessMask: vkAccessTransferWriteBit,
			DstAccessMask: vkAccessHostReadBit,
		}
		vkCall(d.cmdPipelineBarrier, cmd,
			uintptr(vkPipelineStageTransferBit),
			uintptr(vkPipelineStageHostBit),
			0, 1, ptr(unsafe.Pointer(&mb)), 0, 0, 0, 0,
		)
		keep(mb)
	}
	this.resolves = nil
}

func (this *CommandEncoder) recordTimestampWrites(cmd uintptr, afterCompute bool) {
	if this == nil || this.dev == nil || this.dev.cmdWriteTimestamp == 0 {
		return
	}
	stage := uintptr(vkPipelineStageTopOfPipeBit)
	if afterCompute {
		stage = uintptr(vkPipelineStageBottomOfPipeBit)
	}
	for _, tw := range this.timestamps {
		if tw.afterCompute != afterCompute || tw.qs == nil || tw.qs.pool == 0 {
			continue
		}
		vkCall(this.dev.cmdWriteTimestamp, cmd, stage, tw.qs.pool, uintptr(tw.index))
	}
}

func (this *CommandEncoder) resetTimestampPools(cmd uintptr) {
	if this == nil || this.dev == nil || this.dev.cmdResetQueryPool == 0 {
		return
	}
	type span struct {
		first uint32
		last  uint32
	}
	byPool := map[uintptr]*span{}
	for _, tw := range this.timestamps {
		if tw.qs == nil || tw.qs.pool == 0 {
			continue
		}
		s := byPool[tw.qs.pool]
		if s == nil {
			byPool[tw.qs.pool] = &span{first: tw.index, last: tw.index}
			continue
		}
		if tw.index < s.first {
			s.first = tw.index
		}
		if tw.index > s.last {
			s.last = tw.index
		}
	}
	for pool, s := range byPool {
		vkCall(this.dev.cmdResetQueryPool, cmd, pool, uintptr(s.first), uintptr(s.last-s.first+1))
	}
}
