package apu

import (
	"math"
	"sync"
)

// AudioBuffer 对应 Web Audio API 的 AudioBuffer（planar float32）。
type AudioBuffer struct {
	sampleRate float64
	length     int
	channels   [][]float32
}

// CreateAudioBuffer 创建静音缓冲。
func CreateAudioBuffer(numberOfChannels, length int, sampleRate float64) *AudioBuffer {
	if numberOfChannels < 1 {
		numberOfChannels = 1
	}
	if length < 0 {
		length = 0
	}
	if sampleRate <= 0 {
		sampleRate = DefaultSampleRate
	}
	chs := make([][]float32, numberOfChannels)
	for i := range chs {
		chs[i] = make([]float32, length)
	}
	return &AudioBuffer{sampleRate: sampleRate, length: length, channels: chs}
}

func (this *AudioBuffer) SampleRate() float64   { return this.sampleRate }
func (this *AudioBuffer) Length() int           { return this.length }
func (this *AudioBuffer) Duration() float64     { return float64(this.length) / this.sampleRate }
func (this *AudioBuffer) NumberOfChannels() int { return len(this.channels) }

// GetChannelData 返回可变的声道数据（planar）。
func (this *AudioBuffer) GetChannelData(channel int) []float32 {
	if channel < 0 || channel >= len(this.channels) {
		return nil
	}
	return this.channels[channel]
}

// CopyFromChannel 将缓冲声道数据拷贝到目标切片。
func (this *AudioBuffer) CopyFromChannel(destination []float32, channelNumber, bufferOffset int) {
	src := this.GetChannelData(channelNumber)
	if src == nil {
		return
	}
	if bufferOffset < 0 {
		bufferOffset = 0
	}
	n := len(destination)
	if bufferOffset+n > len(src) {
		n = len(src) - bufferOffset
	}
	if n <= 0 {
		return
	}
	copy(destination[:n], src[bufferOffset:bufferOffset+n])
}

// CopyToChannel 将源数据拷贝到缓冲声道。
func (this *AudioBuffer) CopyToChannel(source []float32, channelNumber, bufferOffset int) {
	dst := this.GetChannelData(channelNumber)
	if dst == nil {
		return
	}
	if bufferOffset < 0 {
		bufferOffset = 0
	}
	n := len(source)
	if bufferOffset+n > len(dst) {
		n = len(dst) - bufferOffset
	}
	if n <= 0 {
		return
	}
	copy(dst[bufferOffset:bufferOffset+n], source[:n])
}

// AudioBufferSourceNode 对应 Web Audio API 的 AudioBufferSourceNode。
type AudioBufferSourceNode struct {
	*nodeCore
	Buffer       *AudioBuffer
	Loop         bool
	LoopStart    float64
	LoopEnd      float64
	PlaybackRate *AudioParam
	Detune       *AudioParam

	mu      sync.Mutex
	started bool
	stopped bool
	startT  float64
	stopT   float64
	offset  float64
	readPos float64
}

func newBufferSourceNode(ctx *AudioContext) *AudioBufferSourceNode {
	return &AudioBufferSourceNode{
		nodeCore:     newNodeCore(ctx, 0, 1, ctx.channels),
		PlaybackRate: newAudioParam(1, -math.MaxFloat64, math.MaxFloat64),
		Detune:       newAudioParam(0, -4800, 4800),
		stopT:        math.Inf(1),
	}
}

func (this *AudioBufferSourceNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *AudioBufferSourceNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

// Start 开始播放。offset 为缓冲内起始位置（秒）。
func (this *AudioBufferSourceNode) Start(when, offset, duration float64) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.started {
		return
	}
	if when < 0 {
		when = 0
	}
	if offset < 0 {
		offset = 0
	}
	this.started = true
	this.startT = when
	this.offset = offset
	this.readPos = offset
	if duration > 0 {
		this.stopT = when + duration
	}
}

// Stop 在 when 时刻停止播放。
func (this *AudioBufferSourceNode) Stop(when float64) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if when < 0 {
		when = 0
	}
	this.stopT = when
}

func (this *AudioBufferSourceNode) process(out [][]float32, frames int, time float64) {
	for c := range out {
		clearFloat32(out[c][:frames])
	}

	this.mu.Lock()
	buf := this.Buffer
	started, startT, stopT := this.started, this.startT, this.stopT
	loop, loopStart, loopEnd := this.Loop, this.LoopStart, this.LoopEnd
	pos := this.readPos
	this.mu.Unlock()

	if !started || buf == nil || buf.length == 0 || len(out) == 0 {
		return
	}

	sr := this.ctx.sampleRate
	bufSR := buf.sampleRate
	dur := buf.Duration()
	if loopEnd <= 0 || loopEnd > dur {
		loopEnd = dur
	}
	if loopStart < 0 {
		loopStart = 0
	}

	for i := 0; i < frames; i++ {
		t := time + float64(i)/sr
		if t < startT || t >= stopT {
			continue
		}
		rate := this.PlaybackRate.sampleAt(t)
		detune := this.Detune.sampleAt(t)
		rate *= math.Pow(2, detune/1200)
		if rate == 0 {
			continue
		}

		if pos >= loopEnd {
			if loop {
				pos = loopStart + math.Mod(pos-loopStart, loopEnd-loopStart)
			} else {
				this.mu.Lock()
				this.stopped = true
				this.mu.Unlock()
				break
			}
		}

		idx := pos * bufSR
		i0 := int(idx)
		frac := float32(idx - float64(i0))
		for c := 0; c < len(out); c++ {
			ch := c
			if ch >= len(buf.channels) {
				if len(buf.channels) == 1 {
					ch = 0
				} else {
					continue
				}
			}
			data := buf.channels[ch]
			if i0 < 0 || i0 >= len(data) {
				continue
			}
			s0 := data[i0]
			s1 := s0
			if i0+1 < len(data) {
				s1 = data[i0+1]
			}
			out[c][i] = s0*(1-frac) + s1*frac
		}
		// playbackRate 为 1 时：1 缓冲秒对应 1 上下文秒
		pos += rate / sr
	}

	this.mu.Lock()
	this.readPos = pos
	this.mu.Unlock()
}
