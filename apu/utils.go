package apu

import "math"

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clearFloat32(s []float32) {
	for i := range s {
		s[i] = 0
	}
}

func mixAdd(dst, src []float32) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	for i := 0; i < n; i++ {
		dst[i] += src[i]
	}
}

func applyGain(dst []float32, gain float64) {
	g := float32(gain)
	for i := range dst {
		dst[i] *= g
	}
}

func copyFloat32(dst, src []float32) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	copy(dst[:n], src[:n])
	for i := n; i < len(dst); i++ {
		dst[i] = 0
	}
}

func dbToGain(db float64) float64 {
	return math.Pow(10, db/20)
}

func gainToDb(g float64) float64 {
	if g <= 0 {
		return -math.MaxFloat64
	}
	return 20 * math.Log10(g)
}

// Interleave 将 planar float32 声道打包为交错 PCM float32。
func Interleave(planar [][]float32, frames int) []float32 {
	ch := len(planar)
	out := make([]float32, frames*ch)
	for i := 0; i < frames; i++ {
		for c := 0; c < ch; c++ {
			if i < len(planar[c]) {
				out[i*ch+c] = planar[c][i]
			}
		}
	}
	return out
}

// Float32ToInt16 将 [-1,1] 范围的 float32 样本转为小端 PCM int16 字节。
func Float32ToInt16(samples []float32) []byte {
	out := make([]byte, len(samples)*2)
	for i, s := range samples {
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		v := int16(math.Round(float64(s) * 32767))
		out[i*2] = byte(v)
		out[i*2+1] = byte(v >> 8)
	}
	return out
}

// Int16ToFloat32 将小端交错 PCM int16 样本转为 float32。
func Int16ToFloat32(data []byte) []float32 {
	n := len(data) / 2
	out := make([]float32, n)
	for i := 0; i < n; i++ {
		v := int16(data[i*2]) | int16(data[i*2+1])<<8
		out[i] = float32(v) / 32768
	}
	return out
}
