package window

// feedUTF16Unit 合并 Windows WM_CHAR 送来的 UTF-16 代码单元。
// pending 为尚未配对的高代理（0 表示无）；返回本步应派发的 rune 与新的 pending。
// 孤立的高/低代理替换为 U+FFFD。
func feedUTF16Unit(pending uint16, unit uint16) (out []rune, newPending uint16) {
	switch {
	case unit >= 0xD800 && unit <= 0xDBFF: // high surrogate
		if pending != 0 {
			out = append(out, '\uFFFD')
		}
		return out, unit
	case unit >= 0xDC00 && unit <= 0xDFFF: // low surrogate
		if pending != 0 {
			r := 0x10000 + (rune(pending)-0xD800)<<10 + (rune(unit) - 0xDC00)
			return []rune{r}, 0
		}
		return []rune{'\uFFFD'}, 0
	default:
		if pending != 0 {
			out = append(out, '\uFFFD')
		}
		out = append(out, rune(unit))
		return out, 0
	}
}
