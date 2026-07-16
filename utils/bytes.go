package utils

import "bytes"

// CloneBytes 复制字节切片；b 为 nil 时返回 nil。
func CloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// EqualASCIIFold 按 ASCII 大小写不敏感比较。
func EqualASCIIFold(a, b []byte) bool {
	return bytes.EqualFold(a, b)
}

// CutByte 在第一个 sep 处切开，类似 strings.Cut。
func CutByte(b []byte, sep byte) (before, after []byte, found bool) {
	i := bytes.IndexByte(b, sep)
	if i < 0 {
		return b, nil, false
	}
	return b[:i], b[i+1:], true
}

// TrimSpaceBytes 去掉首尾 ASCII/Unicode 空白（委托 bytes.TrimSpace）。
func TrimSpaceBytes(b []byte) []byte {
	return bytes.TrimSpace(b)
}

// EnsureCap 保证切片容量至少 n，必要时扩容（不改变长度内容语义以外的 len）。
func EnsureCap(b []byte, n int) []byte {
	if cap(b) >= n {
		return b
	}
	out := make([]byte, len(b), n)
	copy(out, b)
	return out
}
