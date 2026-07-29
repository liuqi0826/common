package imgfmt

import (
	"image"
	"image/color"
	"image/draw"
)

// RGBA 解码后的统一表示：RGBA8，行优先、自上而下。
type RGBA struct {
	Width  int
	Height int
	Pixels []byte
}

// Constructor 初始化指定尺寸的透明图像。
func (this *RGBA) Constructor(width, height int) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	this.Width = width
	this.Height = height
	this.Pixels = make([]byte, width*height*4)
}

// BytesPerPixel 每像素字节数（恒为 4）。
func BytesPerPixel() int { return 4 }

// PixelOffset 返回 (x,y) 在 Pixels 中的起始下标。
func (this *RGBA) PixelOffset(x, y int) int {
	return (y*this.Width + x) * 4
}

// SetPixel 写入 RGBA8。
func (this *RGBA) SetPixel(x, y int, r, g, b, a uint8) {
	if this == nil || x < 0 || y < 0 || x >= this.Width || y >= this.Height {
		return
	}
	off := this.PixelOffset(x, y)
	this.Pixels[off] = r
	this.Pixels[off+1] = g
	this.Pixels[off+2] = b
	this.Pixels[off+3] = a
}

// Pixel 读取 RGBA8。
func (this *RGBA) Pixel(x, y int) (r, g, b, a uint8) {
	if this == nil || x < 0 || y < 0 || x >= this.Width || y >= this.Height {
		return 0, 0, 0, 0
	}
	off := this.PixelOffset(x, y)
	return this.Pixels[off], this.Pixels[off+1], this.Pixels[off+2], this.Pixels[off+3]
}

// FromStdImage 将标准库 image.Image 转为 RGBA。
func FromStdImage(src image.Image) *RGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		dst := &RGBA{}
		dst.Constructor(1, 1)
		return dst
	}
	dst := &RGBA{}
	dst.Constructor(w, h)
	std := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(std, std.Bounds(), src, b.Min, draw.Src)
	copy(dst.Pixels, std.Pix)
	return dst
}

// ToStdImage 转为 *image.RGBA（独立副本）。
func (this *RGBA) ToStdImage() *image.RGBA {
	if this == nil || this.Width <= 0 || this.Height <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 0, 0))
	}
	out := image.NewRGBA(image.Rect(0, 0, this.Width, this.Height))
	copy(out.Pix, this.Pixels)
	return out
}

// Fill 用纯色填充整幅图。
func (this *RGBA) Fill(c color.RGBA) {
	if this == nil {
		return
	}
	for y := 0; y < this.Height; y++ {
		for x := 0; x < this.Width; x++ {
			this.SetPixel(x, y, c.R, c.G, c.B, c.A)
		}
	}
}
