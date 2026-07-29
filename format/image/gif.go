package imgfmt

import (
	"bytes"
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
)

// GIF 动画解码结果。
type GIF struct {
	Width  int
	Height int
	Frames []*RGBA
	Delays []int // 每帧延迟（百分之一秒）
}

// DecodeGIF 解码 GIF（含动画全部帧）。
func DecodeGIF(data []byte) (*GIF, error) {
	if len(data) == 0 {
		return nil, ErrEmpty
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	if len(g.Image) == 0 {
		return nil, ErrInvalid
	}
	out := &GIF{
		Width:  g.Config.Width,
		Height: g.Config.Height,
		Frames: make([]*RGBA, len(g.Image)),
		Delays: append([]int(nil), g.Delay...),
	}
	bounds := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	canvas := image.NewRGBA(bounds)
	prev := image.NewRGBA(bounds)
	for i, frame := range g.Image {
		if i > 0 {
			switch disposal(g, i-1) {
			case gif.DisposalBackground:
				clearRect(canvas, prevRect(g, i-1))
			case gif.DisposalPrevious:
				draw.Draw(canvas, bounds, prev, image.Point{}, draw.Src)
			}
		}
		copy(prev.Pix, canvas.Pix)
		draw.Draw(canvas, frame.Bounds(), frame, frame.Rect.Min, draw.Over)
		out.Frames[i] = cloneRGBA(canvas)
	}
	return out, nil
}

func disposal(g *gif.GIF, i int) byte {
	if i < 0 || i >= len(g.Disposal) {
		return 0
	}
	return g.Disposal[i]
}

func prevRect(g *gif.GIF, i int) image.Rectangle {
	if i < 0 || i >= len(g.Image) {
		return image.Rectangle{}
	}
	return g.Image[i].Bounds()
}

func clearRect(dst *image.RGBA, r image.Rectangle) {
	if dst == nil {
		return
	}
	draw.Draw(dst, r, &image.Uniform{C: image.Transparent}, image.Point{}, draw.Src)
}

func cloneRGBA(src *image.RGBA) *RGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	dst := &RGBA{}
	dst.Constructor(b.Dx(), b.Dy())
	copy(dst.Pixels, src.Pix)
	return dst
}

func decodeGIF(data []byte) (*RGBA, error) {
	g, err := DecodeGIF(data)
	if err != nil {
		return nil, err
	}
	return g.Frames[0], nil
}

func encodeGIF(img *RGBA) ([]byte, error) {
	bounds := image.Rect(0, 0, img.Width, img.Height)
	p := image.NewPaletted(bounds, palette.Plan9)
	draw.FloydSteinberg.Draw(p, bounds, img.ToStdImage(), bounds.Min)
	var buf bytes.Buffer
	if err := gif.Encode(&buf, p, nil); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
