package main

import (
	"fmt"
	"math"
	"time"

	"github.com/liuqi0826/common/apu"
)

const voiceCount = 100

// 同时播放 100 路振荡器，压力测试混音与实时渲染。
func main() {
	ctx := &apu.AudioContext{}
	if err := ctx.Constructor(apu.ContextOptions{
		SampleRate:   44100,
		Channels:     2,
		BufferFrames: 2048,
	}); err != nil {
		panic(err)
	}
	defer ctx.Close()

	// 总增益按 √N 衰减，避免 100 路同相叠加爆音，同时保持可听响度。
	master := &apu.GainNode{}
	master.Constructor(ctx)
	master.Gain.SetValue(0.7 / math.Sqrt(voiceCount))
	master.Connect(ctx.Destination())

	oscs := make([]*apu.OscillatorNode, voiceCount)
	for i := 0; i < voiceCount; i++ {
		osc := &apu.OscillatorNode{}
		osc.Constructor(ctx)
		osc.Type = voiceType(i)
		// 在约两个八度内铺开频率（C3 附近起），每声部略有错开。
		semi := float64(i % 24)
		oct := float64(i / 24)
		freq := 130.81 * math.Pow(2, (semi+oct*0.15)/12)
		osc.Frequency.SetValue(freq)

		gain := &apu.GainNode{}
		gain.Constructor(ctx)
		gain.Gain.SetValue(1)
		osc.Connect(gain)
		gain.Connect(master)
		oscs[i] = osc
	}

	if err := ctx.Resume(); err != nil {
		panic(err)
	}

	now := ctx.CurrentTime()
	for i, osc := range oscs {
		// 轻微错开启动（最多约 50ms），避免全同相冲击。
		osc.Start(now + float64(i)*0.0005)
	}

	fmt.Printf("playing %d voices for 3s…\n", voiceCount)
	time.Sleep(3 * time.Second)

	stopAt := ctx.CurrentTime()
	for _, osc := range oscs {
		osc.Stop(stopAt)
	}
	_ = ctx.Suspend()
	fmt.Println("done")
}

func voiceType(i int) apu.OscillatorType {
	switch i % 4 {
	case 1:
		return apu.OscillatorTriangle
	case 2:
		return apu.OscillatorSawtooth
	case 3:
		return apu.OscillatorSquare
	default:
		return apu.OscillatorSine
	}
}
