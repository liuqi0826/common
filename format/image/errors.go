package imgfmt

import "errors"

var (
	// ErrEmpty 空输入或空图像。
	ErrEmpty = errors.New("format/image: empty")
	// ErrUnsupported 不支持的格式或编码参数。
	ErrUnsupported = errors.New("format/image: unsupported")
	// ErrInvalid 数据损坏或不符合规范。
	ErrInvalid = errors.New("format/image: invalid data")
	// ErrEncodeUnsupported 该格式暂不支持编码。
	ErrEncodeUnsupported = errors.New("format/image: encode not supported for this format")
)
