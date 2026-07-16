package wgsl

import (
	"strings"
	"testing"
)

func TestLowerHLSLTriangle(t *testing.T) {
	m, err := Parse(triangleWGSL)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	hlsl, err := ir.LowerHLSL()
	if err != nil {
		t.Fatal(err)
	}
	if hlsl.VSEntry != "vs_main" || hlsl.PSEntry != "fs_main" {
		t.Fatalf("entries: %s / %s", hlsl.VSEntry, hlsl.PSEntry)
	}
	if hlsl.VSProfile != "vs_5_0" || hlsl.PSProfile != "ps_5_0" {
		t.Fatalf("profiles: %s / %s", hlsl.VSProfile, hlsl.PSProfile)
	}
	src := hlsl.Source
	for _, want := range []string{
		"float4 vs_main(uint vi : SV_VertexID) : SV_POSITION",
		"float2 pos[3] =",
		"float2(0.0f, 0.5f)",
		"float2(-0.5f, -0.5f)",
		"float2(0.5f, -0.5f)",
		"return float4(pos[vi], 0.0f, 1.0f)",
		"float4 fs_main() : SV_TARGET0",
		"return float4(1.0f, 0.2f, 0.1f, 1.0f)",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("missing %q in:\n%s", want, src)
		}
	}
	t.Logf("HLSL:\n%s", src)
}

func TestLowerHLSLReplacesW2Semantics(t *testing.T) {
	// W3.5 交付物：HLSL 由 WGSL IR 导出，而非 W2 硬编码彩色三角形。
	m, err := Parse(triangleWGSL)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	hlsl, err := ir.LowerHLSL()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hlsl.Source, "VSMain") || strings.Contains(hlsl.Source, "PSMain") {
		t.Fatal("should use WGSL entry names, not W2 VSMain/PSMain")
	}
	if !strings.Contains(hlsl.Source, "0.2f") {
		t.Fatal("expected WGSL fragment color channel 0.2")
	}
}
