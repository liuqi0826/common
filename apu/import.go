package apu

import "github.com/liuqi0826/common/format/audio"

// DecodeAudioData 将音频文件字节解码为 AudioBuffer（委托 format/audio）。
func DecodeAudioData(data []byte) (*AudioBuffer, error) {
	pcm, _, err := audio.Decode(data)
	if err != nil {
		return nil, err
	}
	return BufferFromPCM(pcm), nil
}

// BufferFromPCM 将 format/audio.PCM 转为 AudioBuffer。
func BufferFromPCM(pcm *audio.PCM) *AudioBuffer {
	if pcm == nil {
		return nil
	}
	ch := pcm.ChannelCount()
	frames := pcm.Frames()
	buf := &AudioBuffer{}
	buf.Constructor(ch, frames, float64(pcm.SampleRate))
	for c := 0; c < ch; c++ {
		dst := buf.GetChannelData(c)
		src := pcm.Channel(c)
		if len(dst) >= len(src) {
			copy(dst, src)
		}
	}
	return buf
}
