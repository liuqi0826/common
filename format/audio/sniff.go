package audio

// sniffMP3 检测 ID3v2 或帧同步字。
func sniffMP3(data []byte) bool {
	if len(data) < 3 {
		return false
	}
	if data[0] == 'I' && data[1] == 'D' && data[2] == '3' {
		return true
	}
	for i := 0; i+2 < len(data) && i < 4096; i++ {
		if data[i] == 0xFF && (data[i+1]&0xE0) == 0xE0 {
			return true
		}
	}
	return false
}
