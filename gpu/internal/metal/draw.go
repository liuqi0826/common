//go:build darwin

package metal

import "fmt"

// DrawTriangleAndPresent 清屏、绘制 vertex_id 三角形并 present。
func (this *Surface) DrawTriangleAndPresent(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	return this.drawTriangleAndPresent(pipeline, clearR, clearG, clearB, clearA)
}

func (this *Surface) drawTriangleAndPresent(pipeline *Pipeline, clearR, clearG, clearB, clearA float32) error {
	if !this.configured || this.device == nil {
		return fmt.Errorf("metal: surface not configured")
	}
	if pipeline == nil || pipeline.pso == 0 {
		return fmt.Errorf("metal: pipeline not ready")
	}
	if _, _, err := this.GetCurrentTexture(); err != nil {
		return err
	}
	this.pendingClear = &RenderPass{
		clearR: float64(clearR), clearG: float64(clearG), clearB: float64(clearB), clearA: float64(clearA),
		loadClear:         true,
		pipeline:          &RenderPipeline{pipe: pipeline},
		hasDraw:           true,
		drawVertexCount:   3,
		drawInstanceCount: 1,
	}
	return this.Present()
}
