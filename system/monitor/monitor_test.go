package monitor

import "testing"

func TestPrimary(t *testing.T) {
	m := GetPrimaryMonitor()
	if m == nil {
		t.Fatal("nil")
	}
	if m.VideoMode().Width <= 0 {
		t.Fatalf("%#v", m.VideoMode())
	}
	if len(GetMonitors()) == 0 {
		t.Fatal("empty")
	}
}
