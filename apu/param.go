package apu

import (
	"math"
	"sync"
)

// AudioParam 对应 Web Audio API 的 AudioParam 接口。
type AudioParam struct {
	mu sync.Mutex

	defaultValue float64
	minValue     float64
	maxValue     float64
	value        float64

	events []paramEvent
}

type paramEventKind int

const (
	paramSetValue paramEventKind = iota
	paramLinearRamp
	paramExponentialRamp
	paramSetTarget
	paramSetCurve
)

type paramEvent struct {
	kind      paramEventKind
	value     float64
	time      float64
	timeConst float64
	duration  float64
	curve     []float64
}

func newAudioParam(def, min, max float64) *AudioParam {
	return &AudioParam{
		defaultValue: def,
		minValue:     min,
		maxValue:     max,
		value:        def,
	}
}

func (this *AudioParam) DefaultValue() float64 { return this.defaultValue }
func (this *AudioParam) MinValue() float64     { return this.minValue }
func (this *AudioParam) MaxValue() float64     { return this.maxValue }

func (this *AudioParam) Value() float64 {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.value
}

func (this *AudioParam) SetValue(v float64) {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.value = clamp(v, this.minValue, this.maxValue)
	this.events = nil
}

func (this *AudioParam) SetValueAtTime(value, when float64) *AudioParam {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.insertEvent(paramEvent{kind: paramSetValue, value: clamp(value, this.minValue, this.maxValue), time: when})
	return this
}

func (this *AudioParam) LinearRampToValueAtTime(value, when float64) *AudioParam {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.insertEvent(paramEvent{kind: paramLinearRamp, value: clamp(value, this.minValue, this.maxValue), time: when})
	return this
}

func (this *AudioParam) ExponentialRampToValueAtTime(value, when float64) *AudioParam {
	this.mu.Lock()
	defer this.mu.Unlock()
	if value == 0 {
		value = math.SmallestNonzeroFloat64
	}
	this.insertEvent(paramEvent{kind: paramExponentialRamp, value: clamp(value, this.minValue, this.maxValue), time: when})
	return this
}

func (this *AudioParam) SetTargetAtTime(target, startTime, timeConstant float64) *AudioParam {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.insertEvent(paramEvent{
		kind:      paramSetTarget,
		value:     clamp(target, this.minValue, this.maxValue),
		time:      startTime,
		timeConst: timeConstant,
	})
	return this
}

func (this *AudioParam) SetValueCurveAtTime(values []float64, startTime, duration float64) *AudioParam {
	this.mu.Lock()
	defer this.mu.Unlock()
	curve := make([]float64, len(values))
	copy(curve, values)
	this.insertEvent(paramEvent{kind: paramSetCurve, time: startTime, duration: duration, curve: curve})
	return this
}

func (this *AudioParam) CancelScheduledValues(startTime float64) *AudioParam {
	this.mu.Lock()
	defer this.mu.Unlock()
	n := 0
	for _, e := range this.events {
		if e.time < startTime {
			this.events[n] = e
			n++
		}
	}
	this.events = this.events[:n]
	return this
}

func (this *AudioParam) insertEvent(e paramEvent) {
	i := 0
	for i < len(this.events) && this.events[i].time <= e.time {
		i++
	}
	this.events = append(this.events, paramEvent{})
	copy(this.events[i+1:], this.events[i:])
	this.events[i] = e
}

func (this *AudioParam) sampleAt(t float64) float64 {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.sampleAtLocked(t)
}

func (this *AudioParam) sampleAtLocked(t float64) float64 {
	v := this.value
	if len(this.events) == 0 {
		return v
	}

	var prevIdx = -1
	var nextIdx = -1
	for i := range this.events {
		if this.events[i].time <= t {
			prevIdx = i
		} else {
			nextIdx = i
			break
		}
	}
	if prevIdx < 0 {
		return v
	}

	prev := &this.events[prevIdx]
	startV := this.intrinsicValueAt(prevIdx)

	switch prev.kind {
	case paramSetValue:
		v = prev.value
		if nextIdx >= 0 {
			next := &this.events[nextIdx]
			switch next.kind {
			case paramLinearRamp:
				if next.time > prev.time {
					frac := (t - prev.time) / (next.time - prev.time)
					v = prev.value + (next.value-prev.value)*frac
				}
			case paramExponentialRamp:
				if next.time > prev.time && prev.value != 0 && next.value != 0 {
					frac := (t - prev.time) / (next.time - prev.time)
					v = prev.value * math.Pow(next.value/prev.value, frac)
				}
			}
		}
	case paramLinearRamp, paramExponentialRamp:
		v = prev.value
	case paramSetTarget:
		dt := t - prev.time
		if prev.timeConst > 0 {
			v = prev.value + (startV-prev.value)*math.Exp(-dt/prev.timeConst)
		} else {
			v = prev.value
		}
	case paramSetCurve:
		if prev.duration > 0 && len(prev.curve) > 0 {
			frac := (t - prev.time) / prev.duration
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			idx := frac * float64(len(prev.curve)-1)
			i0 := int(idx)
			if i0 >= len(prev.curve)-1 {
				v = prev.curve[len(prev.curve)-1]
			} else {
				f := idx - float64(i0)
				v = prev.curve[i0]*(1-f) + prev.curve[i0+1]*f
			}
		}
	}

	v = clamp(v, this.minValue, this.maxValue)
	this.value = v
	return v
}

func (this *AudioParam) intrinsicValueAt(idx int) float64 {
	v := this.defaultValue
	for i := 0; i < idx; i++ {
		e := &this.events[i]
		switch e.kind {
		case paramSetValue, paramLinearRamp, paramExponentialRamp:
			v = e.value
		case paramSetCurve:
			if len(e.curve) > 0 {
				v = e.curve[len(e.curve)-1]
			}
		}
	}
	return v
}

// fill 以采样精确方式填充自动化曲线；无事件时走常量快路径。
func (this *AudioParam) fill(dst []float64, startTime, sampleRate float64) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if len(this.events) == 0 {
		v := this.value
		for i := range dst {
			dst[i] = v
		}
		return
	}
	for i := range dst {
		dst[i] = this.sampleAtLocked(startTime + float64(i)/sampleRate)
	}
}
