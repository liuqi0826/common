package apu

import (
	"math"
	"sync"
)

// GainNode 对应 Web Audio API 的 GainNode。
type GainNode struct {
	*nodeCore
	Gain *AudioParam
}

func newGainNode(ctx *AudioContext) *GainNode {
	return &GainNode{
		nodeCore: newNodeCore(ctx, 1, 1, ctx.channels),
		Gain:     newAudioParam(1, -math.MaxFloat64, math.MaxFloat64),
	}
}

func (this *GainNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *GainNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

func (this *GainNode) process(out [][]float32, frames int, time float64) {
	in := this.pullInputs(frames, time)
	ch := len(out)
	if ch == 0 {
		return
	}
	sr := this.ctx.sampleRate
	gains := make([]float64, frames)
	this.Gain.fill(gains, time, sr)
	for i := 0; i < frames; i++ {
		g := float32(gains[i])
		for c := 0; c < ch; c++ {
			ic := c
			if ic >= len(in) {
				if len(in) == 1 {
					ic = 0
				} else {
					out[c][i] = 0
					continue
				}
			}
			out[c][i] = in[ic][i] * g
		}
	}
}

// OscillatorNode 对应 Web Audio API 的 OscillatorNode。
type OscillatorNode struct {
	*nodeCore
	Type      OscillatorType
	Frequency *AudioParam
	Detune    *AudioParam

	mu      sync.Mutex
	started bool
	stopped bool
	startT  float64
	stopT   float64
	phase   float64
}

func newOscillatorNode(ctx *AudioContext) *OscillatorNode {
	return &OscillatorNode{
		nodeCore:  newNodeCore(ctx, 0, 1, 1),
		Type:      OscillatorSine,
		Frequency: newAudioParam(440, -math.MaxFloat64, math.MaxFloat64),
		Detune:    newAudioParam(0, -4800, 4800),
		stopT:     math.Inf(1),
	}
}

func (this *OscillatorNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *OscillatorNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

// Start 在 when（上下文秒）启动振荡器；when<=0 表示立即开始。
func (this *OscillatorNode) Start(when float64) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.started {
		return
	}
	if when < 0 {
		when = 0
	}
	this.started = true
	this.startT = when
}

// Stop 在 when 时刻停止振荡器。
func (this *OscillatorNode) Stop(when float64) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if when < 0 {
		when = 0
	}
	this.stopT = when
}

func (this *OscillatorNode) process(out [][]float32, frames int, time float64) {
	this.mu.Lock()
	started, startT, stopT, typ := this.started, this.startT, this.stopT, this.Type
	phase := this.phase
	this.mu.Unlock()

	for c := range out {
		clearFloat32(out[c][:frames])
	}
	if !started || len(out) == 0 {
		return
	}

	sr := this.ctx.sampleRate
	freqs := make([]float64, frames)
	detunes := make([]float64, frames)
	this.Frequency.fill(freqs, time, sr)
	this.Detune.fill(detunes, time, sr)
	for i := 0; i < frames; i++ {
		t := time + float64(i)/sr
		if t < startT || t >= stopT {
			continue
		}
		f := freqs[i] * math.Pow(2, detunes[i]/1200)
		inc := f / sr
		s := oscSample(typ, phase)
		phase += inc
		if phase >= 1 {
			phase -= math.Floor(phase)
		}
		v := float32(s)
		for c := range out {
			out[c][i] = v
		}
	}

	this.mu.Lock()
	this.phase = phase
	if time+float64(frames)/sr >= stopT {
		this.stopped = true
	}
	this.mu.Unlock()
}

func oscSample(typ OscillatorType, phase float64) float64 {
	switch typ {
	case OscillatorSquare:
		if phase < 0.5 {
			return 1
		}
		return -1
	case OscillatorSawtooth:
		return 2*phase - 1
	case OscillatorTriangle:
		if phase < 0.5 {
			return 4*phase - 1
		}
		return 3 - 4*phase
	default: // 正弦
		return math.Sin(2 * math.Pi * phase)
	}
}

// AudioDestinationNode 对应 Web Audio API 的 AudioDestinationNode。
type AudioDestinationNode struct {
	*nodeCore
	maxChannels int
}

func newDestinationNode(ctx *AudioContext, channels int) *AudioDestinationNode {
	return &AudioDestinationNode{
		nodeCore:    newNodeCore(ctx, 1, 0, channels),
		maxChannels: channels,
	}
}

func (this *AudioDestinationNode) MaxChannelCount() int { return this.maxChannels }

func (this *AudioDestinationNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *AudioDestinationNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

func (this *AudioDestinationNode) process(out [][]float32, frames int, time float64) {
	in := this.pullInputs(frames, time)
	ch := len(out)
	for c := 0; c < ch; c++ {
		ic := c
		if ic >= len(in) {
			if len(in) == 1 {
				ic = 0
			} else {
				clearFloat32(out[c][:frames])
				continue
			}
		}
		copyFloat32(out[c][:frames], in[ic][:frames])
	}
}
