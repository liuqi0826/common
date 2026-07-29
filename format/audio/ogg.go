package audio

import (
	"bytes"
	"io"

	"github.com/jfreymuth/oggvorbis"
)

func decodeOGG(data []byte) (*PCM, error) {
	r, err := oggvorbis.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	ch := r.Channels()
	rate := r.SampleRate()
	if ch < 1 {
		return nil, ErrInvalid
	}
	var samples []float32
	buf := make([]float32, 4096*ch)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			samples = append(samples, buf[:n]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if len(samples) == 0 {
		return nil, ErrInvalid
	}
	frames := len(samples) / ch
	pcm := &PCM{}
	pcm.Constructor(ch, frames, rate)
	for i := 0; i < frames; i++ {
		for c := 0; c < ch; c++ {
			pcm.Channels[c][i] = samples[i*ch+c]
		}
	}
	return pcm, nil
}
