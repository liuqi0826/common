package imgfmt

import (
	"bytes"
	"image/jpeg"
)

func decodeJPEG(data []byte) (*RGBA, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	return FromStdImage(img), nil
}

func encodeJPEG(img *RGBA, opts EncodeOptions) ([]byte, error) {
	q := opts.JPEGQuality
	if q < 1 {
		q = 90
	}
	if q > 100 {
		q = 100
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img.ToStdImage(), &jpeg.Options{Quality: q}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
