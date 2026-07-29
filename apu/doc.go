// Package apu 用纯 Go 实现了风格接近 Web Audio API 的音频处理图。
//
// 各平台通过动态库输出 PCM，不使用 CGO：
//
//   - Windows: WASAPI（ole32 / MMDevice / IAudioClient；失败时回退 waveOut）
//   - Linux: libasound（ALSA），失败时回退 OSS /dev/dsp
//   - macOS (darwin): OpenAL.framework
//   - Android: libaaudio.so
//   - WASM: 浏览器 Web Audio API（syscall/js）
//   - FreeBSD/NetBSD/OpenBSD: OSS
//   - iOS: 音频图可运行；设备输出需外部链接或宿主侧 sink（见 internal）
//
// 典型用法：
//
//	ctx := &apu.AudioContext{}
//	_ = ctx.Constructor()
//	osc := &apu.OscillatorNode{}
//	osc.Constructor(ctx)
//	gain := &apu.GainNode{}
//	gain.Constructor(ctx)
//	osc.Connect(gain)
//	gain.Connect(ctx.Destination())
//	ctx.Resume()
//	osc.Start(0)
//
// 文件解码见 format/audio；apu.DecodeAudioData / apu.BufferFromPCM 为薄封装。
package apu
