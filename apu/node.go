package apu

import (
	"sync"
)

// AudioNode 是音频图中所有节点的基础接口，
// 对应 Web Audio API 的 AudioNode。
type AudioNode interface {
	Context() *AudioContext
	NumberOfInputs() int
	NumberOfOutputs() int
	ChannelCount() int
	SetChannelCount(n int)
	ChannelCountMode() ChannelCountMode
	SetChannelCountMode(m ChannelCountMode)
	ChannelInterpretation() ChannelInterpretation
	SetChannelInterpretation(i ChannelInterpretation)

	Connect(destination AudioNode, outputInputIndex ...int) AudioNode
	Disconnect(destination AudioNode)

	// process 将帧渲染到 out（planar：out[声道][采样]）。
	process(out [][]float32, frames int, time float64)
	nodeBase() *nodeCore
}

type connection struct {
	dest  AudioNode
	outCh int
	inCh  int
}

type nodeCore struct {
	ctx      *AudioContext
	mu       sync.Mutex
	inputs   int
	outputs  int
	channels int
	mode     ChannelCountMode
	interp   ChannelInterpretation

	outputsTo  []connection
	inputsFrom []AudioNode

	inputBuf  [][]float32
	outputBuf [][]float32
	pullTmp   [][]float32 // 复用拉入源的临时缓冲，避免每量子分配

	inProcess bool // 当前拉取过程的环路防护
}

func newNodeCore(ctx *AudioContext, inputs, outputs, channels int) *nodeCore {
	return &nodeCore{
		ctx:      ctx,
		inputs:   inputs,
		outputs:  outputs,
		channels: channels,
		mode:     ChannelCountMax,
		interp:   ChannelSpeakers,
	}
}

func (this *nodeCore) Context() *AudioContext { return this.ctx }

func (this *nodeCore) NumberOfInputs() int  { return this.inputs }
func (this *nodeCore) NumberOfOutputs() int { return this.outputs }

func (this *nodeCore) ChannelCount() int {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.channels
}

func (this *nodeCore) SetChannelCount(c int) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if c < 1 {
		c = 1
	}
	this.channels = c
}

func (this *nodeCore) ChannelCountMode() ChannelCountMode {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.mode
}

func (this *nodeCore) SetChannelCountMode(m ChannelCountMode) {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.mode = m
}

func (this *nodeCore) ChannelInterpretation() ChannelInterpretation {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.interp
}

func (this *nodeCore) SetChannelInterpretation(i ChannelInterpretation) {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.interp = i
}

func (this *nodeCore) connect(self AudioNode, destination AudioNode, outputIndex, inputIndex int) AudioNode {
	if destination == nil {
		return self
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	for _, c := range this.outputsTo {
		if c.dest == destination && c.outCh == outputIndex && c.inCh == inputIndex {
			return destination
		}
	}
	this.outputsTo = append(this.outputsTo, connection{dest: destination, outCh: outputIndex, inCh: inputIndex})
	db := destination.nodeBase()
	db.mu.Lock()
	db.inputsFrom = append(db.inputsFrom, self)
	db.mu.Unlock()
	return destination
}

// connectPorts 解析可选的输出/输入索引，行为类似 Web Audio 的 connect() 重载。
func connectPorts(ports []int) (outIdx, inIdx int) {
	if len(ports) > 0 {
		outIdx = ports[0]
	}
	if len(ports) > 1 {
		inIdx = ports[1]
	}
	return
}

func (this *nodeCore) disconnect(destination AudioNode) {
	this.mu.Lock()
	defer this.mu.Unlock()
	if destination == nil {
		for _, c := range this.outputsTo {
			removeInputFrom(c.dest, this)
		}
		this.outputsTo = nil
		return
	}
	dst := this.outputsTo[:0]
	for _, c := range this.outputsTo {
		if c.dest == destination {
			removeInputFrom(c.dest, this)
			continue
		}
		dst = append(dst, c)
	}
	this.outputsTo = dst
}

func removeInputFrom(dest AudioNode, src *nodeCore) {
	db := dest.nodeBase()
	db.mu.Lock()
	defer db.mu.Unlock()
	in := db.inputsFrom[:0]
	for _, this := range db.inputsFrom {
		if this.nodeBase() != src {
			in = append(in, this)
		}
	}
	db.inputsFrom = in
}

func (this *nodeCore) nodeBase() *nodeCore { return this }

func (this *nodeCore) ensureBuffers(channels, frames int) {
	if len(this.outputBuf) < channels {
		this.outputBuf = make([][]float32, channels)
	}
	for ch := 0; ch < channels; ch++ {
		if len(this.outputBuf[ch]) < frames {
			this.outputBuf[ch] = make([]float32, frames)
		} else {
			clearFloat32(this.outputBuf[ch][:frames])
		}
	}
}

func (this *nodeCore) pullInputs(frames int, time float64) [][]float32 {
	this.mu.Lock()
	sources := append([]AudioNode(nil), this.inputsFrom...)
	channels := this.channels
	this.mu.Unlock()

	if len(this.inputBuf) < channels {
		this.inputBuf = make([][]float32, channels)
	}
	for ch := 0; ch < channels; ch++ {
		if len(this.inputBuf[ch]) < frames {
			this.inputBuf[ch] = make([]float32, frames)
		} else {
			clearFloat32(this.inputBuf[ch][:frames])
		}
	}

	for _, src := range sources {
		nb := src.nodeBase()
		nb.mu.Lock()
		if nb.inProcess {
			nb.mu.Unlock()
			continue // 反馈环路；DelayNode 保留历史采样
		}
		nb.inProcess = true
		nb.mu.Unlock()

		srcCh := nb.ChannelCount()
		if srcCh < 1 {
			srcCh = 1
		}
		if len(this.pullTmp) < srcCh {
			this.pullTmp = make([][]float32, srcCh)
		}
		tmp := this.pullTmp[:srcCh]
		for ch := 0; ch < srcCh; ch++ {
			if len(tmp[ch]) < frames {
				tmp[ch] = make([]float32, frames)
			} else {
				clearFloat32(tmp[ch][:frames])
			}
		}
		src.process(tmp, frames, time)

		nb.mu.Lock()
		nb.inProcess = false
		nb.mu.Unlock()

		for ch := 0; ch < channels; ch++ {
			sch := ch
			if sch >= srcCh {
				if srcCh == 1 {
					sch = 0
				} else {
					continue
				}
			}
			mixAdd(this.inputBuf[ch][:frames], tmp[sch][:frames])
		}
	}
	return this.inputBuf
}
