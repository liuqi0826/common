// Package audio 提供主流音频格式的序列化与反序列化。
//
// 统一中间表示为 planar float32 PCM（约 [-1, 1]）。入口：
//
//	format := audio.Sniff(data)
//	pcm, format, err := audio.Decode(data)
//	out, err := audio.Encode(pcm, audio.FormatWAV, audio.DefaultEncodeOptions())
//
// # 支持矩阵
//
//	格式   解码   编码
//	WAV    ✓      ✓（8/16/24/32-bit PCM、float32）
//	AIFF   ✓      ✓（8/16/24/32-bit PCM）
//	FLAC   ✓      —
//	MP3    ✓      —
//	OGG    ✓      —
//
// MP3 / OGG 解码依赖纯 Go 库（go-mp3、oggvorbis）；FLAC 解码依赖 mewkiz/flac。
// 无 CGO，与 apu 播放层解耦；可将 Decode 结果再填入 apu.AudioBuffer。
package audio
