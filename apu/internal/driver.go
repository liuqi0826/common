package internal

import "time"

// DriverConfig 描述期望的输出流参数。
type DriverConfig struct {
	SampleRate   int
	Channels     int
	BufferFrames int
}

// Driver 是平台 PCM 输出后端（交错 float32，范围 [-1, 1]）。
type Driver interface {
	SampleRate() int
	Channels() int
	Latency() float64 // 秒
	Start() error
	Stop() error
	Write(samples []float32) error
	Close() error
}

// OpenDriver 打开平台默认音频输出设备。
func OpenDriver(cfg DriverConfig) (Driver, error) {
	if cfg.SampleRate <= 0 {
		cfg.SampleRate = 44100
	}
	if cfg.Channels <= 0 {
		cfg.Channels = 2
	}
	if cfg.BufferFrames <= 0 {
		cfg.BufferFrames = 1024
	}
	return openDriver(cfg)
}

// paceWrite 按样本时长休眠，供后端无法真正输出时使用。
func paceWrite(cfg DriverConfig, samples []float32) {
	frames := len(samples) / cfg.Channels
	if frames <= 0 || cfg.SampleRate <= 0 {
		return
	}
	d := time.Duration(float64(frames) / float64(cfg.SampleRate) * float64(time.Second))
	time.Sleep(d)
}
