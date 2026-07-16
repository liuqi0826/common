package wgsl

import (
	"strings"
	"testing"
)

func TestLowerHLSLCompute(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;

@compute @workgroup_size(1)
fn cs_main() {
  outBuf[0] = 42;
}
`
	m, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Ast.Globals) != 1 || m.Ast.Globals[0].AddressSpace != "storage" {
		t.Fatalf("globals: %+v", m.Ast.Globals)
	}
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	if len(ir.Storages) != 1 || ir.Entry(StageCompute) == nil {
		t.Fatalf("ir: storages=%+v funcs=%d", ir.Storages, len(ir.Functions))
	}
	hlsl, err := ir.LowerHLSL()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"RWStructuredBuffer<uint> outBuf : register(u0)",
		"[numthreads(1,1,1)]",
		"void cs_main()",
		"outBuf[0u] = 42u",
	} {
		if !strings.Contains(hlsl.Source, want) {
			t.Fatalf("missing %q in:\n%s", want, hlsl.Source)
		}
	}
	if hlsl.CSEntry != "cs_main" || hlsl.CSProfile != "cs_5_0" {
		t.Fatalf("entry/profile: %q %q", hlsl.CSEntry, hlsl.CSProfile)
	}
	t.Logf("HLSL:\n%s", hlsl.Source)
}
