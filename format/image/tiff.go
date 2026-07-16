package imgfmt

import (
	"bytes"

	"golang.org/x/image/tiff"
)

func decodeTIFF(data []byte) (*RGBA, error) {
	img, err := tiff.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	return FromStdImage(img), nil
}
