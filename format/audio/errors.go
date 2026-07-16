package audio

import "errors"

var (
	// ErrEmpty 空输入或空 PCM。
	ErrEmpty = errors.New("format/audio: empty")
	// ErrUnsupported 不支持的格式或编码参数。
	ErrUnsupported = errors.New("format/audio: unsupported")
	// ErrInvalid 数据损坏或不符合规范。
	ErrInvalid = errors.New("format/audio: invalid data")
	// ErrEncodeUnsupported 该格式暂不支持编码（如 MP3）。
	ErrEncodeUnsupported = errors.New("format/audio: encode not supported for this format")
)
