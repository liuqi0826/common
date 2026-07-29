package audio

// PCM 解码后的统一表示：planar float32，样本范围约 [-1, 1]。
type PCM struct {
	SampleRate int
	Channels   [][]float32
}

// Constructor 初始化为静音 PCM。
func (this *PCM) Constructor(channels, frames, sampleRate int) {
	if channels < 1 {
		channels = 1
	}
	if frames < 0 {
		frames = 0
	}
	if sampleRate < 1 {
		sampleRate = 44100
	}
	chs := make([][]float32, channels)
	for i := range chs {
		chs[i] = make([]float32, frames)
	}
	this.SampleRate = sampleRate
	this.Channels = chs
}

// ChannelCount 声道数。
func (this *PCM) ChannelCount() int {
	if this == nil {
		return 0
	}
	return len(this.Channels)
}

// Frames 每声道采样帧数。
func (this *PCM) Frames() int {
	if this == nil || len(this.Channels) == 0 {
		return 0
	}
	return len(this.Channels[0])
}

// Channel 返回声道数据（可写）。
func (this *PCM) Channel(i int) []float32 {
	if this == nil || i < 0 || i >= len(this.Channels) {
		return nil
	}
	return this.Channels[i]
}
