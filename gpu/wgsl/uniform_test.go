package wgsl

import (
	"strings"
	"testing"
)

func TestLowerHLSLUniform(t *testing.T) {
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
	if len(m.Ast.Globals) != 1 || m.Ast.Globals[0].Name != "color" {
		t.Fatalf("globals: %+v", m.Ast.Globals)
	}
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	if len(ir.Uniforms) != 1 || ir.Uniforms[0].Name != "color" {
		t.Fatalf("uniforms: %+v", ir.Uniforms)
	}
	hlsl, err := ir.LowerHLSL()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"cbuffer _gpu_uniforms : register(b0)",
		"float4 color;",
		"return color;",
	} {
		if !strings.Contains(hlsl.Source, want) {
			t.Fatalf("missing %q in:\n%s", want, hlsl.Source)
		}
	}
	t.Logf("HLSL:\n%s", hlsl.Source)
}
