//go:build js && wasm

package internal

import (
	"errors"
	"sync"
	"syscall/js"
)

// WASM 后端通过 syscall/js 驱动浏览器 Web Audio API（无 CGO）。
type wasmDriver struct {
	cfg     DriverConfig
	mu      sync.Mutex
	started bool
	closed  bool

	audioCtx  js.Value
	processor js.Value
	gain      js.Value

	queue   []float32
	queueMu sync.Mutex
}

func openDriver(cfg DriverConfig) (Driver, error) {
	global := js.Global()
	acCtor := global.Get("AudioContext")
	if acCtor.IsUndefined() {
		acCtor = global.Get("webkitAudioContext")
	}
	if acCtor.IsUndefined() {
		return nil, errors.New("apu: Web Audio API unavailable")
	}

	opts := js.Global().Get("Object").New()
	opts.Set("sampleRate", cfg.SampleRate)
	audioCtx := acCtor.New(opts)
	sr := audioCtx.Get("sampleRate").Int()
	if sr > 0 {
		cfg.SampleRate = sr
	}

	// ScriptProcessorNode 保持与原生后端类似的连续拉取模型。
	bufSize := cfg.BufferFrames
	if bufSize < 256 {
		bufSize = 256
	}
	// 将缓冲大小钳制为 2 的幂以适配 ScriptProcessor
	for _, p := range []int{256, 512, 1024, 2048, 4096, 8192, 16384} {
		if bufSize <= p {
			bufSize = p
			break
		}
		bufSize = 16384
	}
	cfg.BufferFrames = bufSize

	proc := audioCtx.Call("createScriptProcessor", bufSize, 0, cfg.Channels)
	gain := audioCtx.Call("createGain")
	gain.Get("gain").Set("value", 1)
	proc.Call("connect", gain)
	gain.Call("connect", audioCtx.Get("destination"))

	d := &wasmDriver{
		cfg:       cfg,
		audioCtx:  audioCtx,
		processor: proc,
		gain:      gain,
	}

	handler := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		evt := args[0]
		outBuf := evt.Get("outputBuffer")
		frames := outBuf.Get("length").Int()
		chs := outBuf.Get("numberOfChannels").Int()

		need := frames * chs
		tmp := make([]float32, need)
		d.queueMu.Lock()
		n := copy(tmp, d.queue)
		if n < len(d.queue) {
			d.queue = d.queue[n:]
		} else {
			d.queue = d.queue[:0]
		}
		d.queueMu.Unlock()

		for c := 0; c < chs; c++ {
			chData := outBuf.Call("getChannelData", c)
			for i := 0; i < frames; i++ {
				idx := i*chs + c
				var v float64
				if idx < n {
					v = float64(tmp[idx])
				}
				chData.SetIndex(i, v)
			}
		}
		return nil
	})
	proc.Set("onaudioprocess", handler)
	return d, nil
}

func (this *wasmDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *wasmDriver) Channels() int   { return this.cfg.Channels }
func (this *wasmDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
}

func (this *wasmDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	p := this.audioCtx.Call("resume")
	if p.Truthy() {
		// Promise：发起后不等待
	}
	return nil
}

func (this *wasmDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	_ = this.audioCtx.Call("suspend")
	return nil
}

func (this *wasmDriver) Write(samples []float32) error {
	this.mu.Lock()
	started := this.started
	closed := this.closed
	cfg := this.cfg
	this.mu.Unlock()
	if closed {
		return errors.New("apu: driver closed")
	}
	if !started {
		paceWrite(cfg, samples)
		return nil
	}

	// 队列超过约 3 个缓冲量子时等待消费，形成背压，避免忙等占满 CPU。
	target := cfg.BufferFrames * cfg.Channels * 3
	for {
		this.queueMu.Lock()
		qlen := len(this.queue)
		this.queueMu.Unlock()
		if qlen < target {
			break
		}
		paceWrite(DriverConfig{
			SampleRate:   cfg.SampleRate,
			Channels:     cfg.Channels,
			BufferFrames: cfg.BufferFrames / 4,
		}, make([]float32, (cfg.BufferFrames/4)*cfg.Channels))
		this.mu.Lock()
		closed = this.closed
		started = this.started
		this.mu.Unlock()
		if closed || !started {
			return errors.New("apu: driver closed")
		}
	}

	cp := make([]float32, len(samples))
	copy(cp, samples)
	this.queueMu.Lock()
	this.queue = append(this.queue, cp...)
	this.queueMu.Unlock()
	return nil
}

func (this *wasmDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	this.started = false
	this.processor.Set("onaudioprocess", js.Null())
	this.processor.Call("disconnect")
	this.gain.Call("disconnect")
	this.audioCtx.Call("close")
	return nil
}
