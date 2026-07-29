package audio

import (
	"bytes"
	"io"

	mp3 "github.com/hajimehoshi/go-mp3"
)

func decodeMP3(data []byte) (*PCM, error) {
	dec, err := mp3.NewDecoder(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(dec)
	if err != nil {
		return nil, err
	}
	if len(raw) < 4 {
		return nil, ErrInvalid
	}
	ch := 2
	if dec.SampleRate() > 0 {
		// go-mp3 输出立体声交错 int16 LE
	}
	frames := len(raw) / (2 * ch)
	if frames == 0 {
		return nil, ErrInvalid
	}
	pcm := &PCM{}
	pcm.Constructor(ch, frames, dec.SampleRate())
	for i := 0; i < frames; i++ {
		for c := 0; c < ch; c++ {
			off := (i*ch + c) * 2
			v := int16(raw[off]) | int16(raw[off+1])<<8
			pcm.Channels[c][i] = float32(v) / 32768
		}
	}
	return pcm, nil
}
