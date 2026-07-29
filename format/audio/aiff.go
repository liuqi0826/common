package audio

import (
	"bytes"
	"encoding/binary"
	"math"
)

func decodeAIFF(data []byte) (*PCM, error) {
	if len(data) < 12 || string(data[0:4]) != "FORM" {
		return nil, ErrInvalid
	}
	formType := string(data[8:12])
	if formType != "AIFF" && formType != "AIFC" {
		return nil, ErrUnsupported
	}

	var (
		channels    int
		frames      int
		bits        int
		sampleRate  int
		compType    string
		pcmData     []byte
		ssndOffset  int
		ssndBlock   int
	)
	offset := 12
	for offset+8 <= len(data) {
		chunkID := string(data[offset : offset+4])
		chunkSize := int(binary.BigEndian.Uint32(data[offset+4 : offset+8]))
		chunkStart := offset + 8
		if chunkStart+chunkSize > len(data) {
			chunkSize = len(data) - chunkStart
		}
		chunk := data[chunkStart : chunkStart+chunkSize]
		switch chunkID {
		case "COMM":
			if len(chunk) < 18 {
				return nil, ErrInvalid
			}
			channels = int(binary.BigEndian.Uint16(chunk[0:2]))
			frames = int(binary.BigEndian.Uint32(chunk[2:6]))
			bits = int(binary.BigEndian.Uint16(chunk[6:8]))
			sampleRate = int(readIEEE80(chunk[8:18]))
			if formType == "AIFC" && len(chunk) >= 22 {
				compType = string(chunk[18:22])
			}
		case "SSND":
			if len(chunk) < 8 {
				return nil, ErrInvalid
			}
			ssndOffset = int(binary.BigEndian.Uint32(chunk[0:4]))
			ssndBlock = int(binary.BigEndian.Uint32(chunk[4:8]))
			pcmData = chunk[8:]
		}
		offset = chunkStart + chunkSize
		if chunkSize&1 == 1 {
			offset++
		}
	}
	if channels == 0 || sampleRate == 0 || len(pcmData) == 0 {
		return nil, ErrInvalid
	}
	if formType == "AIFC" && compType != "" && compType != "NONE" && compType != "twos" && compType != "sowt" {
		return nil, ErrUnsupported
	}
	start := ssndOffset + ssndBlock
	if start > len(pcmData) {
		return nil, ErrInvalid
	}
	raw := pcmData[start:]
	if frames == 0 {
		bps := bits / 8
		if bps > 0 && channels > 0 {
			frames = len(raw) / (bps * channels)
		}
	}
	return aiffPCMToPCM(raw, channels, sampleRate, bits, compType == "sowt")
}

func aiffPCMToPCM(data []byte, channels, sampleRate, bits int, littleEndian bool) (*PCM, error) {
	bps := bits / 8
	if bps <= 0 || channels <= 0 {
		return nil, ErrInvalid
	}
	frameCount := len(data) / (bps * channels)
	pcm := &PCM{}
	pcm.Constructor(channels, frameCount, sampleRate)
	read16 := binary.BigEndian.Uint16
	if littleEndian {
		read16 = binary.LittleEndian.Uint16
	}
	for i := 0; i < frameCount; i++ {
		for c := 0; c < channels; c++ {
			off := (i*channels + c) * bps
			var s float32
			switch bits {
			case 8:
				s = (float32(data[off]) - 128) / 128
			case 16:
				v := int16(read16(data[off : off+2]))
				s = float32(v) / 32768
			case 24:
				v := int32(data[off])<<16 | int32(data[off+1])<<8 | int32(data[off+2])
				if v&0x800000 != 0 {
					v |= ^0xFFFFFF
				}
				s = float32(v) / 8388608
			case 32:
				var v int32
				if littleEndian {
					v = int32(binary.LittleEndian.Uint32(data[off : off+4]))
				} else {
					v = int32(binary.BigEndian.Uint32(data[off : off+4]))
				}
				s = float32(v) / 2147483648
			default:
				return nil, ErrUnsupported
			}
			pcm.Channels[c][i] = s
		}
	}
	return pcm, nil
}

func encodeAIFF(pcm *PCM, opts EncodeOptions) ([]byte, error) {
	ch := pcm.ChannelCount()
	frames := pcm.Frames()
	bits := opts.BitDepth
	if bits == 0 {
		bits = 16
	}
	if opts.Float32 {
		return nil, ErrUnsupported
	}
	if bits != 8 && bits != 16 && bits != 24 && bits != 32 {
		return nil, ErrUnsupported
	}
	bps := bits / 8
	ssndPayload := frames * ch * bps
	comm := make([]byte, 18)
	binary.BigEndian.PutUint16(comm[0:2], uint16(ch))
	binary.BigEndian.PutUint32(comm[2:6], uint32(frames))
	binary.BigEndian.PutUint16(comm[6:8], uint16(bits))
	writeIEEE80(comm[8:18], float64(pcm.SampleRate))

	ssnd := make([]byte, 8+ssndPayload)
	binary.BigEndian.PutUint32(ssnd[0:4], 0)
	binary.BigEndian.PutUint32(ssnd[4:8], 0)
	off := 8
	pcmBytes := make([]byte, bps)
	for i := 0; i < frames; i++ {
		for c := 0; c < ch; c++ {
			s := clampSample(pcm.Channels[c][i])
			switch bits {
			case 8:
				pcmBytes[0] = byte(int(math.Round(float64(s)*127.5 + 128)))
			case 16:
				v := int16(math.Round(float64(s) * 32767))
				binary.BigEndian.PutUint16(pcmBytes, uint16(v))
			case 24:
				v := int32(math.Round(float64(s) * 8388607))
				pcmBytes[0] = byte(v >> 16)
				pcmBytes[1] = byte(v >> 8)
				pcmBytes[2] = byte(v)
			case 32:
				v := int32(math.Round(float64(s) * 2147483647))
				binary.BigEndian.PutUint32(pcmBytes, uint32(v))
			}
			copy(ssnd[off:], pcmBytes)
			off += bps
		}
	}

	var buf bytes.Buffer
	writeAIFFChunk(&buf, "FORM", func(w *bytes.Buffer) {
		w.WriteString("AIFF")
		writeAIFFChunk(w, "COMM", func(w *bytes.Buffer) { w.Write(comm) })
		writeAIFFChunk(w, "SSND", func(w *bytes.Buffer) { w.Write(ssnd) })
	})
	return buf.Bytes(), nil
}

func writeAIFFChunk(buf *bytes.Buffer, id string, body func(*bytes.Buffer)) {
	var inner bytes.Buffer
	body(&inner)
	data := inner.Bytes()
	buf.WriteString(id)
	size := make([]byte, 4)
	binary.BigEndian.PutUint32(size, uint32(len(data)))
	buf.Write(size)
	buf.Write(data)
	if len(data)%2 == 1 {
		buf.WriteByte(0)
	}
}

// readIEEE80 解析 AIFF 80-bit 扩展精度采样率。
func readIEEE80(b []byte) float64 {
	if len(b) < 10 {
		return 44100
	}
	exp := int(b[0])&0x7F - 63
	sign := (b[0] & 0x80) != 0
	var mant uint64
	for i := 1; i < 10; i++ {
		mant = mant<<8 | uint64(b[i])
	}
	f := math.Ldexp(float64(mant), exp-63)
	if sign {
		f = -f
	}
	if f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return 44100
	}
	return f
}

func writeIEEE80(b []byte, rate float64) {
	if len(b) < 10 {
		return
	}
	if rate <= 0 {
		rate = 44100
	}
	exp := 0
	mant := rate
	for mant >= 1 && exp < 127 {
		mant /= 2
		exp++
	}
	for mant < 0.5 && exp > 0 {
		mant *= 2
		exp--
	}
	u := uint64(mant * (1 << 63))
	b[0] = byte(exp + 63)
	for i := 9; i >= 1; i-- {
		b[i] = byte(u & 0xFF)
		u >>= 8
	}
}
