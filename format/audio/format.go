package audio

// Format 音频容器/编码类型。
type Format int

const (
	FormatUnknown Format = iota
	FormatWAV
	FormatAIFF
	FormatFLAC
	FormatMP3
	FormatOGG
)

func (f Format) String() string {
	switch f {
	case FormatWAV:
		return "wav"
	case FormatAIFF:
		return "aiff"
	case FormatFLAC:
		return "flac"
	case FormatMP3:
		return "mp3"
	case FormatOGG:
		return "ogg"
	default:
		return "unknown"
	}
}

// EncodeOptions 编码参数。
type EncodeOptions struct {
	// WAV / AIFF 整数位深：8、16、24、32；与 Float32 互斥。
	BitDepth int
	// Float32 写 IEEE 浮点 WAV（format tag 3）。
	Float32 bool
	// FLAC 压缩级别 0–8（默认 5）。
	FLACCompression int
}

// DefaultEncodeOptions 默认 16-bit PCM。
func DefaultEncodeOptions() EncodeOptions {
	return EncodeOptions{BitDepth: 16}
}

// Sniff 根据魔数识别格式。
func Sniff(data []byte) Format {
	if len(data) < 4 {
		return FormatUnknown
	}
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return FormatWAV
	}
	if len(data) >= 12 && string(data[0:4]) == "FORM" {
		t := string(data[8:12])
		if t == "AIFF" || t == "AIFC" {
			return FormatAIFF
		}
	}
	if string(data[0:4]) == "fLaC" {
		return FormatFLAC
	}
	if string(data[0:4]) == "OggS" {
		return FormatOGG
	}
	if sniffMP3(data) {
		return FormatMP3
	}
	return FormatUnknown
}

// Decode 自动识别并解码为 PCM。
func Decode(data []byte) (*PCM, Format, error) {
	if len(data) == 0 {
		return nil, FormatUnknown, ErrEmpty
	}
	switch Sniff(data) {
	case FormatWAV:
		pcm, err := decodeWAV(data)
		return pcm, FormatWAV, err
	case FormatAIFF:
		pcm, err := decodeAIFF(data)
		return pcm, FormatAIFF, err
	case FormatFLAC:
		pcm, err := decodeFLAC(data)
		return pcm, FormatFLAC, err
	case FormatMP3:
		pcm, err := decodeMP3(data)
		return pcm, FormatMP3, err
	case FormatOGG:
		pcm, err := decodeOGG(data)
		return pcm, FormatOGG, err
	default:
		return nil, FormatUnknown, ErrUnsupported
	}
}

// Encode 将 PCM 编码为指定格式字节。
func Encode(pcm *PCM, format Format, opts EncodeOptions) ([]byte, error) {
	if pcm == nil || pcm.ChannelCount() == 0 || pcm.Frames() == 0 {
		return nil, ErrEmpty
	}
	switch format {
	case FormatWAV:
		return encodeWAV(pcm, opts)
	case FormatAIFF:
		return encodeAIFF(pcm, opts)
	case FormatFLAC:
		return encodeFLAC(pcm, opts)
	case FormatMP3:
		return nil, ErrEncodeUnsupported
	case FormatOGG:
		return nil, ErrEncodeUnsupported
	default:
		return nil, ErrUnsupported
	}
}

// DecodeFormat 解码指定格式（跳过嗅探）。
func DecodeFormat(data []byte, format Format) (*PCM, error) {
	pcm, f, err := Decode(data)
	if err != nil {
		return nil, err
	}
	if f != format {
		return nil, ErrInvalid
	}
	return pcm, nil
}
