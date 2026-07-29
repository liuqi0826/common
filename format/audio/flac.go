package audio

import (
	"bytes"
	"io"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
)

func decodeFLAC(data []byte) (*PCM, error) {
	stream, err := flac.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	info := stream.Info
	ch := int(info.NChannels)
	rate := int(info.SampleRate)
	if ch < 1 || rate < 1 {
		return nil, ErrInvalid
	}
	var planar [][]int32
	for {
		f, err := stream.ParseNext()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		mergeFLACFrame(&planar, ch, f)
	}
	if len(planar) == 0 || len(planar[0]) == 0 {
		return nil, ErrInvalid
	}
	frames := len(planar[0])
	pcm := &PCM{}
	pcm.Constructor(ch, frames, rate)
	bps := int(info.BitsPerSample)
	if bps == 0 {
		bps = 16
	}
	scale := float32(int32(1) << uint(bps-1))
	for c := 0; c < ch; c++ {
		for i := 0; i < frames; i++ {
			pcm.Channels[c][i] = float32(planar[c][i]) / scale
		}
	}
	return pcm, nil
}

func mergeFLACFrame(planar *[][]int32, ch int, f *frame.Frame) {
	if len(f.Subframes) == 0 {
		return
	}
	if *planar == nil {
		*planar = make([][]int32, ch)
	}
	for c := 0; c < ch && c < len(f.Subframes); c++ {
		sf := f.Subframes[c]
		(*planar)[c] = append((*planar)[c], sf.Samples...)
	}
}

func encodeFLAC(pcm *PCM, opts EncodeOptions) ([]byte, error) {
	_ = pcm
	_ = opts
	return nil, ErrEncodeUnsupported
}
