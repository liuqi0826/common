//go:build windows

package d3d12

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

// QuerySet 封装 ID3D12QueryHeap。
type QuerySet struct {
	heap  unsafe.Pointer
	typ   string
	count uint32
}

func (this *QuerySet) Destroy() {
	if this == nil || this.heap == nil {
		return
	}
	release(this.heap)
	this.heap = nil
}

func (this *QuerySet) Type() string  { return this.typ }
func (this *QuerySet) Count() uint32 { return this.count }

func (this *QuerySet) d3dQueryType() (uint32, error) {
	switch this.typ {
	case "occlusion":
		return d3d12QueryTypeOcclusion, nil
	case "timestamp":
		return d3d12QueryTypeTimestamp, nil
	default:
		return 0, fmt.Errorf("d3d12: unknown query type %q", this.typ)
	}
}

func (this *Device) CreateQuerySet(typ string, count uint32) (hal.QuerySet, error) {
	if count == 0 {
		return nil, fmt.Errorf("d3d12: CreateQuerySet count must be > 0")
	}
	var heapType uint32
	switch typ {
	case "occlusion":
		heapType = d3d12QueryHeapTypeOcclusion
	case "timestamp":
		heapType = d3d12QueryHeapTypeTimestamp
	default:
		return nil, fmt.Errorf("d3d12: unsupported query type %q", typ)
	}
	desc := d3d12QueryHeapDesc{Type: heapType, Count: count, NodeMask: 0}
	heap, err := deviceCreateQueryHeap(this.device, &desc)
	if err != nil {
		return nil, fmtErr("CreateQueryHeap", err)
	}
	if heap == nil {
		return nil, fmt.Errorf("d3d12: CreateQueryHeap returned nil")
	}
	return &QuerySet{heap: heap, typ: typ, count: count}, nil
}

func (this *CommandEncoder) WriteTimestamp(qs hal.QuerySet, queryIndex uint32) error {
	if this == nil || this.dev == nil || this.closed {
		return fmt.Errorf("d3d12: invalid command encoder")
	}
	q, ok := qs.(*QuerySet)
	if !ok || q == nil || q.heap == nil {
		return fmt.Errorf("d3d12: invalid query set")
	}
	if q.typ != "timestamp" {
		return fmt.Errorf("d3d12: WriteTimestamp requires timestamp query set")
	}
	if queryIndex >= q.count {
		return fmt.Errorf("d3d12: WriteTimestamp index out of range")
	}
	// TIMESTAMP 查询只需 EndQuery（写入时间戳）。
	listEndQuery(this.dev.list, q.heap, d3d12QueryTypeTimestamp, queryIndex)
	return nil
}

func (this *CommandEncoder) ResolveQuerySet(qs hal.QuerySet, firstQuery, queryCount uint32, dest hal.Buffer, destOffset uint64) error {
	if this == nil || this.dev == nil || this.closed {
		return fmt.Errorf("d3d12: invalid command encoder")
	}
	q, ok := qs.(*QuerySet)
	if !ok || q == nil || q.heap == nil {
		return fmt.Errorf("d3d12: invalid query set")
	}
	buf, ok := dest.(*Buffer)
	if !ok || buf == nil || buf.resource == nil {
		return fmt.Errorf("d3d12: invalid resolve destination buffer")
	}
	if queryCount == 0 {
		return nil
	}
	if firstQuery+queryCount > q.count {
		return fmt.Errorf("d3d12: ResolveQuerySet out of range")
	}
	if destOffset%8 != 0 {
		return fmt.Errorf("d3d12: ResolveQuerySet destOffset must be 8-byte aligned")
	}
	need := uint64(queryCount) * 8
	if destOffset+need > buf.size {
		return fmt.Errorf("d3d12: ResolveQuerySet destination too small")
	}
	qt, err := q.d3dQueryType()
	if err != nil {
		return err
	}
	listResolveQueryData(this.dev.list, q.heap, qt, firstQuery, queryCount, buf.resource, destOffset)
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
	if this == nil || this.enc == nil || this.occlusionQS == nil || this.occlusionQS.heap == nil {
		return
	}
	if queryIndex >= this.occlusionQS.count {
		return
	}
	this.activeOcclusion = queryIndex
	listBeginQuery(this.enc.dev.list, this.occlusionQS.heap, d3d12QueryTypeOcclusion, queryIndex)
}

func (this *RenderPass) EndOcclusionQuery() {
	if this == nil || this.enc == nil || this.occlusionQS == nil || this.occlusionQS.heap == nil {
		return
	}
	listEndQuery(this.enc.dev.list, this.occlusionQS.heap, d3d12QueryTypeOcclusion, this.activeOcclusion)
}

func (this *Queue) GetTimestampPeriod() float64 {
	if this == nil || this.dev == nil || this.dev.queueObj == nil {
		return 0
	}
	freq, err := queueGetTimestampFrequency(this.dev.queueObj)
	if err != nil || freq == 0 {
		return 0
	}
	return 1e9 / float64(freq)
}
