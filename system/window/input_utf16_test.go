package window

import "testing"

func TestFeedUTF16UnitBMP(t *testing.T) {
	out, p := feedUTF16Unit(0, 0x4E2D) // 中
	if len(out) != 1 || out[0] != '中' || p != 0 {
		t.Fatalf("got %U pending=%x", out, p)
	}
}

func TestFeedUTF16UnitEmoji(t *testing.T) {
	// 😀 U+1F600 → D83D DE00
	out, p := feedUTF16Unit(0, 0xD83D)
	if len(out) != 0 || p != 0xD83D {
		t.Fatalf("high: out=%U p=%x", out, p)
	}
	out, p = feedUTF16Unit(p, 0xDE00)
	if len(out) != 1 || out[0] != '😀' || p != 0 {
		t.Fatalf("pair: out=%U p=%x", out, p)
	}
}

func TestFeedUTF16UnitOrphanLow(t *testing.T) {
	out, p := feedUTF16Unit(0, 0xDE00)
	if len(out) != 1 || out[0] != '\uFFFD' || p != 0 {
		t.Fatalf("got %U p=%x", out, p)
	}
}

func TestFeedUTF16UnitOrphanHighThenBMP(t *testing.T) {
	out, p := feedUTF16Unit(0xD83D, 'A')
	if len(out) != 2 || out[0] != '\uFFFD' || out[1] != 'A' || p != 0 {
		t.Fatalf("got %U p=%x", out, p)
	}
}

func TestFeedUTF16UnitDoubleHigh(t *testing.T) {
	out, p := feedUTF16Unit(0xD83D, 0xD83D)
	if len(out) != 1 || out[0] != '\uFFFD' || p != 0xD83D {
		t.Fatalf("got %U p=%x", out, p)
	}
}
