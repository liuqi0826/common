package audio

import (
	"math"
	"testing"
)

func TestWAVRoundTrip(t *testing.T) {
	src := &PCM{}
	src.Constructor(2, 128, 48000)
	for c := 0; c < 2; c++ {
		for i := range src.Channels[c] {
			src.Channels[c][i] = float32(math.Sin(float64(i) * 0.1))
		}
	}
	data, err := Encode(src, FormatWAV, DefaultEncodeOptions())
	if err != nil {
		t.Fatal(err)
	}
	if Sniff(data) != FormatWAV {
		t.Fatal("sniff")
	}
	dst, f, err := Decode(data)
	if err != nil || f != FormatWAV {
		t.Fatal(err, f)
	}
	if dst.ChannelCount() != 2 || dst.Frames() != 128 || dst.SampleRate != 48000 {
		t.Fatalf("%d %d %d", dst.ChannelCount(), dst.Frames(), dst.SampleRate)
	}
}

func TestAIFFRoundTrip(t *testing.T) {
	src := &PCM{}
	src.Constructor(1, 64, 22050)
	for i := range src.Channels[0] {
		src.Channels[0][i] = 0.5
	}
	data, err := Encode(src, FormatAIFF, DefaultEncodeOptions())
	if err != nil {
		t.Fatal(err)
	}
	dst, f, err := Decode(data)
	if err != nil || f != FormatAIFF {
		t.Fatal(err, f)
	}
	if dst.Frames() != 64 || dst.SampleRate != 22050 {
		t.Fatalf("%d %d", dst.Frames(), dst.SampleRate)
	}
}

func TestSniffFormats(t *testing.T) {
	src := &PCM{}
	src.Constructor(1, 1, 8000)
	wav, _ := Encode(src, FormatWAV, DefaultEncodeOptions())
	if Sniff(wav) != FormatWAV {
		t.Fatal()
	}
	if Sniff([]byte("fLaC")) != FormatFLAC {
		t.Fatal()
	}
	if Sniff([]byte("OggS")) != FormatOGG {
		t.Fatal()
	}
	if Sniff([]byte{0xFF, 0xFB, 0x90, 0x00}) != FormatMP3 {
		t.Fatal()
	}
}

func TestMP3EncodeUnsupported(t *testing.T) {
	src := &PCM{}
	src.Constructor(1, 10, 44100)
	_, err := Encode(src, FormatMP3, DefaultEncodeOptions())
	if err != ErrEncodeUnsupported {
		t.Fatal(err)
	}
}

func TestFLACEncodeUnsupported(t *testing.T) {
	src := &PCM{}
	src.Constructor(1, 10, 44100)
	_, err := Encode(src, FormatFLAC, DefaultEncodeOptions())
	if err != ErrEncodeUnsupported {
		t.Fatal(err)
	}
}
