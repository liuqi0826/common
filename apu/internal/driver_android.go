//go:build android

package internal

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

// 通过 libaaudio.so 的 AAudio 后端（阻塞写入，无 CGO）。

const (
	aaudioFormatPCM16               = 1
	aaudioDirectionOutput           = 0
	aaudioOK                        = 0
	aaudioPerformanceModeLowLatency = 12
)

type aaudioDriver struct {
	cfg     DriverConfig
	lib     uintptr
	stream  uintptr
	mu      sync.Mutex
	started bool
	closed  bool

	builderCreate      uintptr
	builderDelete      uintptr
	builderSetDir      uintptr
	builderSetRate     uintptr
	builderSetCh       uintptr
	builderSetFmt      uintptr
	builderSetPerf     uintptr
	builderOpen        uintptr
	streamWrite        uintptr
	streamRequestStart uintptr
	streamRequestStop  uintptr
	streamClose        uintptr
	streamGetRate      uintptr
}

func openDriver(cfg DriverConfig) (Driver, error) {
	lib, err := dynOpen("libaaudio.so")
	if err != nil {
		return newNullDriver(cfg), nil
	}
	d := &aaudioDriver{cfg: cfg, lib: lib}
	sym := func(n string) uintptr {
		s, e := dynSym(lib, n)
		if e != nil {
			return 0
		}
		return s
	}
	d.builderCreate = sym("AAudio_createStreamBuilder")
	d.builderDelete = sym("AAudioStreamBuilder_delete")
	d.builderSetDir = sym("AAudioStreamBuilder_setDirection")
	d.builderSetRate = sym("AAudioStreamBuilder_setSampleRate")
	d.builderSetCh = sym("AAudioStreamBuilder_setChannelCount")
	d.builderSetFmt = sym("AAudioStreamBuilder_setFormat")
	d.builderSetPerf = sym("AAudioStreamBuilder_setPerformanceMode")
	d.builderOpen = sym("AAudioStreamBuilder_openStream")
	d.streamWrite = sym("AAudioStream_write")
	d.streamRequestStart = sym("AAudioStream_requestStart")
	d.streamRequestStop = sym("AAudioStream_requestStop")
	d.streamClose = sym("AAudioStream_close")
	d.streamGetRate = sym("AAudioStream_getSampleRate")

	if d.builderCreate == 0 || d.builderOpen == 0 {
		_ = dynClose(lib)
		return newNullDriver(cfg), nil
	}

	var builder uintptr
	if r := call1(d.builderCreate, uintptr(unsafe.Pointer(&builder))); int32(r) != aaudioOK || builder == 0 {
		_ = dynClose(lib)
		return newNullDriver(cfg), nil
	}
	call2(d.builderSetDir, builder, aaudioDirectionOutput)
	call2(d.builderSetRate, builder, uintptr(cfg.SampleRate))
	call2(d.builderSetCh, builder, uintptr(cfg.Channels))
	call2(d.builderSetFmt, builder, aaudioFormatPCM16)
	if d.builderSetPerf != 0 {
		call2(d.builderSetPerf, builder, aaudioPerformanceModeLowLatency)
	}

	var stream uintptr
	r := call2(d.builderOpen, builder, uintptr(unsafe.Pointer(&stream)))
	call1(d.builderDelete, builder)
	if int32(r) != aaudioOK || stream == 0 {
		_ = dynClose(lib)
		return newNullDriver(cfg), nil
	}
	d.stream = stream
	if d.streamGetRate != 0 {
		if sr := int(call1(d.streamGetRate, stream)); sr > 0 {
			d.cfg.SampleRate = sr
		}
	}
	return d, nil
}

func (this *aaudioDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *aaudioDriver) Channels() int   { return this.cfg.Channels }
func (this *aaudioDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
}

func (this *aaudioDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	if this.streamRequestStart != 0 {
		call1(this.streamRequestStart, this.stream)
	}
	return nil
}

func (this *aaudioDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	if this.streamRequestStop != 0 {
		call1(this.streamRequestStop, this.stream)
	}
	return nil
}

func (this *aaudioDriver) Write(samples []float32) error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	if !this.started {
		paceWrite(this.cfg, samples)
		return nil
	}
	pcm := floatToS16Android(samples)
	frames := int32(len(pcm) / this.cfg.Channels)
	r := call4(this.streamWrite, this.stream, uintptr(unsafe.Pointer(&pcm[0])), uintptr(frames), uintptr(5e9))
	if int32(r) < 0 {
		return fmt.Errorf("apu: AAudioStream_write: %d", int32(r))
	}
	return nil
}

func (this *aaudioDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	if this.streamClose != 0 {
		call1(this.streamClose, this.stream)
	}
	_ = dynClose(this.lib)
	return nil
}

func floatToS16Android(samples []float32) []int16 {
	out := make([]int16, len(samples))
	for i, s := range samples {
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		out[i] = int16(s * 32767)
	}
	return out
}
