package wgsl

import (
	"strings"
	"testing"
)

func TestLowerMSLTriangle(t *testing.T) {
	m, err := Parse(triangleWGSL)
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
	src := msl.Source
	for _, want := range []string{
		"#include <metal_stdlib>",
		"using namespace metal;",
		"struct vs_main_out",
		"[[position]]",
		"vertex vs_main_out vs_main(",
		"uint vi [[vertex_id]]",
		"float2 pos[3] =",
		"float2(0.0, 0.5)",
		"float2(-0.5, -0.5)",
		"float2(0.5, -0.5)",
		"out.value = float4(pos[vi], 0.0, 1.0)",
		"return out;",
		"fragment float4 fs_main()",
		"[[color(0)]]",
		"return float4(1.0, 0.2, 0.1, 1.0)",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("missing %q in:\n%s", want, src)
		}
	}
	t.Logf("MSL:\n%s", src)
}
