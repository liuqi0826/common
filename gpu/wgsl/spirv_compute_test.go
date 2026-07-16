package wgsl

import "testing"

func TestLowerSPIRVCompute(t *testing.T) {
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
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	spv, err := ir.LowerSPIRV()
	if err != nil {
		t.Fatal(err)
	}
	ops := scanOpcodes(spv.Words)
	for _, want := range []uint32{spvOpTypeRuntimeArray, spvOpStore, spvOpAccessChain} {
		if !ops[want] {
			t.Fatalf("missing opcode %d", want)
		}
	}
	entries := scanEntryPoints(spv.Words)
	found := false
	for _, e := range entries {
		if e.model == spvExecModelGLCompute {
			found = true
			if len(e.ifaces) < 1 {
				t.Fatalf("compute ifaces: %v", e.ifaces)
			}
		}
	}
	if !found {
		t.Fatal("missing GLCompute entry")
	}
	t.Logf("SPIR-V compute words=%d bound=%d", len(spv.Words), spv.Words[3])
}
