//go:build ios

package internal

// iOS 纯 Go 构建在无外部链接时无法使用 cgo_import_dynamic。
// 音频图渲染仍可用；设备 I/O 可通过应用提供的 sink，
// 或以外部链接模式对接 AudioToolbox 重新构建。
func openDriver(cfg DriverConfig) (Driver, error) {
	return newNullDriver(cfg), nil
}
