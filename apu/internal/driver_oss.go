//go:build linux || freebsd || openbsd || netbsd || dragonfly

package internal

import (
	"encoding/binary"
	"errors"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

// OSS /dev/dsp 回退（纯 Go 系统调用，不依赖额外库）。

const (
	afmtS16LE            = 0x00000010
	sndctlDSPSetFmt      = 0xc0045005
	sndctlDSPChannels    = 0xc0045006
	sndctlDSPSpeed       = 0xc0045002
	sndctlDSPSetFragment = 0xc004500a
)

type ossDriver struct {
	cfg     DriverConfig
	f       *os.File
	mu      sync.Mutex
	started bool
	closed  bool
}

func openOSSDriver(cfg DriverConfig) (Driver, error) {
	f, err := os.OpenFile("/dev/dsp", os.O_WRONLY, 0)
	if err != nil {
		f, err = os.OpenFile("/dev/dsp0", os.O_WRONLY, 0)
	}
	if err != nil {
		return newNullDriver(cfg), nil
	}
	fd := f.Fd()
	fmt := afmtS16LE
	if err := ioctl(fd, sndctlDSPSetFmt, uintptr(unsafe.Pointer(&fmt))); err != nil {
		_ = f.Close()
		return newNullDriver(cfg), nil
	}
	ch := int32(cfg.Channels)
	_ = ioctl(fd, sndctlDSPChannels, uintptr(unsafe.Pointer(&ch)))
	speed := int32(cfg.SampleRate)
	_ = ioctl(fd, sndctlDSPSpeed, uintptr(unsafe.Pointer(&speed)))
	if speed > 0 {
		cfg.SampleRate = int(speed)
	}
	return &ossDriver{cfg: cfg, f: f}, nil
}

func ioctl(fd uintptr, req uintptr, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func (this *ossDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *ossDriver) Channels() int   { return this.cfg.Channels }
func (this *ossDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
}

func (this *ossDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	return nil
}

func (this *ossDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	return nil
}

func (this *ossDriver) Write(samples []float32) error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	if !this.started {
		paceWrite(this.cfg, samples)
		return nil
	}
	buf := make([]byte, len(samples)*2)
	for i, s := range samples {
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(int16(s*32767)))
	}
	_, err := this.f.Write(buf)
	return err
}

func (this *ossDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	return this.f.Close()
}
