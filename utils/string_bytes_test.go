package utils

import "testing"

func TestStringHelpers(t *testing.T) {
	if !IsBlank("  \t") || IsBlank("a") {
		t.Fatal("IsBlank")
	}
	if Default("", "x") != "x" || Default("a", "x") != "a" {
		t.Fatal("Default")
	}
	if FirstNonEmpty("", "", "b") != "b" {
		t.Fatal("FirstNonEmpty")
	}
	if Truncate("你好世界", 2) != "你好..." {
		t.Fatalf("Truncate: %q", Truncate("你好世界", 2))
	}
	got := SplitTrim(" a, b , ,c ", ",")
	if len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Fatalf("SplitTrim: %#v", got)
	}
	if JoinNonEmpty(",", "a", "", "b") != "a,b" {
		t.Fatal("JoinNonEmpty")
	}
	if CollapseSpace(" a  b\tc ") != "a b c" {
		t.Fatal("CollapseSpace")
	}
	if !ContainsFold("GoLang", "lang") || !HasPrefixFold("HTTP://x", "http") {
		t.Fatal("fold helpers")
	}
	if RemoveSpace("a b\nc") != "abc" {
		t.Fatal("RemoveSpace")
	}
}

func TestBytesHelpers(t *testing.T) {
	src := []byte("hi")
	cp := CloneBytes(src)
	cp[0] = 'H'
	if src[0] != 'h' {
		t.Fatal("CloneBytes should deep copy")
	}
	if !EqualASCIIFold([]byte("Ab"), []byte("aB")) {
		t.Fatal("Equal fold")
	}
	before, after, ok := CutByte([]byte("a=b=c"), '=')
	if !ok || string(before) != "a" || string(after) != "b=c" {
		t.Fatalf("CutByte: %q %q %v", before, after, ok)
	}
	b := EnsureCap(make([]byte, 2), 64)
	if cap(b) < 64 || len(b) != 2 {
		t.Fatalf("EnsureCap len=%d cap=%d", len(b), cap(b))
	}
}
