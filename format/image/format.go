package imgfmt

// Format 图像容器/编码类型。
type Format int

const (
	FormatUnknown Format = iota
	FormatPNG
	FormatJPEG
	FormatGIF
	FormatBMP
	FormatWebP
	FormatTIFF
)

func (f Format) String() string {
	switch f {
	case FormatPNG:
		return "png"
	case FormatJPEG:
		return "jpeg"
	case FormatGIF:
		return "gif"
	case FormatBMP:
		return "bmp"
	case FormatWebP:
		return "webp"
	case FormatTIFF:
		return "tiff"
	default:
		return "unknown"
	}
}

// EncodeOptions 编码参数。
type EncodeOptions struct {
	// JPEG 质量 1–100（默认 90）。
	JPEGQuality int
	// PNG 压缩级别 png.BestSpeed … png.BestCompression（默认 DefaultCompression）。
	PNGCompression int
}

// DefaultEncodeOptions 默认编码选项。
func DefaultEncodeOptions() EncodeOptions {
	return EncodeOptions{JPEGQuality: 90}
}

// Sniff 根据魔数识别格式。
func Sniff(data []byte) Format {
	if len(data) < 2 {
		return FormatUnknown
	}
	if len(data) >= 2 && data[0] == 'B' && data[1] == 'M' {
		return FormatBMP
	}
	if len(data) < 4 {
		return FormatUnknown
	}
	if data[0] == 0x89 && data[1] == 'P' && data[2] == 'N' && data[3] == 'G' {
		return FormatPNG
	}
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return FormatJPEG
	}
	if len(data) >= 6 && (string(data[0:6]) == "GIF87a" || string(data[0:6]) == "GIF89a") {
		return FormatGIF
	}
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return FormatWebP
	}
	if (data[0] == 'I' && data[1] == 'I' && data[2] == 0x2A && data[3] == 0) ||
		(data[0] == 'M' && data[1] == 'M' && data[2] == 0 && data[3] == 0x2A) {
		return FormatTIFF
	}
	return FormatUnknown
}

// Decode 自动识别并解码为 RGBA。
func Decode(data []byte) (*RGBA, Format, error) {
	if len(data) == 0 {
		return nil, FormatUnknown, ErrEmpty
	}
	switch Sniff(data) {
	case FormatPNG:
		img, err := decodePNG(data)
		return img, FormatPNG, err
	case FormatJPEG:
		img, err := decodeJPEG(data)
		return img, FormatJPEG, err
	case FormatGIF:
		img, err := decodeGIF(data)
		return img, FormatGIF, err
	case FormatBMP:
		img, err := decodeBMP(data)
		return img, FormatBMP, err
	case FormatWebP:
		img, err := decodeWebP(data)
		return img, FormatWebP, err
	case FormatTIFF:
		img, err := decodeTIFF(data)
		return img, FormatTIFF, err
	default:
		return nil, FormatUnknown, ErrUnsupported
	}
}

// Encode 将 RGBA 编码为指定格式字节。
func Encode(img *RGBA, format Format, opts EncodeOptions) ([]byte, error) {
	if img == nil || img.Width <= 0 || img.Height <= 0 || len(img.Pixels) < img.Width*img.Height*4 {
		return nil, ErrEmpty
	}
	switch format {
	case FormatPNG:
		return encodePNG(img, opts)
	case FormatJPEG:
		return encodeJPEG(img, opts)
	case FormatGIF:
		return encodeGIF(img)
	case FormatBMP:
		return encodeBMP(img)
	case FormatWebP, FormatTIFF:
		return nil, ErrEncodeUnsupported
	default:
		return nil, ErrUnsupported
	}
}

// DecodeFormat 解码指定格式（跳过嗅探）。
func DecodeFormat(data []byte, format Format) (*RGBA, error) {
	img, f, err := Decode(data)
	if err != nil {
		return nil, err
	}
	if f != format {
		return nil, ErrInvalid
	}
	return img, nil
}
