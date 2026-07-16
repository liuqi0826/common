package utils

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsBlank 在去掉首尾空白后是否为空。
func IsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

// Default 在 s 为空（或仅空白，若 trim 为 true）时返回 def。
func Default(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// DefaultBlank 在 IsBlank(s) 时返回 def。
func DefaultBlank(s, def string) string {
	if IsBlank(s) {
		return def
	}
	return s
}

// FirstNonEmpty 返回第一个非空字符串。
func FirstNonEmpty(parts ...string) string {
	for _, p := range parts {
		if p != "" {
			return p
		}
	}
	return ""
}

// Truncate 按rune截断到最多 n 个字符；n<=0 返回空串。超出时追加 omit（默认 "..."）。
func Truncate(s string, n int, omit ...string) string {
	if n <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	suffix := "..."
	if len(omit) > 0 {
		suffix = omit[0]
	}
	var b strings.Builder
	b.Grow(n*3 + len(suffix))
	i := 0
	for _, r := range s {
		if i >= n {
			break
		}
		b.WriteRune(r)
		i++
	}
	b.WriteString(suffix)
	return b.String()
}

// SplitTrim 按 sep 分割并 TrimSpace，丢弃空段。
func SplitTrim(s, sep string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinNonEmpty 用 sep 连接非空片段。
func JoinNonEmpty(sep string, parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

// CollapseSpace 将连续空白折叠为单个空格并 Trim。
func CollapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// HasPrefixFold / HasSuffixFold 大小写不敏感前后缀判断。
func HasPrefixFold(s, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
}

func HasSuffixFold(s, suffix string) bool {
	return strings.HasSuffix(strings.ToLower(s), strings.ToLower(suffix))
}

// ContainsFold 大小写不敏感包含。
func ContainsFold(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// MapChars 对每个 rune 应用 fn。
func MapChars(s string, fn func(rune) rune) string {
	return strings.Map(fn, s)
}

// RemoveSpace 移除全部空白字符。
func RemoveSpace(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}
