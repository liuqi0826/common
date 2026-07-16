// Package imgfmt 提供主流静态图像格式的序列化与反序列化。
//
// 统一中间表示为 RGBA8（行优先、自上而下，每像素 R,G,B,A 各 1 字节）。
// 入口：
//
//	format := imgfmt.Sniff(data)
//	img, format, err := imgfmt.Decode(data)
//	out, err := imgfmt.Encode(img, imgfmt.FormatPNG, imgfmt.DefaultEncodeOptions())
//
// # 支持矩阵
//
//	格式   解码   编码
//	PNG    ✓      ✓
//	JPEG   ✓      ✓
//	GIF    ✓*     ✓（单帧）
//	BMP    ✓      ✓
//	WebP   ✓      —
//	TIFF   ✓      —
//
// * GIF 解码仅取第一帧；动画 GIF 请用 DecodeGIF。
// 无 CGO；BMP / WebP / TIFF 解码依赖 golang.org/x/image。
package imgfmt
