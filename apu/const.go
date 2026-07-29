package apu

// ContextState 对应 Web Audio API 中 BaseAudioContext.state。
type ContextState int

const (
	StateSuspended ContextState = iota
	StateRunning
	StateClosed
)

func (this ContextState) String() string {
	switch this {
	case StateSuspended:
		return "suspended"
	case StateRunning:
		return "running"
	case StateClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// ChannelCountMode 对应 AudioNode.channelCountMode。
type ChannelCountMode int

const (
	ChannelCountMax ChannelCountMode = iota
	ChannelCountClampedMax
	ChannelCountExplicit
)

// ChannelInterpretation 对应 AudioNode.channelInterpretation。
type ChannelInterpretation int

const (
	ChannelSpeakers ChannelInterpretation = iota
	ChannelDiscrete
)

// OscillatorType 对应 OscillatorNode.type。
type OscillatorType int

const (
	OscillatorSine OscillatorType = iota
	OscillatorSquare
	OscillatorSawtooth
	OscillatorTriangle
	OscillatorCustom
)

func (this OscillatorType) String() string {
	switch this {
	case OscillatorSine:
		return "sine"
	case OscillatorSquare:
		return "square"
	case OscillatorSawtooth:
		return "sawtooth"
	case OscillatorTriangle:
		return "triangle"
	case OscillatorCustom:
		return "custom"
	default:
		return "unknown"
	}
}

// BiquadFilterType 对应 BiquadFilterNode.type。
type BiquadFilterType int

const (
	FilterLowpass BiquadFilterType = iota
	FilterHighpass
	FilterBandpass
	FilterNotch
	FilterAllpass
	FilterPeaking
	FilterLowshelf
	FilterHighshelf
)

// OverSampleType 对应 WaveShaperNode.oversample。
type OverSampleType int

const (
	OverSampleNone OverSampleType = iota
	OverSample2x
	OverSample4x
)

// DistanceModelType 对应 PannerNode.distanceModel。
type DistanceModelType int

const (
	DistanceLinear DistanceModelType = iota
	DistanceInverse
	DistanceExponential
)

// PanningModelType 对应 PannerNode.panningModel。
type PanningModelType int

const (
	PanningEqualPower PanningModelType = iota
	PanningHRTF
)

// 未指定选项时 AudioContext.Constructor 使用的默认参数。
const (
	DefaultSampleRate   = 44100.0
	DefaultChannels     = 2
	DefaultBufferFrames = 2048
	DefaultLatencyHint  = "interactive"
)
