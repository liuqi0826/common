package imgfmt

import (
	"bytes"

	"golang.org/x/image/webp"
)

func decodeWebP(data []byte) (*RGBA, error) {
	img, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	return FromStdImage(img), nil
}
