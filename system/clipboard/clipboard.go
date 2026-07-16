// Package clipboard 系统剪贴板文本读写（不依赖窗口）。
package clipboard

import "errors"

// ErrNotSupported 当前平台未实现该能力。
var ErrNotSupported = errors.New("clipboard: not supported on this platform")

// GetString 读取系统剪贴板文本。
func GetString() (string, error) {
	return platformGetString()
}

// SetString 写入系统剪贴板文本。
func SetString(s string) error {
	return platformSetString(s)
}
