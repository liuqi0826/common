package apu

// 平台音频输出在 internal 包中通过动态库实现
//（WASAPI、ALSA、OpenAL、AAudio、Web Audio）。
// AudioContext 持有驱动生命周期；本文件约定底层接口说明。

// DeviceInfo 描述可枚举时的输出设备信息。
type DeviceInfo struct {
	ID   string
	Name string
}
