package wgsl

import (
	"strings"
	"testing"
)

func TestLowerMSLVertexAttrib(t *testing.T) {
	const src = `
@vertex
fn vs_main(@location(0) pos: vec2f) -> @builtin(position) vec4f {
  return vec4f(pos, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(1.0, 0.2, 0.1, 1.0);
}
`
	m, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	msl, err := ir.LowerMSL()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"float2 pos [[attribute(0)]]",
		"[[position]]",
		"[[color(0)]]",
	} {
		if !strings.Contains(msl.Source, want) {
			t.Fatalf("missing %q in:\n%s", want, msl.Source)
		}
	}
	if strings.Contains(msl.Source, "stage_in") {
		t.Fatal("unexpected stage_in for vertex attribute")
	}
	t.Logf("MSL attrib:\n%s", msl.Source)
}
