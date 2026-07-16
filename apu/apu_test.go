package apu

import "testing"

func TestOscillatorBuffer(t *testing.T) {
	ctx, err := CreateAudioContext(ContextOptions{BufferFrames: 256, SampleRate: 44100, Channels: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer ctx.Close()

	osc := ctx.CreateOscillator()
	osc.Type = OscillatorSine
	osc.Frequency.SetValue(880)
	gain := ctx.CreateGain()
	gain.Gain.SetValue(0.1)
	osc.Connect(gain)
	gain.Connect(ctx.Destination())

	out := make([][]float32, 2)
	out[0] = make([]float32, 256)
	out[1] = make([]float32, 256)
	osc.Start(0)
	ctx.renderQuantum(out, 256)

	var energy float64
	for _, s := range out[0] {
		energy += float64(s * s)
	}
	if energy < 1e-6 {
		t.Fatalf("expected non-silent oscillator output, energy=%v", energy)
	}
}

func TestAudioBufferCopy(t *testing.T) {
	decoded := CreateAudioBuffer(1, 4, 8000)
	decoded.CopyToChannel([]float32{0.1, 0.2, 0.3, 0.4}, 0, 0)
	got := decoded.GetChannelData(0)
	if got[1] != 0.2 {
		t.Fatalf("got %v", got[1])
	}
	if decoded.Duration() <= 0 {
		t.Fatal("duration")
	}
}

func TestAudioParamRamp(t *testing.T) {
	p := newAudioParam(0, -10, 10)
	p.SetValueAtTime(0, 0)
	p.LinearRampToValueAtTime(1, 1)
	v := p.sampleAt(0.5)
	if v < 0.4 || v > 0.6 {
		t.Fatalf("expected ~0.5, got %v", v)
	}
}
