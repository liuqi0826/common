package wgsl

import (
	"strings"
	"testing"
)

func TestLowerMSLCompute(t *testing.T) {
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
	msl, err := ir.LowerMSL()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"kernel void cs_main(",
		"device uint* outBuf [[buffer(0)]]",
		"outBuf[0u] = 42u",
	} {
		if !strings.Contains(msl.Source, want) {
			t.Fatalf("missing %q in:\n%s", want, msl.Source)
		}
	}
	t.Logf("MSL compute:\n%s", msl.Source)
}
