//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"
)

// DrawTriangleAndPresent 清屏、绘制 vertex_index 三角形并呈现。
func (this *Surface) DrawTriangleAndPresent(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	return this.drawTriangleAndPresent(pipeline, clearR, clearG, clearB, clearA)
}

func (this *Surface) drawTriangleAndPresent(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	if !this.configured || this.device == nil {
		return fmt.Errorf("vulkan: surface not configured")
	}
	if pipeline == nil || pipeline.pipeline == 0 {
		return fmt.Errorf("vulkan: pipeline not ready")
	}
	if _, _, err := this.GetCurrentTexture(); err != nil {
		return err
	}
	if err := this.recordDraw(pipeline, clearR, clearG, clearB, clearA); err != nil {
		return err
	}
	return this.Present()
}

func (this *Surface) recordDraw(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	if this.acquired == nil {
		return fmt.Errorf("vulkan: no acquired image")
	}
	d := this.device
	fi := this.frameIndex % uint32(len(this.cmdBufs))
	cmd := this.cmdBufs[fi]
	begin := vkCommandBufferBeginInfo{SType: vkStructureTypeCommandBufferBeginInfo}
	r, _ := vkCall(d.beginCommandBuffer, cmd, ptr(unsafe.Pointer(&begin)))
	keep(begin)
	if err := vkResult(r); err != nil {
		return err
	}
	clear := vkClearValue{Color: vkClearColorValue{Float32: [4]float32{clearR, clearG, clearB, clearA}}}
	rpbi := vkRenderPassBeginInfo{
		SType:       vkStructureTypeRenderPassBeginInfo,
		RenderPass:  this.renderPass,
		Framebuffer: this.framebuffers[this.imageIndex],
		RenderArea: vkRect2D{
			Extent: this.extent,
		},
		ClearValueCount: 1,
		PClearValues:    ptr(unsafe.Pointer(&clear)),
	}
	vkCall(d.cmdBeginRenderPass, cmd, ptr(unsafe.Pointer(&rpbi)), vkSubpassContentsInline)

	vp := vkViewport{
		X: 0, Y: 0,
		Width: float32(this.extent.Width), Height: float32(this.extent.Height),
		MinDepth: 0, MaxDepth: 1,
	}
	sc := vkRect2D{Extent: this.extent}
	vkCall(d.cmdSetViewport, cmd, 0, 1, ptr(unsafe.Pointer(&vp)))
	vkCall(d.cmdSetScissor, cmd, 0, 1, ptr(unsafe.Pointer(&sc)))
	vkCall(d.cmdBindPipeline, cmd, vkPipelineBindPointGraphics, pipeline.pipeline)
	vkCall(d.cmdDraw, cmd, 3, 1, 0, 0)

	vkCall(d.cmdEndRenderPass, cmd)
	keep(clear, rpbi, vp, sc)
	r, _ = vkCall(d.endCommandBuffer, cmd)
	if err := vkResult(r); err != nil {
		return err
	}
	return nil
}
