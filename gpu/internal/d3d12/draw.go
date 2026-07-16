//go:build windows

package d3d12

import "fmt"

// DrawTriangleAndPresent 清屏、绘制 SV_VertexID 三角形并呈现（W2.2）。
func (this *Surface) DrawTriangleAndPresent(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	return this.drawTriangleAndPresent(pipeline, clearR, clearG, clearB, clearA)
}

// drawTriangleAndPresent 清除后台缓冲、绘制 SV_VertexID 三角形并呈现（W2.2）。
func (this *Surface) drawTriangleAndPresent(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	if !this.configured || this.device == nil {
		return fmt.Errorf("d3d12: surface not configured")
	}
	if pipeline == nil || pipeline.pso == nil || pipeline.rootSig == nil {
		return fmt.Errorf("d3d12: pipeline not ready")
	}
	d := this.device
	tex, _, err := this.GetCurrentTexture()
	if err != nil {
		return err
	}
	bt := tex.(*Texture)
	if bt.resource == nil || bt.rtv.Ptr == 0 {
		return fmt.Errorf("d3d12: invalid backbuffer")
	}

	if err := d.waitGPU(); err != nil {
		return err
	}
	if err := allocatorReset(d.allocator); err != nil {
		return fmtErr("Reset(allocator)", err)
	}
	if err := listReset(d.list, d.allocator, nil); err != nil {
		return fmtErr("Reset(list)", err)
	}

	toRT := d3d12ResourceBarrier{
		Type:        d3d12ResourceBarrierTypeTransition,
		Flags:       d3d12ResourceBarrierFlagNone,
		PResource:   bt.resource,
		Subresource: d3d12ResourceBarrierAllSubresources,
		StateBefore: d3d12ResourceStatePresent,
		StateAfter:  d3d12ResourceStateRenderTarget,
	}
	listResourceBarrier(d.list, []d3d12ResourceBarrier{toRT})
	listOMSetRenderTargets(d.list, bt.rtv)
	listClearRenderTargetView(d.list, bt.rtv, [4]float32{clearR, clearG, clearB, clearA})

	listSetGraphicsRootSignature(d.list, pipeline.rootSig)
	listSetPipelineState(d.list, pipeline.pso)
	listIASetPrimitiveTopology(d.list, d3dPrimitiveTopologyTriangleList)
	listDrawInstanced(d.list, 3, 1, 0, 0)

	toPresent := d3d12ResourceBarrier{
		Type:        d3d12ResourceBarrierTypeTransition,
		Flags:       d3d12ResourceBarrierFlagNone,
		PResource:   bt.resource,
		Subresource: d3d12ResourceBarrierAllSubresources,
		StateBefore: d3d12ResourceStateRenderTarget,
		StateAfter:  d3d12ResourceStatePresent,
	}
	listResourceBarrier(d.list, []d3d12ResourceBarrier{toPresent})

	if err := listClose(d.list); err != nil {
		return fmtErr("Close", err)
	}
	return d.submitAndPresent(this, d.list)
}
