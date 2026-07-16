package wgsl

import (
	"strings"
	"testing"
)

func TestLowerMSLUniform(t *testing.T) {
	const src = `
@group(0) @binding(0) var<uniform> color: vec4f;

@vertex
fn vs_main(@location(0) pos: vec2f) -> @builtin(position) vec4f {
  return vec4f(pos, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f {
  return color;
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
		"struct _gpu_uniforms",
		"float4 color",
		"constant _gpu_uniforms& _gpu_u [[buffer(0)]]",
		"return _gpu_u.color",
	} {
		if !strings.Contains(msl.Source, want) {
			t.Fatalf("missing %q in:\n%s", want, msl.Source)
		}
	}
	t.Logf("MSL uniform:\n%s", msl.Source)
}
