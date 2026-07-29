package imgfmt

import (
	"image/color"
	"testing"
)

func TestPNGRoundTrip(t *testing.T) {
	src := &RGBA{}
	src.Constructor(16, 16)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			src.SetPixel(x, y, uint8(x*16), uint8(y*16), 128, 255)
		}
	}
	data, err := Encode(src, FormatPNG, DefaultEncodeOptions())
	if err != nil {
		t.Fatal(err)
	}
	if Sniff(data) != FormatPNG {
		t.Fatal("sniff")
	}
	dst, f, err := Decode(data)
	if err != nil || f != FormatPNG {
		t.Fatal(err, f)
	}
	if dst.Width != 16 || dst.Height != 16 {
		t.Fatalf("%dx%d", dst.Width, dst.Height)
	}
	r, _, _, a := dst.Pixel(8, 8)
	if a != 255 || r != 128 {
		t.Fatalf("pixel %d %d", r, a)
	}
}

func TestJPEGRoundTrip(t *testing.T) {
	src := &RGBA{}
	src.Constructor(32, 32)
	src.Fill(color.RGBA{R: 200, G: 100, B: 50, A: 255})
	data, err := Encode(src, FormatJPEG, EncodeOptions{JPEGQuality: 95})
	if err != nil {
		t.Fatal(err)
	}
	dst, f, err := Decode(data)
	if err != nil || f != FormatJPEG {
		t.Fatal(err, f)
	}
	if dst.Width != 32 || dst.Height != 32 {
		t.Fatalf("%dx%d", dst.Width, dst.Height)
	}
}

func TestBMPRoundTrip(t *testing.T) {
	src := &RGBA{}
	src.Constructor(8, 8)
	for i := 0; i < 8; i++ {
		src.SetPixel(i, i, 255, 0, 0, 255)
	}
	data, err := Encode(src, FormatBMP, DefaultEncodeOptions())
	if err != nil {
		t.Fatal(err)
	}
	dst, f, err := Decode(data)
	if err != nil || f != FormatBMP {
		t.Fatal(err, f)
	}
	if dst.Width != 8 || dst.Height != 8 {
		t.Fatal()
	}
}

func TestGIFRoundTrip(t *testing.T) {
	src := &RGBA{}
	src.Constructor(4, 4)
	src.SetPixel(1, 1, 255, 255, 255, 255)
	data, err := Encode(src, FormatGIF, DefaultEncodeOptions())
	if err != nil {
		t.Fatal(err)
	}
	dst, f, err := Decode(data)
	if err != nil || f != FormatGIF {
		t.Fatal(err, f)
	}
	if dst.Width != 4 || dst.Height != 4 {
		t.Fatal()
	}
}

func TestSniffFormats(t *testing.T) {
	img := &RGBA{}
	img.Constructor(1, 1)
	pngData, _ := Encode(img, FormatPNG, DefaultEncodeOptions())
	if Sniff(pngData) != FormatPNG {
		t.Fatal()
	}
	if Sniff([]byte{0xFF, 0xD8, 0xFF, 0xE0}) != FormatJPEG {
		t.Fatal()
	}
	if Sniff([]byte("GIF89a")) != FormatGIF {
		t.Fatal()
	}
	if Sniff([]byte("BM")) != FormatBMP {
		t.Fatal()
	}
	if Sniff([]byte("RIFF\x00\x00\x00\x00WEBP")) != FormatWebP {
		t.Fatal()
	}
}

func TestWebPEncodeUnsupported(t *testing.T) {
	img := &RGBA{}
	img.Constructor(2, 2)
	_, err := Encode(img, FormatWebP, DefaultEncodeOptions())
	if err != ErrEncodeUnsupported {
		t.Fatal(err)
	}
}

func TestEmptyInput(t *testing.T) {
	_, _, err := Decode(nil)
	if err != ErrEmpty {
		t.Fatal(err)
	}
}

func TestFromStdImage(t *testing.T) {
	src := &RGBA{}
	src.Constructor(2, 2)
	src.SetPixel(0, 0, 1, 2, 3, 4)
	std := src.ToStdImage()
	back := FromStdImage(std)
	r, g, b, a := back.Pixel(0, 0)
	if r != 1 || g != 2 || b != 3 || a != 4 {
		t.Fatalf("%d %d %d %d", r, g, b, a)
	}
}
