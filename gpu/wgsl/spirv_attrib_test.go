package wgsl

import (
	"testing"
)

func TestLowerSPIRVVertexAttrib(t *testing.T) {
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
	spv, err := ir.LowerSPIRV()
	if err != nil {
		t.Fatal(err)
	}
	entries := scanEntryPoints(spv.Words)
	found := false
	for _, e := range entries {
		if e.model == spvExecModelVertex {
			found = true
			if len(e.ifaces) != 2 {
				t.Fatalf("vertex ifaces want 2 (location+position), got %v", e.ifaces)
			}
		}
	}
	if !found {
		t.Fatal("missing vertex entry")
	}
	ops := scanOpcodes(spv.Words)
	if !ops[spvOpDecorate] {
		t.Fatal("missing OpDecorate")
	}
	if !ops[spvOpLoad] {
		t.Fatal("missing OpLoad")
	}
	t.Logf("SPIR-V words=%d bound=%d", len(spv.Words), spv.Words[3])
}
