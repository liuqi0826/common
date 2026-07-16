package imgfmt

import (
	"bytes"
	"image/png"
)

func decodePNG(data []byte) (*RGBA, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	return FromStdImage(img), nil
}

func encodePNG(img *RGBA, opts EncodeOptions) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.CompressionLevel(opts.PNGCompression)}
	if err := enc.Encode(&buf, img.ToStdImage()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
