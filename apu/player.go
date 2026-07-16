package apu

import (
	"sync"
)

// Player 驱动音频图，并将 PCM 写入平台驱动。
type Player struct {
	ctx *AudioContext

	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	doneCh  chan struct{}
}

func newPlayer(ctx *AudioContext) *Player {
	return &Player{ctx: ctx}
}

func (this *Player) start() {
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.running {
		return
	}
	this.running = true
	this.stopCh = make(chan struct{})
	this.doneCh = make(chan struct{})
	go this.loop()
}

func (this *Player) stop() {
	this.mu.Lock()
	if !this.running {
		this.mu.Unlock()
		return
	}
	close(this.stopCh)
	done := this.doneCh
	this.mu.Unlock()
	<-done
	this.mu.Lock()
	this.running = false
	this.mu.Unlock()
}

func (this *Player) loop() {
	defer close(this.doneCh)

	ctx := this.ctx
	frames := ctx.bufferFrames
	chs := ctx.channels
	planar := make([][]float32, chs)
	for i := range planar {
		planar[i] = make([]float32, frames)
	}
	interleaved := make([]float32, frames*chs)

	// 不使用 ticker 额外节拍：由驱动 Write 的背压决定节奏。
	// 旧实现中 ticker + Write 阻塞会造成双重等待 → 缓冲欠载 → 断续。
	for {
		select {
		case <-this.stopCh:
			return
		default:
		}

		ctx.renderQuantum(planar, frames)
		for i := 0; i < frames; i++ {
			base := i * chs
			for c := 0; c < chs; c++ {
				interleaved[base+c] = planar[c][i]
			}
		}
		_ = ctx.driver.Write(interleaved)
	}
}
