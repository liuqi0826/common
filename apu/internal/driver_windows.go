//go:build windows

package internal

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"syscall"
	"unsafe"
)

var (
	ole32                = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")

	winmm              = syscall.NewLazyDLL("winmm.dll")
	procWaveOutOpen    = winmm.NewProc("waveOutOpen")
	procWaveOutPrep    = winmm.NewProc("waveOutPrepareHeader")
	procWaveOutWrite   = winmm.NewProc("waveOutWrite")
	procWaveOutUnprep  = winmm.NewProc("waveOutUnprepareHeader")
	procWaveOutClose   = winmm.NewProc("waveOutClose")
	procWaveOutReset   = winmm.NewProc("waveOutReset")
	procWaveOutPause   = winmm.NewProc("waveOutPause")
	procWaveOutRestart = winmm.NewProc("waveOutRestart")

	kernel32  = syscall.NewLazyDLL("kernel32.dll")
	procSleep = kernel32.NewProc("Sleep")
)

const (
	coInitApartmentThreaded = 0x2
	clsctxAll               = 0x17

	eRender  = 0
	eConsole = 0

	audclntShareModeShared           = 0
	audclntStreamflagsAutoconvertPCM = 0x80000000
	audclntStreamflagsSrcDefaultQual = 0x08000000

	waveFormatPCM           = 1
	waveFormatIEEEFloat     = 3
	waveFormatTagExtensible = 0xFFFE

	waveMapper   = 0xFFFFFFFF
	whdrDone     = 0x00000001
	whdrPrepared = 0x00000002
	callbackNull = 0

	sOK    = 0
	sFalse = 1
)

var (
	clsidMMDeviceEnumerator  = guid{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator   = guid{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient          = guid{0x1CB9AD4D, 0xECBF, 0x4F84, [8]byte{0xB5, 0xA1, 0xD6, 0x57, 0xDD, 0xF9, 0x26, 0xDC}}
	iidIAudioRenderClient    = guid{0xF294ACFC, 0x3146, 0x4483, [8]byte{0xA7, 0xBF, 0xAD, 0xDC, 0xA7, 0xC2, 0x60, 0xE0}}
	ksdataformatSubtypePCM   = guid{0x00000001, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}}
	ksdataformatSubtypeFloat = guid{0x00000003, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}}
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type waveFormatEx struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	CBSize         uint16
}

type waveFormatExt struct {
	Format      waveFormatEx
	Samples     uint16
	ChannelMask uint32
	SubFormat   guid
}

type waveHdr struct {
	Data          uintptr
	BufferLength  uint32
	BytesRecorded uint32
	User          uintptr
	Flags         uint32
	Loops         uint32
	Next          uintptr
	Reserved      uintptr
}

func openDriver(cfg DriverConfig) (Driver, error) {
	if d, err := openWASAPI(cfg); err == nil {
		return d, nil
	}
	// 部分主机拒绝 IAudioClient，但其他端点接口仍可用。
	return openWaveOut(cfg)
}

// ---------------------------------------------------------------------------
// WASAPI（共享模式）
// ---------------------------------------------------------------------------

type wasapiDriver struct {
	cfg     DriverConfig
	mu      sync.Mutex
	started bool
	closed  bool

	enumerator uintptr
	device     uintptr
	client     uintptr
	render     uintptr

	bufferFrames uint32
	frameBytes   int
	isFloat      bool
	comInited    bool
}

func openWASAPI(cfg DriverConfig) (Driver, error) {
	d := &wasapiDriver{cfg: cfg}

	// 优先使用 STA：MSDN 指出首次使用 IAudioClient 应在 STA 线程。
	hr, _, _ := procCoInitializeEx.Call(0, coInitApartmentThreaded)
	if hr != sOK && hr != sFalse {
		return nil, fmt.Errorf("apu: CoInitializeEx: 0x%08X", uint32(hr))
	}
	d.comInited = hr == sOK

	var enumerator uintptr
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)),
		0,
		clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enumerator)),
	)
	if hr != sOK || enumerator == 0 {
		d.shutdownCOM()
		return nil, fmt.Errorf("apu: CoCreateInstance(MMDeviceEnumerator): 0x%08X", uint32(hr))
	}
	d.enumerator = enumerator

	var device uintptr
	hr = comCall(enumerator, 4, eRender, eConsole, uintptr(unsafe.Pointer(&device)))
	if hr != sOK || device == 0 {
		d.release()
		return nil, fmt.Errorf("apu: GetDefaultAudioEndpoint: 0x%08X", uint32(hr))
	}
	d.device = device

	var client uintptr
	hr = comCall(device, 3,
		uintptr(unsafe.Pointer(&iidIAudioClient)),
		clsctxAll,
		0,
		uintptr(unsafe.Pointer(&client)))
	if hr != sOK || client == 0 {
		d.release()
		return nil, fmt.Errorf("apu: IMMDevice.Activate(IAudioClient): 0x%08X", uint32(hr))
	}
	d.client = client

	format := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       uint16(cfg.Channels),
		SamplesPerSec:  uint32(cfg.SampleRate),
		AvgBytesPerSec: uint32(cfg.SampleRate * cfg.Channels * 2),
		BlockAlign:     uint16(cfg.Channels * 2),
		BitsPerSample:  16,
	}
	d.isFloat = false
	d.frameBytes = cfg.Channels * 2

	hns := int64(cfg.BufferFrames) * 10_000_000 / int64(cfg.SampleRate)
	if hns < 200_000 {
		hns = 200_000
	}
	flags := uintptr(audclntStreamflagsAutoconvertPCM | audclntStreamflagsSrcDefaultQual)
	hr = comCall(client, 3,
		audclntShareModeShared,
		flags,
		uintptr(hns),
		0,
		uintptr(unsafe.Pointer(&format)),
		0,
	)
	if hr != sOK {
		comRelease(client)
		d.client = 0
		hr = comCall(device, 3,
			uintptr(unsafe.Pointer(&iidIAudioClient)),
			clsctxAll,
			0,
			uintptr(unsafe.Pointer(&client)))
		if hr != sOK || client == 0 {
			d.release()
			return nil, fmt.Errorf("apu: re-Activate(IAudioClient): 0x%08X", uint32(hr))
		}
		d.client = client

		var mix *waveFormatEx
		hr = comCall(client, 8, uintptr(unsafe.Pointer(&mix)))
		if hr != sOK || mix == nil {
			d.release()
			return nil, fmt.Errorf("apu: GetMixFormat: 0x%08X", uint32(hr))
		}
		d.cfg.SampleRate = int(mix.SamplesPerSec)
		d.cfg.Channels = int(mix.Channels)
		d.isFloat, d.frameBytes = formatInfo(mix)
		hr = comCall(client, 3,
			audclntShareModeShared,
			0,
			uintptr(hns),
			0,
			uintptr(unsafe.Pointer(mix)),
			0,
		)
		procCoTaskMemFree.Call(uintptr(unsafe.Pointer(mix)))
		if hr != sOK {
			d.release()
			return nil, fmt.Errorf("apu: IAudioClient.Initialize(mix): 0x%08X", uint32(hr))
		}
	}

	var bufFrames uint32
	hr = comCall(client, 4, uintptr(unsafe.Pointer(&bufFrames)))
	if hr != sOK {
		d.release()
		return nil, fmt.Errorf("apu: GetBufferSize: 0x%08X", uint32(hr))
	}
	d.bufferFrames = bufFrames

	var render uintptr
	hr = comCall(client, 14,
		uintptr(unsafe.Pointer(&iidIAudioRenderClient)),
		uintptr(unsafe.Pointer(&render)))
	if hr != sOK || render == 0 {
		d.release()
		return nil, fmt.Errorf("apu: GetService(IAudioRenderClient): 0x%08X", uint32(hr))
	}
	d.render = render
	return d, nil
}

func formatInfo(f *waveFormatEx) (isFloat bool, frameBytes int) {
	tag := f.FormatTag
	bits := int(f.BitsPerSample)
	ch := int(f.Channels)
	if tag == waveFormatTagExtensible && f.CBSize >= 22 {
		ext := (*waveFormatExt)(unsafe.Pointer(f))
		if ext.SubFormat == ksdataformatSubtypeFloat {
			return true, ch * 4
		}
		if ext.SubFormat == ksdataformatSubtypePCM {
			return false, ch * (bits / 8)
		}
	}
	if tag == waveFormatIEEEFloat {
		return true, ch * 4
	}
	return false, ch * (bits / 8)
}

func (this *wasapiDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *wasapiDriver) Channels() int   { return this.cfg.Channels }
func (this *wasapiDriver) Latency() float64 {
	if this.bufferFrames == 0 || this.cfg.SampleRate == 0 {
		return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
	}
	return float64(this.bufferFrames) / float64(this.cfg.SampleRate)
}

func (this *wasapiDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	hr := comCall(this.client, 10)
	if hr != sOK && hr != sFalse {
		return fmt.Errorf("apu: IAudioClient.Start: 0x%08X", uint32(hr))
	}
	this.started = true
	return nil
}

func (this *wasapiDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	if this.client != 0 {
		_ = comCall(this.client, 11)
	}
	return nil
}

func (this *wasapiDriver) Write(samples []float32) error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	if !this.started {
		paceWrite(this.cfg, samples)
		return nil
	}

	ch := this.cfg.Channels
	if ch < 1 {
		return errors.New("apu: invalid channel count")
	}
	framesWanted := uint32(len(samples) / ch)
	if framesWanted == 0 {
		return nil
	}

	off := 0
	for framesWanted > 0 {
		var padding uint32
		hr := comCall(this.client, 6, uintptr(unsafe.Pointer(&padding)))
		if hr != sOK {
			return fmt.Errorf("apu: GetCurrentPadding: 0x%08X", uint32(hr))
		}
		available := this.bufferFrames - padding
		if available == 0 {
			this.mu.Unlock()
			_, _, _ = procSleep.Call(1)
			this.mu.Lock()
			if this.closed || !this.started {
				return errors.New("apu: driver closed")
			}
			continue
		}
		n := framesWanted
		if n > available {
			n = available
		}

		var ptr uintptr
		hr = comCall(this.render, 3, uintptr(n), uintptr(unsafe.Pointer(&ptr)))
		if hr != sOK {
			return fmt.Errorf("apu: GetBuffer: 0x%08X", uint32(hr))
		}

		dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(n)*this.frameBytes)
		src := samples[off : off+int(n)*ch]
		if this.isFloat {
			writeFloat32LE(dst, src)
		} else {
			writePCM16LE(dst, src)
		}

		hr = comCall(this.render, 4, uintptr(n), 0)
		if hr != sOK {
			return fmt.Errorf("apu: ReleaseBuffer: 0x%08X", uint32(hr))
		}
		off += int(n) * ch
		framesWanted -= n
	}
	return nil
}

func (this *wasapiDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	this.started = false
	if this.client != 0 {
		_ = comCall(this.client, 11)
	}
	this.releaseLocked()
	return nil
}

func (this *wasapiDriver) release() {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.releaseLocked()
}

func (this *wasapiDriver) releaseLocked() {
	if this.render != 0 {
		comRelease(this.render)
		this.render = 0
	}
	if this.client != 0 {
		comRelease(this.client)
		this.client = 0
	}
	if this.device != 0 {
		comRelease(this.device)
		this.device = 0
	}
	if this.enumerator != 0 {
		comRelease(this.enumerator)
		this.enumerator = 0
	}
	this.shutdownCOM()
}

func (this *wasapiDriver) shutdownCOM() {
	if this.comInited {
		procCoUninitialize.Call()
		this.comInited = false
	}
}

// ---------------------------------------------------------------------------
// winmm waveOut 回退
// ---------------------------------------------------------------------------

type waveOutDriver struct {
	cfg     DriverConfig
	handle  uintptr
	mu      sync.Mutex
	started bool
	closed  bool
	bufs    [4][]byte
	hdrs    [4]waveHdr
	cur     int
}

func openWaveOut(cfg DriverConfig) (Driver, error) {
	d := &waveOutDriver{cfg: cfg}
	for i := range d.bufs {
		d.bufs[i] = make([]byte, cfg.BufferFrames*cfg.Channels*2)
	}
	fmtw := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       uint16(cfg.Channels),
		SamplesPerSec:  uint32(cfg.SampleRate),
		AvgBytesPerSec: uint32(cfg.SampleRate * cfg.Channels * 2),
		BlockAlign:     uint16(cfg.Channels * 2),
		BitsPerSample:  16,
	}
	var h uintptr
	r, _, err := procWaveOutOpen.Call(
		uintptr(unsafe.Pointer(&h)),
		uintptr(waveMapper),
		uintptr(unsafe.Pointer(&fmtw)),
		0, 0, callbackNull,
	)
	if r != 0 {
		return nil, fmt.Errorf("apu: waveOutOpen failed: %d (%v)", r, err)
	}
	d.handle = h
	return d, nil
}

func (this *waveOutDriver) SampleRate() int { return this.cfg.SampleRate }
func (this *waveOutDriver) Channels() int   { return this.cfg.Channels }
func (this *waveOutDriver) Latency() float64 {
	return float64(this.cfg.BufferFrames) / float64(this.cfg.SampleRate)
}

func (this *waveOutDriver) Start() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	this.started = true
	_, _, _ = procWaveOutRestart.Call(this.handle)
	return nil
}

func (this *waveOutDriver) Stop() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.started = false
	_, _, _ = procWaveOutPause.Call(this.handle)
	return nil
}

func (this *waveOutDriver) Write(samples []float32) error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return errors.New("apu: driver closed")
	}
	if !this.started {
		paceWrite(this.cfg, samples)
		return nil
	}

	buf := this.bufs[this.cur]
	n := len(samples)
	if n*2 > len(buf) {
		n = len(buf) / 2
	}
	writePCM16LE(buf[:n*2], samples[:n])
	byteLen := uint32(n * 2)
	hdr := &this.hdrs[this.cur]

	for hdr.Flags&whdrPrepared != 0 && hdr.Flags&whdrDone == 0 {
		this.mu.Unlock()
		_, _, _ = procSleep.Call(1)
		this.mu.Lock()
		if this.closed {
			return errors.New("apu: driver closed")
		}
	}
	if hdr.Flags&whdrPrepared != 0 {
		_, _, _ = procWaveOutUnprep.Call(this.handle, uintptr(unsafe.Pointer(hdr)), unsafe.Sizeof(*hdr))
		hdr.Flags = 0
	}
	*hdr = waveHdr{
		Data:         uintptr(unsafe.Pointer(&buf[0])),
		BufferLength: byteLen,
	}
	r, _, err := procWaveOutPrep.Call(this.handle, uintptr(unsafe.Pointer(hdr)), unsafe.Sizeof(*hdr))
	if r != 0 {
		return fmt.Errorf("apu: waveOutPrepareHeader: %d (%v)", r, err)
	}
	r, _, err = procWaveOutWrite.Call(this.handle, uintptr(unsafe.Pointer(hdr)), unsafe.Sizeof(*hdr))
	if r != 0 {
		return fmt.Errorf("apu: waveOutWrite: %d (%v)", r, err)
	}
	this.cur = (this.cur + 1) % len(this.bufs)
	return nil
}

func (this *waveOutDriver) Close() error {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.closed {
		return nil
	}
	this.closed = true
	this.started = false
	_, _, _ = procWaveOutReset.Call(this.handle)
	for i := range this.hdrs {
		if this.hdrs[i].Flags&whdrPrepared != 0 {
			_, _, _ = procWaveOutUnprep.Call(this.handle, uintptr(unsafe.Pointer(&this.hdrs[i])), unsafe.Sizeof(this.hdrs[i]))
		}
	}
	r, _, err := procWaveOutClose.Call(this.handle)
	if r != 0 {
		return fmt.Errorf("apu: waveOutClose: %d (%v)", r, err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// 共用辅助函数
// ---------------------------------------------------------------------------

func writePCM16LE(dst []byte, samples []float32) {
	n := len(samples)
	if n*2 > len(dst) {
		n = len(dst) / 2
	}
	for i := 0; i < n; i++ {
		s := samples[i]
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		v := int16(s * 32767)
		dst[i*2] = byte(v)
		dst[i*2+1] = byte(uint16(v) >> 8)
	}
}

func writeFloat32LE(dst []byte, samples []float32) {
	n := len(samples)
	if n*4 > len(dst) {
		n = len(dst) / 4
	}
	for i := 0; i < n; i++ {
		s := samples[i]
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		u := math.Float32bits(s)
		dst[i*4+0] = byte(u)
		dst[i*4+1] = byte(u >> 8)
		dst[i*4+2] = byte(u >> 16)
		dst[i*4+3] = byte(u >> 24)
	}
}

func comCall(obj uintptr, idx int, args ...uintptr) uintptr {
	if obj == 0 {
		return 0x80004003
	}
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	all := make([]uintptr, 0, 1+len(args))
	all = append(all, obj)
	all = append(all, args...)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

func comRelease(obj uintptr) {
	if obj != 0 {
		_ = comCall(obj, 2)
	}
}
