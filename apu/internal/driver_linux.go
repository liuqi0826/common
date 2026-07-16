//go:build linux && !android

package internal

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

const (
	sndPCMStreamPlayback      = 0
	sndPCMFormatS16LE         = 2
	sndPCMAccessRWInterleaved = 3
)

type alsaDriver struct {
	cfg     DriverConfig
	lib     uintptr
	pcm     uintptr
	mu      sync.Mutex
	started bool
	closed  bool

	pcmOpen      uintptr
	pcmClose     uintptr
	pcmSetParams uintptr
	pcmWritei    uintptr
	pcmRecover   uintptr
	pcmDrain     uintptr
	pcmPrepare   uintptr
}

func openDriver(cfg DriverConfig) (Driver, error) {
	lib, err := dynOpen("libasound.so.2")
	if err != nil {
		lib, err = dynOpen("libasound.so")
	}
	if err != nil {
		return openOSSDriver(cfg)
	}

	d := &alsaDriver{cfg: cfg, lib: lib}
	if d.pcmOpen, err = dynSym(lib, "snd_pcm_open"); err != nil {
		_ = dynClose(lib)
		return openOSSDriver(cfg)
	}
	d.pcmClose, _ = dynSym(lib, "snd_pcm_close")
	d.pcmSetParams, _ = dynSym(lib, "snd_pcm_set_params")
	d.pcmWritei, _ = dynSym(lib, "snd_pcm_writei")
	d.pcmRecover, _ = dynSym(lib, "snd_pcm_recover")
	d.pcmDrain, _ = dynSym(lib, "snd_pcm_drain")
	d.pcmPrepare, _ = dynSym(lib, "snd_pcm_prepare")

	var pcm uintptr
	name := cstring("default")
	r := call4(d.pcmOpen, uintptr(unsafe.Pointer(&pcm)), uintptr(unsafe.Pointer(name)), sndPCMStreamPlayback, 0)
	if int32(r) < 0 {
		_ = dynClose(lib)
		return openOSSDriver(cfg)
	}
	d.pcm = pcm

	latencyUS := uint32(float64(cfg.BufferFrames) / float64(cfg.SampleRate) * 1e6)
	if latencyUS < 10000 {
		latencyUS = 10000
	}
	r = call7(d.pcmSetParams, pcm, sndPCMFormatS16LE, sndPCMAccessRWInterleaved,
		uintptr(cfg.Channels), uintptr(cfg.SampleRate), 1, uintptr(latencyUS))
	if int32(r) < 0 {
		call1(d.pcmClose, pcm)
		_ = dynClose(lib)
		return openOSSDriver(cfg)
	}
	return d, nil
}

func (this *alsaDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *alsaDriver) Channels() int   { return this.cfg.Channels }
func (this *alsaDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
}

func (this *alsaDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	if this.pcmPrepare != 0 {
		call1(this.pcmPrepare, this.pcm)
	}
	return nil
}

func (this *alsaDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	return nil
}

func (this *alsaDriver) Write(samples []float32) error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	if !this.started {
		paceWrite(this.cfg, samples)
		return nil
	}
	pcm16 := floatToS16(samples)
	frames := uintptr(len(pcm16) / this.cfg.Channels)
	for frames > 0 {
		n := call3(this.pcmWritei, this.pcm, uintptr(unsafe.Pointer(&pcm16[0])), frames)
		sn := int64(n)
		if sn == -32 || sn == -11 { // EPIPE / 近似 EAGAIN
			if this.pcmRecover != 0 {
				call3(this.pcmRecover, this.pcm, uintptr(uint64(n)), 1)
			}
			continue
		}
		if sn < 0 {
			return fmt.Errorf("apu: snd_pcm_writei: %d", sn)
		}
		written := int(sn) * this.cfg.Channels
		pcm16 = pcm16[written:]
		frames -= uintptr(sn)
	}
	return nil
}

func (this *alsaDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	if this.pcmDrain != 0 {
		call1(this.pcmDrain, this.pcm)
	}
	call1(this.pcmClose, this.pcm)
	_ = dynClose(this.lib)
	return nil
}

func floatToS16(samples []float32) []int16 {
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
