package imgfmt

import (
	"bytes"

	xbmp "golang.org/x/image/bmp"
)

func decodeBMP(data []byte) (*RGBA, error) {
	img, err := xbmp.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	return FromStdImage(img), nil
}

func encodeBMP(img *RGBA) ([]byte, error) {
	var buf bytes.Buffer
	if err := xbmp.Encode(&buf, img.ToStdImage()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
