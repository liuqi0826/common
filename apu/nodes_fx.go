package apu

import (
	"math"
)

// BiquadFilterNode 对应 Web Audio API 的 BiquadFilterNode。
type BiquadFilterNode struct {
	*nodeCore
	Type      BiquadFilterType
	Frequency *AudioParam
	Detune    *AudioParam
	Q         *AudioParam
	Gain      *AudioParam

	x1, x2 []float64
	y1, y2 []float64
}

func newBiquadFilterNode(ctx *AudioContext) *BiquadFilterNode {
	ch := ctx.channels
	return &BiquadFilterNode{
		nodeCore:  newNodeCore(ctx, 1, 1, ch),
		Type:      FilterLowpass,
		Frequency: newAudioParam(350, 0, ctx.sampleRate/2),
		Detune:    newAudioParam(0, -4800, 4800),
		Q:         newAudioParam(1, 0.0001, 1000),
		Gain:      newAudioParam(0, -40, 40),
		x1:        make([]float64, ch),
		x2:        make([]float64, ch),
		y1:        make([]float64, ch),
		y2:        make([]float64, ch),
	}
}

func (this *BiquadFilterNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *BiquadFilterNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

func (this *BiquadFilterNode) process(out [][]float32, frames int, time float64) {
	in := this.pullInputs(frames, time)
	ch := len(out)
	if len(this.x1) < ch {
		this.x1 = make([]float64, ch)
		this.x2 = make([]float64, ch)
		this.y1 = make([]float64, ch)
		this.y2 = make([]float64, ch)
	}
	sr := this.ctx.sampleRate
	for i := 0; i < frames; i++ {
		t := time + float64(i)/sr
		freq := this.Frequency.sampleAt(t) * math.Pow(2, this.Detune.sampleAt(t)/1200)
		q := this.Q.sampleAt(t)
		g := this.Gain.sampleAt(t)
		b0, b1, b2, a0, a1, a2 := biquadCoeffs(this.Type, freq, q, g, sr)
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
			x0 := float64(in[ic][i])
			y0 := (b0*x0 + b1*this.x1[c] + b2*this.x2[c] - a1*this.y1[c] - a2*this.y2[c]) / a0
			this.x2[c] = this.x1[c]
			this.x1[c] = x0
			this.y2[c] = this.y1[c]
			this.y1[c] = y0
			out[c][i] = float32(y0)
		}
	}
}

func biquadCoeffs(typ BiquadFilterType, freq, Q, gainDB, sampleRate float64) (b0, b1, b2, a0, a1, a2 float64) {
	if freq <= 0 {
		freq = 1
	}
	if Q <= 0 {
		Q = 0.0001
	}
	w0 := 2 * math.Pi * freq / sampleRate
	cos := math.Cos(w0)
	sin := math.Sin(w0)
	alpha := sin / (2 * Q)
	A := math.Pow(10, gainDB/40)

	switch typ {
	case FilterHighpass:
		b0 = (1 + cos) / 2
		b1 = -(1 + cos)
		b2 = (1 + cos) / 2
		a0 = 1 + alpha
		a1 = -2 * cos
		a2 = 1 - alpha
	case FilterBandpass:
		b0 = alpha
		b1 = 0
		b2 = -alpha
		a0 = 1 + alpha
		a1 = -2 * cos
		a2 = 1 - alpha
	case FilterNotch:
		b0 = 1
		b1 = -2 * cos
		b2 = 1
		a0 = 1 + alpha
		a1 = -2 * cos
		a2 = 1 - alpha
	case FilterAllpass:
		b0 = 1 - alpha
		b1 = -2 * cos
		b2 = 1 + alpha
		a0 = 1 + alpha
		a1 = -2 * cos
		a2 = 1 - alpha
	case FilterPeaking:
		b0 = 1 + alpha*A
		b1 = -2 * cos
		b2 = 1 - alpha*A
		a0 = 1 + alpha/A
		a1 = -2 * cos
		a2 = 1 - alpha/A
	case FilterLowshelf:
		twoSqrtAAlpha := 2 * math.Sqrt(A) * alpha
		b0 = A * ((A + 1) - (A-1)*cos + twoSqrtAAlpha)
		b1 = 2 * A * ((A - 1) - (A+1)*cos)
		b2 = A * ((A + 1) - (A-1)*cos - twoSqrtAAlpha)
		a0 = (A + 1) + (A-1)*cos + twoSqrtAAlpha
		a1 = -2 * ((A - 1) + (A+1)*cos)
		a2 = (A + 1) + (A-1)*cos - twoSqrtAAlpha
	case FilterHighshelf:
		twoSqrtAAlpha := 2 * math.Sqrt(A) * alpha
		b0 = A * ((A + 1) + (A-1)*cos + twoSqrtAAlpha)
		b1 = -2 * A * ((A - 1) + (A+1)*cos)
		b2 = A * ((A + 1) + (A-1)*cos - twoSqrtAAlpha)
		a0 = (A + 1) - (A-1)*cos + twoSqrtAAlpha
		a1 = 2 * ((A - 1) - (A+1)*cos)
		a2 = (A + 1) - (A-1)*cos - twoSqrtAAlpha
	default: // 低通
		b0 = (1 - cos) / 2
		b1 = 1 - cos
		b2 = (1 - cos) / 2
		a0 = 1 + alpha
		a1 = -2 * cos
		a2 = 1 - alpha
	}
	return
}

// DelayNode 对应 Web Audio API 的 DelayNode。
type DelayNode struct {
	*nodeCore
	DelayTime *AudioParam
	maxDelay  float64
	buf       [][]float32
	writePos  int
}

func newDelayNode(ctx *AudioContext, maxDelayTime float64) *DelayNode {
	if maxDelayTime <= 0 {
		maxDelayTime = 1
	}
	if maxDelayTime > 180 {
		maxDelayTime = 180
	}
	maxSamples := int(maxDelayTime*ctx.sampleRate) + 1
	ch := ctx.channels
	buf := make([][]float32, ch)
	for i := range buf {
		buf[i] = make([]float32, maxSamples)
	}
	return &DelayNode{
		nodeCore:  newNodeCore(ctx, 1, 1, ch),
		DelayTime: newAudioParam(0, 0, maxDelayTime),
		maxDelay:  maxDelayTime,
		buf:       buf,
	}
}

func (this *DelayNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *DelayNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

func (this *DelayNode) process(out [][]float32, frames int, time float64) {
	in := this.pullInputs(frames, time)
	ch := len(out)
	if len(this.buf) < ch {
		for len(this.buf) < ch {
			this.buf = append(this.buf, make([]float32, len(this.buf[0])))
		}
	}
	sr := this.ctx.sampleRate
	bufLen := len(this.buf[0])
	for i := 0; i < frames; i++ {
		t := time + float64(i)/sr
		delay := this.DelayTime.sampleAt(t)
		if delay < 0 {
			delay = 0
		}
		if delay > this.maxDelay {
			delay = this.maxDelay
		}
		delaySamples := delay * sr
		readPos := float64(this.writePos) - delaySamples
		for readPos < 0 {
			readPos += float64(bufLen)
		}
		i0 := int(readPos) % bufLen
		i1 := (i0 + 1) % bufLen
		frac := float32(readPos - float64(int(readPos)))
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
			this.buf[c][this.writePos] = in[ic][i]
			s0 := this.buf[c][i0]
			s1 := this.buf[c][i1]
			out[c][i] = s0*(1-frac) + s1*frac
		}
		this.writePos++
		if this.writePos >= bufLen {
			this.writePos = 0
		}
	}
}

// StereoPannerNode 对应 Web Audio API 的 StereoPannerNode。
type StereoPannerNode struct {
	*nodeCore
	Pan *AudioParam
}

func newStereoPannerNode(ctx *AudioContext) *StereoPannerNode {
	return &StereoPannerNode{
		nodeCore: newNodeCore(ctx, 1, 1, 2),
		Pan:      newAudioParam(0, -1, 1),
	}
}

func (this *StereoPannerNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *StereoPannerNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

func (this *StereoPannerNode) process(out [][]float32, frames int, time float64) {
	in := this.pullInputs(frames, time)
	if len(out) == 0 {
		return
	}
	sr := this.ctx.sampleRate
	for i := 0; i < frames; i++ {
		pan := this.Pan.sampleAt(time + float64(i)/sr)
		if pan < -1 {
			pan = -1
		}
		if pan > 1 {
			pan = 1
		}
		// 等功率声像
		x := (pan + 1) / 2 // 映射到 0..1
		gainL := float32(math.Cos(x * math.Pi / 2))
		gainR := float32(math.Sin(x * math.Pi / 2))

		var mono float32
		if len(in) >= 2 {
			mono = 0.5 * (in[0][i] + in[1][i])
		} else if len(in) == 1 {
			mono = in[0][i]
		}
		if len(out) >= 2 {
			out[0][i] = mono * gainL
			out[1][i] = mono * gainR
			for c := 2; c < len(out); c++ {
				out[c][i] = 0
			}
		} else {
			out[0][i] = mono * (gainL + gainR) * 0.5
		}
	}
}

// AnalyserNode 对应 Web Audio API AnalyserNode 的子集。
type AnalyserNode struct {
	*nodeCore
	FFTSize               int
	MinDecibels           float64
	MaxDecibels           float64
	SmoothingTimeConstant float64

	timeBuf []float32
	write   int
}

func newAnalyserNode(ctx *AudioContext) *AnalyserNode {
	fft := 2048
	return &AnalyserNode{
		nodeCore:              newNodeCore(ctx, 1, 1, ctx.channels),
		FFTSize:               fft,
		MinDecibels:           -100,
		MaxDecibels:           -30,
		SmoothingTimeConstant: 0.8,
		timeBuf:               make([]float32, fft),
	}
}

func (this *AnalyserNode) Connect(destination AudioNode, outputInputIndex ...int) AudioNode {
	out, in := connectPorts(outputInputIndex)
	return this.connect(this, destination, out, in)
}

func (this *AnalyserNode) Disconnect(destination AudioNode) { this.disconnect(destination) }

func (this *AnalyserNode) FrequencyBinCount() int { return this.FFTSize / 2 }

func (this *AnalyserNode) process(out [][]float32, frames int, time float64) {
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
	// 为分析器捕获单声道
	if len(in) > 0 {
		if len(this.timeBuf) != this.FFTSize {
			this.timeBuf = make([]float32, this.FFTSize)
			this.write = 0
		}
		for i := 0; i < frames; i++ {
			this.timeBuf[this.write] = in[0][i]
			this.write++
			if this.write >= len(this.timeBuf) {
				this.write = 0
			}
		}
	}
}

// GetFloatTimeDomainData 将时域波形拷贝到 dst。
func (this *AnalyserNode) GetFloatTimeDomainData(dst []float32) {
	if len(this.timeBuf) == 0 {
		return
	}
	size := len(this.timeBuf)
	for i := 0; i < len(dst) && i < size; i++ {
		idx := (this.write + i) % size
		dst[i] = this.timeBuf[idx]
	}
}
