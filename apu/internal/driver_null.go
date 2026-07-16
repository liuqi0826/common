package internal

import (
	"errors"
	"sync"
)

// nullDriver 按节拍写入但不发出声音（最后回退方案）。
type nullDriver struct {
	cfg     DriverConfig
	mu      sync.Mutex
	started bool
	closed  bool
}

func newNullDriver(cfg DriverConfig) Driver {
	return &nullDriver{cfg: cfg}
}

func (this *nullDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *nullDriver) Channels() int   { return this.cfg.Channels }
func (this *nullDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
}

func (this *nullDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	return nil
}

func (this *nullDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	return nil
}

func (this *nullDriver) Write(samples []float32) error {
	this.mu.Lock()
	started := this.started
	closed := this.closed
	this.mu.Unlock()
	if closed {
		return errors.New("apu: driver closed")
	}
	if started {
		paceWrite(this.cfg, samples)
	}
	return nil
}

func (this *nullDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.closed = true
	this.started = false
	return nil
}
