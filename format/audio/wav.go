package audio

import (
	"bytes"
	"encoding/binary"
	"math"
)

const (
	wavFmtPCM   = 1
	wavFmtFloat = 3
)

func decodeWAV(data []byte) (*PCM, error) {
	if len(data) < 12 {
		return nil, ErrInvalid
	}
	var (
		audioFormat   uint16
		numChannels   uint16
		sampleRate    uint32
		bitsPerSample uint16
		pcmData       []byte
	)
	offset := 12
	for offset+8 <= len(data) {
		chunkID := string(data[offset : offset+4])
		chunkSize := int(binary.LittleEndian.Uint32(data[offset+4 : offset+8]))
		offset += 8
		if offset+chunkSize > len(data) {
			chunkSize = len(data) - offset
		}
		chunk := data[offset : offset+chunkSize]
		switch chunkID {
		case "fmt ":
			if len(chunk) < 16 {
				return nil, ErrInvalid
			}
			audioFormat = binary.LittleEndian.Uint16(chunk[0:2])
			numChannels = binary.LittleEndian.Uint16(chunk[2:4])
			sampleRate = binary.LittleEndian.Uint32(chunk[4:8])
			bitsPerSample = binary.LittleEndian.Uint16(chunk[14:16])
		case "data":
			pcmData = append(pcmData, chunk...)
		}
		offset += chunkSize
		if chunkSize&1 == 1 {
			offset++
		}
	}
	if numChannels == 0 || sampleRate == 0 || len(pcmData) == 0 {
		return nil, ErrInvalid
	}
	switch audioFormat {
	case wavFmtPCM:
		return wavPCMToPCM(pcmData, int(numChannels), int(sampleRate), int(bitsPerSample))
	case wavFmtFloat:
		return wavFloatToPCM(pcmData, int(numChannels), int(sampleRate), int(bitsPerSample))
	default:
		return nil, ErrUnsupported
	}
}

func wavPCMToPCM(data []byte, channels, sampleRate, bits int) (*PCM, error) {
	bps := bits / 8
	if bps <= 0 || channels <= 0 {
		return nil, ErrInvalid
	}
	frames := len(data) / (bps * channels)
	pcm := &PCM{}
	pcm.Constructor(channels, frames, sampleRate)
	for i := 0; i < frames; i++ {
		for c := 0; c < channels; c++ {
			off := (i*channels + c) * bps
			var s float32
			switch bits {
			case 8:
				s = (float32(data[off]) - 128) / 128
			case 16:
				v := int16(binary.LittleEndian.Uint16(data[off : off+2]))
				s = float32(v) / 32768
			case 24:
				v := int32(data[off]) | int32(data[off+1])<<8 | int32(data[off+2])<<16
				if v&0x800000 != 0 {
					v |= ^0xFFFFFF
				}
				s = float32(v) / 8388608
			case 32:
				v := int32(binary.LittleEndian.Uint32(data[off : off+4]))
				s = float32(v) / 2147483648
			default:
				return nil, ErrUnsupported
			}
			pcm.Channels[c][i] = s
		}
	}
	return pcm, nil
}

func wavFloatToPCM(data []byte, channels, sampleRate, bits int) (*PCM, error) {
	if bits != 32 && bits != 64 {
		return nil, ErrUnsupported
	}
	bps := bits / 8
	frames := len(data) / (bps * channels)
	pcm := &PCM{}
	pcm.Constructor(channels, frames, sampleRate)
	for i := 0; i < frames; i++ {
		for c := 0; c < channels; c++ {
			off := (i*channels + c) * bps
			if bits == 32 {
				u := binary.LittleEndian.Uint32(data[off : off+4])
				pcm.Channels[c][i] = math.Float32frombits(u)
			} else {
				u := binary.LittleEndian.Uint64(data[off : off+8])
				pcm.Channels[c][i] = float32(math.Float64frombits(u))
			}
		}
	}
	return pcm, nil
}

func encodeWAV(pcm *PCM, opts EncodeOptions) ([]byte, error) {
	ch := pcm.ChannelCount()
	frames := pcm.Frames()
	if opts.Float32 {
		return encodeWAVFloat(pcm, ch, frames)
	}
	bits := opts.BitDepth
	if bits == 0 {
		bits = 16
	}
	switch bits {
	case 8, 16, 24, 32:
	default:
		return nil, ErrUnsupported
	}
	bps := bits / 8
	dataSize := frames * ch * bps
	buf := bytes.NewBuffer(make([]byte, 0, 44+dataSize))
	header := make([]byte, 44)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(36+dataSize))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16)
	binary.LittleEndian.PutUint16(header[20:22], wavFmtPCM)
	binary.LittleEndian.PutUint16(header[22:24], uint16(ch))
	binary.LittleEndian.PutUint32(header[24:28], uint32(pcm.SampleRate))
	byteRate := uint32(pcm.SampleRate) * uint32(ch) * uint32(bps)
	binary.LittleEndian.PutUint32(header[28:32], byteRate)
	binary.LittleEndian.PutUint16(header[32:34], uint16(ch*bps))
	binary.LittleEndian.PutUint16(header[34:36], uint16(bits))
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], uint32(dataSize))
	buf.Write(header)

	pcmBytes := make([]byte, bps)
	for i := 0; i < frames; i++ {
		for c := 0; c < ch; c++ {
			s := clampSample(pcm.Channels[c][i])
			switch bits {
			case 8:
				pcmBytes[0] = byte(int(math.Round(float64(s)*127.5 + 128)))
			case 16:
				v := int16(math.Round(float64(s) * 32767))
				binary.LittleEndian.PutUint16(pcmBytes, uint16(v))
			case 24:
				v := int32(math.Round(float64(s) * 8388607))
				pcmBytes[0] = byte(v)
				pcmBytes[1] = byte(v >> 8)
				pcmBytes[2] = byte(v >> 16)
			case 32:
				v := int32(math.Round(float64(s) * 2147483647))
				binary.LittleEndian.PutUint32(pcmBytes, uint32(v))
			}
			buf.Write(pcmBytes)
		}
	}
	return buf.Bytes(), nil
}

func encodeWAVFloat(pcm *PCM, ch, frames int) ([]byte, error) {
	dataSize := frames * ch * 4
	buf := bytes.NewBuffer(make([]byte, 0, 44+dataSize))
	header := make([]byte, 44)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], uint32(36+dataSize))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16)
	binary.LittleEndian.PutUint16(header[20:22], wavFmtFloat)
	binary.LittleEndian.PutUint16(header[22:24], uint16(ch))
	binary.LittleEndian.PutUint32(header[24:28], uint32(pcm.SampleRate))
	binary.LittleEndian.PutUint32(header[28:32], uint32(pcm.SampleRate*ch*4))
	binary.LittleEndian.PutUint16(header[32:34], uint16(ch*4))
	binary.LittleEndian.PutUint16(header[34:36], 32)
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], uint32(dataSize))
	buf.Write(header)
	var u [4]byte
	for i := 0; i < frames; i++ {
		for c := 0; c < ch; c++ {
			binary.LittleEndian.PutUint32(u[:], math.Float32bits(pcm.Channels[c][i]))
			buf.Write(u[:])
		}
	}
	return buf.Bytes(), nil
}

func clampSample(s float32) float32 {
	if s > 1 {
		return 1
	}
	if s < -1 {
		return -1
	}
	return s
}
