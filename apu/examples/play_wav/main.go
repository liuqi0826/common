package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/liuqi0826/common/apu"
	"github.com/liuqi0826/common/format/audio"
)

func main() {
	path, err := resolveAudioPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage: %s [file.wav|file.mp3|file.flac|file.ogg]\n", os.Args[0])
		os.Exit(1)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	pcm, format, err := audio.Decode(data)
	if err != nil {
		panic(err)
	}
	buf := apu.BufferFromPCM(pcm)
	if buf == nil {
		panic("empty buffer")
	}

	ctx := &apu.AudioContext{}
	if err := ctx.Constructor(apu.ContextOptions{
		SampleRate:   float64(pcm.SampleRate),
		Channels:     pcm.ChannelCount(),
		BufferFrames: 1024,
	}); err != nil {
		panic(err)
	}
	defer ctx.Close()

	src := &apu.AudioBufferSourceNode{}
	src.Constructor(ctx)
	src.Buffer = buf
	gain := &apu.GainNode{}
	gain.Constructor(ctx)
	gain.Gain.SetValue(0.8)
	src.Connect(gain)
	gain.Connect(ctx.Destination())

	if err := ctx.Resume(); err != nil {
		panic(err)
	}
	src.Start(0, 0, 0)

	dur := time.Duration(pcm.Frames()) * time.Second / time.Duration(pcm.SampleRate)
	fmt.Printf("playing %s (%s)\n", path, format)
	fmt.Printf("  %d Hz, %d ch, %v\n", pcm.SampleRate, pcm.ChannelCount(), dur)
	time.Sleep(dur + 200*time.Millisecond)
}

func resolveAudioPath() (string, error) {
	if len(os.Args) >= 2 {
		return os.Args[1], nil
	}
	patterns := []string{"*.wav", "*.mp3", "*.flac", "*.ogg", "*.aiff", "*.aif"}
	for _, pat := range patterns {
		matches, _ := filepath.Glob(pat)
		if len(matches) > 0 {
			return matches[0], nil
		}
		matches, _ = filepath.Glob(filepath.Join("examples", "play_wav", pat))
		if len(matches) > 0 {
			return matches[0], nil
		}
	}
	return "", fmt.Errorf("no audio file")
}
