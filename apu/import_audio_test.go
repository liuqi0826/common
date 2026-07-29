package apu

import (
	"testing"

	"github.com/liuqi0826/common/format/audio"
)

func TestDecodeAudioDataViaFormat(t *testing.T) {
	src := &audio.PCM{}
	src.Constructor(1, 8, 44100)
	for i := range src.Channels[0] {
		src.Channels[0][i] = 0.25
	}
	wav, err := audio.Encode(src, audio.FormatWAV, audio.DefaultEncodeOptions())
	if err != nil {
		t.Fatal(err)
	}
	buf, err := DecodeAudioData(wav)
	if err != nil {
		t.Fatal(err)
	}
	if buf.Length() != 8 || buf.NumberOfChannels() != 1 {
		t.Fatalf("len=%d ch=%d", buf.Length(), buf.NumberOfChannels())
	}
}

func TestBufferFromPCM(t *testing.T) {
	pcm := &audio.PCM{}
	pcm.Constructor(2, 4, 48000)
	buf := BufferFromPCM(pcm)
	if buf == nil || buf.NumberOfChannels() != 2 || buf.Length() != 4 {
		t.Fatalf("%v", buf)
	}
}
