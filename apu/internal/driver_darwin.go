//go:build darwin && !ios

package internal

import (
	"errors"
	"sync"
	"unsafe"
)

// macOS 的 OpenAL 流式后端（入队/出队，无需渲染回调）。

const (
	alFormatMono16     = 0x1101
	alFormatStereo16   = 0x1103
	alBuffersProcessed = 0x1016
	alSourceState      = 0x1010
	alPlaying          = 0x1012
)

type openalDriver struct {
	cfg                                                                                       DriverConfig
	lib                                                                                       uintptr
	dev                                                                                       uintptr
	ctx                                                                                       uintptr
	source                                                                                    uint32
	buffers                                                                                   []uint32
	mu                                                                                        sync.Mutex
	started                                                                                   bool
	closed                                                                                    bool
	alcOpenDevice, alcCloseDevice, alcCreateContext, alcDestroyContext, alcMakeContextCurrent uintptr
	alGenSources, alDeleteSources, alGenBuffers, alDeleteBuffers                              uintptr
	alBufferData, alSourceQueueBuffers, alSourceUnqueueBuffers                                uintptr
	alSourcePlay, alSourceStop, alGetSourcei                                                  uintptr
}

func openDriver(cfg DriverConfig) (Driver, error) {
	names := []string{
		"/System/Library/Frameworks/OpenAL.framework/OpenAL",
		"OpenAL",
		"libopenal.dylib",
	}
	var lib uintptr
	var err error
	for _, n := range names {
		lib, err = dynOpen(n)
		if err == nil {
			break
		}
	}
	if err != nil {
		return newNullDriver(cfg), nil
	}

	d := &openalDriver{cfg: cfg, lib: lib}
	resolve := func(name string) uintptr {
		s, e := dynSym(lib, name)
		if e != nil {
			return 0
		}
		return s
	}
	d.alcOpenDevice = resolve("alcOpenDevice")
	d.alcCloseDevice = resolve("alcCloseDevice")
	d.alcCreateContext = resolve("alcCreateContext")
	d.alcDestroyContext = resolve("alcDestroyContext")
	d.alcMakeContextCurrent = resolve("alcMakeContextCurrent")
	d.alGenSources = resolve("alGenSources")
	d.alDeleteSources = resolve("alDeleteSources")
	d.alGenBuffers = resolve("alGenBuffers")
	d.alDeleteBuffers = resolve("alDeleteBuffers")
	d.alBufferData = resolve("alBufferData")
	d.alSourceQueueBuffers = resolve("alSourceQueueBuffers")
	d.alSourceUnqueueBuffers = resolve("alSourceUnqueueBuffers")
	d.alSourcePlay = resolve("alSourcePlay")
	d.alSourceStop = resolve("alSourceStop")
	d.alGetSourcei = resolve("alGetSourcei")

	if d.alcOpenDevice == 0 || d.alcCreateContext == 0 {
		_ = dynClose(lib)
		return newNullDriver(cfg), nil
	}

	d.dev = call1(d.alcOpenDevice, 0)
	if d.dev == 0 {
		_ = dynClose(lib)
		return newNullDriver(cfg), nil
	}
	d.ctx = call2(d.alcCreateContext, d.dev, 0)
	if d.ctx == 0 {
		call1(d.alcCloseDevice, d.dev)
		_ = dynClose(lib)
		return newNullDriver(cfg), nil
	}
	call1(d.alcMakeContextCurrent, d.ctx)

	var src uint32
	call2(d.alGenSources, 1, uintptr(unsafe.Pointer(&src)))
	d.source = src

	const nbuf = 3
	d.buffers = make([]uint32, nbuf)
	call2(d.alGenBuffers, uintptr(nbuf), uintptr(unsafe.Pointer(&d.buffers[0])))

	silent := make([]int16, cfg.BufferFrames*cfg.Channels)
	format := uint32(alFormatMono16)
	if cfg.Channels >= 2 {
		format = alFormatStereo16
	}
	for i := 0; i < nbuf; i++ {
		call5(d.alBufferData, uintptr(d.buffers[i]), uintptr(format),
			uintptr(unsafe.Pointer(&silent[0])), uintptr(len(silent)*2), uintptr(cfg.SampleRate))
		call3(d.alSourceQueueBuffers, uintptr(d.source), 1, uintptr(unsafe.Pointer(&d.buffers[i])))
	}
	return d, nil
}

func (this *openalDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *openalDriver) Channels() int   { return this.cfg.Channels }
func (this *openalDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames*len(this.buffers)) / float64(this.cfg.SampleRate)
}

func (this *openalDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	call1(this.alSourcePlay, uintptr(this.source))
	return nil
}

func (this *openalDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	call1(this.alSourceStop, uintptr(this.source))
	return nil
}

func (this *openalDriver) Write(samples []float32) error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	if !this.started {
		paceWrite(this.cfg, samples)
		return nil
	}

	format := uint32(alFormatMono16)
	if this.cfg.Channels >= 2 {
		format = alFormatStereo16
	}
	pcm := floatToS16AL(samples)

	for {
		var processed int32
		call3(this.alGetSourcei, uintptr(this.source), alBuffersProcessed, uintptr(unsafe.Pointer(&processed)))
		if processed <= 0 {
			this.mu.Unlock()
			paceWrite(DriverConfig{SampleRate: this.cfg.SampleRate, Channels: this.cfg.Channels, BufferFrames: 64}, samples[:minInt(len(samples), 64)])
			this.mu.Lock()
			if this.closed {
				return errors.New("apu: driver closed")
			}
			continue
		}
		var buf uint32
		call3(this.alSourceUnqueueBuffers, uintptr(this.source), 1, uintptr(unsafe.Pointer(&buf)))
		call5(this.alBufferData, uintptr(buf), uintptr(format),
			uintptr(unsafe.Pointer(&pcm[0])), uintptr(len(pcm)*2), uintptr(this.cfg.SampleRate))
		call3(this.alSourceQueueBuffers, uintptr(this.source), 1, uintptr(unsafe.Pointer(&buf)))

		var state int32
		call3(this.alGetSourcei, uintptr(this.source), alSourceState, uintptr(unsafe.Pointer(&state)))
		if state != alPlaying {
			call1(this.alSourcePlay, uintptr(this.source))
		}
		return nil
	}
}

func (this *openalDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	call1(this.alSourceStop, uintptr(this.source))
	call2(this.alDeleteSources, 1, uintptr(unsafe.Pointer(&this.source)))
	call2(this.alDeleteBuffers, uintptr(len(this.buffers)), uintptr(unsafe.Pointer(&this.buffers[0])))
	call1(this.alcMakeContextCurrent, 0)
	call1(this.alcDestroyContext, this.ctx)
	call1(this.alcCloseDevice, this.dev)
	_ = dynClose(this.lib)
	return nil
}

func floatToS16AL(samples []float32) []int16 {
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
