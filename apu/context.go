package apu

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/liuqi0826/common/apu/internal"
)

// ContextOptions 用于配置新建的 AudioContext。
type ContextOptions struct {
	SampleRate   float64
	Channels     int
	BufferFrames int
	LatencyHint  string
}

// AudioContext 对应 Web Audio API 的 AudioContext / BaseAudioContext。
type AudioContext struct {
	sampleRate   float64
	channels     int
	bufferFrames int

	mu        sync.Mutex
	state     ContextState
	frameTime int64 // 已渲染的采样帧数
	dest      *AudioDestinationNode

	driver    internal.Driver
	player    *Player
	rendering int32
}

// CreateAudioContext 创建并打开平台音频设备（在 Resume 之前处于暂停状态）。
func CreateAudioContext(opts ...ContextOptions) (*AudioContext, error) {
	o := ContextOptions{
		SampleRate:   DefaultSampleRate,
		Channels:     DefaultChannels,
		BufferFrames: DefaultBufferFrames,
		LatencyHint:  DefaultLatencyHint,
	}
	if len(opts) > 0 {
		if opts[0].SampleRate > 0 {
			o.SampleRate = opts[0].SampleRate
		}
		if opts[0].Channels > 0 {
			o.Channels = opts[0].Channels
		}
		if opts[0].BufferFrames > 0 {
			o.BufferFrames = opts[0].BufferFrames
		}
		if opts[0].LatencyHint != "" {
			o.LatencyHint = opts[0].LatencyHint
		}
	}

	drv, err := internal.OpenDriver(internal.DriverConfig{
		SampleRate:   int(o.SampleRate),
		Channels:     o.Channels,
		BufferFrames: o.BufferFrames,
	})
	if err != nil {
		return nil, err
	}

	// 若后端报告了实际设备采样率/声道数，则优先采用。
	if sr := drv.SampleRate(); sr > 0 {
		o.SampleRate = float64(sr)
	}
	if ch := drv.Channels(); ch > 0 {
		o.Channels = ch
	}

	ctx := &AudioContext{
		sampleRate:   o.SampleRate,
		channels:     o.Channels,
		bufferFrames: o.BufferFrames,
		state:        StateSuspended,
		driver:       drv,
	}
	ctx.dest = newDestinationNode(ctx, o.Channels)
	ctx.player = newPlayer(ctx)
	return ctx, nil
}

// SampleRate 返回上下文采样率（Hz）。
func (this *AudioContext) SampleRate() float64 { return this.sampleRate }

// CurrentTime 返回当前硬件呈现时间（秒）。
func (this *AudioContext) CurrentTime() float64 {
	return float64(atomic.LoadInt64(&this.frameTime)) / this.sampleRate
}

// Destination 返回音频图的终点节点。
func (this *AudioContext) Destination() *AudioDestinationNode { return this.dest }

// State 返回上下文生命周期状态。
func (this *AudioContext) State() ContextState {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.state
}

// BaseLatency 近似 BaseAudioContext.baseLatency（秒）。
func (this *AudioContext) BaseLatency() float64 {
	return float64(this.bufferFrames) / this.sampleRate
}

// OutputLatency 近似 AudioContext.outputLatency（秒）。
func (this *AudioContext) OutputLatency() float64 {
	if this.driver == nil {
		return 0
	}
	return this.driver.Latency()
}

// Resume 开始音频渲染与设备输出。
func (this *AudioContext) Resume() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.state == StateClosed {
		return errors.New("apu: context closed")
	}
	if this.state == StateRunning {
		return nil
	}
	if err := this.driver.Start(); err != nil {
		return err
	}
	this.player.start()
	this.state = StateRunning
	return nil
}

// Suspend 暂停音频渲染。
func (this *AudioContext) Suspend() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.state != StateRunning {
		return nil
	}
	this.player.stop()
	_ = this.driver.Stop()
	this.state = StateSuspended
	return nil
}

// Close 释放音频设备。
func (this *AudioContext) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.state == StateClosed {
		return nil
	}
	this.player.stop()
	err := this.driver.Close()
	this.state = StateClosed
	return err
}

// CreateGain 创建 GainNode。
func (this *AudioContext) CreateGain() *GainNode { return newGainNode(this) }

// CreateOscillator 创建 OscillatorNode。
func (this *AudioContext) CreateOscillator() *OscillatorNode { return newOscillatorNode(this) }

// CreateBuffer 创建 AudioBuffer。
func (this *AudioContext) CreateBuffer(numberOfChannels, length int, sampleRate float64) *AudioBuffer {
	if sampleRate <= 0 {
		sampleRate = this.sampleRate
	}
	return CreateAudioBuffer(numberOfChannels, length, sampleRate)
}

// CreateBufferSource 创建 AudioBufferSourceNode。
func (this *AudioContext) CreateBufferSource() *AudioBufferSourceNode {
	return newBufferSourceNode(this)
}

// CreateBiquadFilter 创建 BiquadFilterNode。
func (this *AudioContext) CreateBiquadFilter() *BiquadFilterNode {
	return newBiquadFilterNode(this)
}

// CreateDelay 创建 DelayNode。
func (this *AudioContext) CreateDelay(maxDelayTime float64) *DelayNode {
	return newDelayNode(this, maxDelayTime)
}

// CreateStereoPanner 创建 StereoPannerNode。
func (this *AudioContext) CreateStereoPanner() *StereoPannerNode {
	return newStereoPannerNode(this)
}

// CreateAnalyser 创建 AnalyserNode。
func (this *AudioContext) CreateAnalyser() *AnalyserNode {
	return newAnalyserNode(this)
}

// DecodeAudioData 将音频文件字节解码为 AudioBuffer。
func (this *AudioContext) DecodeAudioData(data []byte) (*AudioBuffer, error) {
	return DecodeAudioData(data)
}

func (this *AudioContext) renderQuantum(out [][]float32, frames int) {
	if !atomic.CompareAndSwapInt32(&this.rendering, 0, 1) {
		for ch := range out {
			clearFloat32(out[ch][:frames])
		}
		return
	}
	defer atomic.StoreInt32(&this.rendering, 0)

	t := this.CurrentTime()
	this.dest.process(out, frames, t)
	atomic.AddInt64(&this.frameTime, int64(frames))
}

// Sleep 是示例用的简易延时辅助函数。
func Sleep(d time.Duration) { time.Sleep(d) }
