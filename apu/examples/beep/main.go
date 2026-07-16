package main

import (
	"fmt"
	"time"

	"github.com/liuqi0826/common/apu"
)

// Beep 通过 Web Audio 风格音频图播放 1.5 秒的 440Hz 正弦波。
func main() {
	ctx, err := apu.CreateAudioContext(apu.ContextOptions{
		SampleRate:   44100,
		Channels:     2,
		BufferFrames: 1024,
	})
	if err != nil {
		panic(err)
	}
	defer ctx.Close()

	osc := ctx.CreateOscillator()
	osc.Type = apu.OscillatorSine
	osc.Frequency.SetValue(440)

	gain := ctx.CreateGain()
	gain.Gain.SetValue(0.2)

	osc.Connect(gain)
	gain.Connect(ctx.Destination())

	if err := ctx.Resume(); err != nil {
		panic(err)
	}
	osc.Start(0)

	fmt.Println("playing 440Hz sine…")
	time.Sleep(1500 * time.Millisecond)

	osc.Stop(ctx.CurrentTime())
	_ = ctx.Suspend()
	fmt.Println("done")
}
