package wgsl

import "testing"

func TestLowerSPIRVUniform(t *testing.T) {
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
	if len(ir.Uniforms) != 1 {
		t.Fatalf("uniforms: %+v", ir.Uniforms)
	}
	spv, err := ir.LowerSPIRV()
	if err != nil {
		t.Fatal(err)
	}
	ops := scanOpcodes(spv.Words)
	for _, want := range []uint32{spvOpTypeStruct, spvOpMemberDecorate, spvOpAccessChain, spvOpLoad} {
		if !ops[want] {
			t.Fatalf("missing opcode %d", want)
		}
	}
	entries := scanEntryPoints(spv.Words)
	for _, e := range entries {
		if e.model == spvExecModelFragment {
			if len(e.ifaces) < 2 {
				t.Fatalf("fragment ifaces want fragOut+ubo, got %v", e.ifaces)
			}
		}
	}
	t.Logf("SPIR-V uniform words=%d bound=%d", len(spv.Words), spv.Words[3])
}
