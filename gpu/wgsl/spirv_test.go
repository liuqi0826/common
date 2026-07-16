package wgsl

import (
	"testing"
)

func TestLowerSPIRVTriangle(t *testing.T) {
	m, err := Parse(triangleWGSL)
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
	if len(spv.Words) < 20 {
		t.Fatalf("too few words: %d", len(spv.Words))
	}
	if spv.Words[0] != spirvMagic {
		t.Fatalf("magic: %#x", spv.Words[0])
	}
	if spv.Words[1] != 0x00010000 {
		t.Fatalf("version: %#x", spv.Words[1])
	}
	bound := spv.Words[3]
	if bound < 10 {
		t.Fatalf("bound too small: %d", bound)
	}

	entries := scanEntryPoints(spv.Words)
	if len(entries) != 2 {
		t.Fatalf("entry points: %+v", entries)
	}
	var hasV, hasF bool
	for _, e := range entries {
		switch e.model {
		case spvExecModelVertex:
			if e.name != "vs_main" {
				t.Fatalf("vertex name: %q", e.name)
			}
			if len(e.ifaces) != 2 {
				t.Fatalf("vertex ifaces: %v", e.ifaces)
			}
			hasV = true
		case spvExecModelFragment:
			if e.name != "fs_main" {
				t.Fatalf("fragment name: %q", e.name)
			}
			if len(e.ifaces) != 1 {
				t.Fatalf("fragment ifaces: %v", e.ifaces)
			}
			hasF = true
		}
	}
	if !hasV || !hasF {
		t.Fatalf("missing stages: %+v", entries)
	}

	ops := scanOpcodes(spv.Words)
	for _, want := range []uint32{
		spvOpCapability,
		spvOpMemoryModel,
		spvOpEntryPoint,
		spvOpExecutionMode,
		spvOpDecorate,
		spvOpTypeVoid,
		spvOpTypeFloat,
		spvOpTypeInt,
		spvOpTypeVector,
		spvOpTypeArray,
		spvOpConstant,
		spvOpFunction,
		spvOpLabel,
		spvOpVariable,
		spvOpLoad,
		spvOpStore,
		spvOpAccessChain,
		spvOpCompositeConstruct,
		spvOpReturn,
		spvOpFunctionEnd,
	} {
		if !ops[want] {
			t.Fatalf("missing opcode %d", want)
		}
	}

	bin := spv.Bytes()
	if len(bin) != len(spv.Words)*4 {
		t.Fatalf("bytes len %d", len(bin))
	}
	t.Logf("SPIR-V: %d words, bound=%d", len(spv.Words), bound)
}

type spvEntry struct {
	model  uint32
	name   string
	ifaces []uint32
}

func scanEntryPoints(words []uint32) []spvEntry {
	var out []spvEntry
	i := 5 // 跳过文件头
	for i < len(words) {
		wc := words[i] >> 16
		op := words[i] & 0xffff
		if wc == 0 || int(wc) > len(words)-i {
			break
		}
		if op == spvOpEntryPoint && wc >= 4 {
			e := spvEntry{model: words[i+1]}
			// words[i+2] = 函数 id；随后是字符串，再是接口列表
			rest := words[i+3 : i+int(wc)]
			name, nwords := decodeSPIRVString(rest)
			e.name = name
			e.ifaces = append([]uint32{}, rest[nwords:]...)
			out = append(out, e)
		}
		i += int(wc)
	}
	return out
}

func decodeSPIRVString(words []uint32) (string, int) {
	var b []byte
	for i, w := range words {
		b = append(b,
			byte(w),
			byte(w>>8),
			byte(w>>16),
			byte(w>>24),
		)
		for j := 0; j < 4; j++ {
			if b[len(b)-4+j] == 0 {
				// 在空字符处截断
				s := string(b[:len(b)-4+j])
				return s, i + 1
			}
		}
	}
	return string(b), len(words)
}

func scanOpcodes(words []uint32) map[uint32]bool {
	ops := map[uint32]bool{}
	i := 5
	for i < len(words) {
		wc := words[i] >> 16
		op := words[i] & 0xffff
		if wc == 0 || int(wc) > len(words)-i {
			break
		}
		ops[op] = true
		i += int(wc)
	}
	return ops
}
