package wgsl

import (
	"fmt"
	"strings"
)

// MSLModule 是着色器模块对应的 Metal Shading Language 源码。
type MSLModule struct {
	Source string
}

// LowerMSL 将 IR 模块降低为 MSL 文本（三角形子集，W3.4 / N11 compute）。
func (this *IRModule) LowerMSL() (*MSLModule, error) {
	if this == nil {
		return nil, fmt.Errorf("wgsl msl: nil ir")
	}
	if cs := this.Entry(StageCompute); cs != nil {
		return lowerMSLCompute(this, cs)
	}
	vs := this.Entry(StageVertex)
	fs := this.Entry(StageFragment)
	if vs == nil || fs == nil {
		return nil, fmt.Errorf("wgsl msl: need vertex and fragment entries")
	}
	if err := validateMSLUniforms(this.Uniforms); err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("#include <metal_stdlib>\n")
	b.WriteString("using namespace metal;\n\n")
	if err := writeMSLUniforms(&b, this.Uniforms); err != nil {
		return nil, err
	}
	if err := writeMSLFunc(&b, vs, this.Uniforms); err != nil {
		return nil, err
	}
	b.WriteByte('\n')
	if err := writeMSLFunc(&b, fs, this.Uniforms); err != nil {
		return nil, err
	}
	return &MSLModule{Source: b.String()}, nil
}

func lowerMSLCompute(m *IRModule, cs *IRFunc) (*MSLModule, error) {
	if err := validateMSLStorages(m.Storages); err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("#include <metal_stdlib>\n")
	b.WriteString("using namespace metal;\n\n")
	fmt.Fprintf(&b, "kernel void %s(", cs.Name)
	for i, s := range m.Storages {
		if i > 0 {
			b.WriteString(", ")
		}
		elem := "uint"
		if s.Type.Kind == IRTypeArray && s.Type.Elem != nil {
			t, err := mslType(*s.Type.Elem)
			if err != nil {
				return nil, err
			}
			elem = t
		}
		fmt.Fprintf(&b, "device %s* %s [[buffer(%d)]]", elem, s.Name, s.Binding)
	}
	b.WriteString(") {\n")
	rw := storageRewrite(m.Storages)
	for _, st := range cs.Body {
		if err := writeMSLStmt(&b, st, "", rw); err != nil {
			return nil, err
		}
	}
	b.WriteString("}\n")
	return &MSLModule{Source: b.String()}, nil
}

func validateMSLStorages(storages []IRStorage) error {
	if len(storages) != 1 {
		return fmt.Errorf("msl: N11 only supports one storage buffer, got %d", len(storages))
	}
	s := storages[0]
	if s.Group != 0 || s.Binding != 0 {
		return fmt.Errorf("msl: N11 only supports @group(0) @binding(0)")
	}
	if !s.ReadWrite {
		return fmt.Errorf("msl: N11 only supports read_write storage")
	}
	if s.Type.Kind != IRTypeArray || s.Type.Elem == nil || s.Type.Elem.Kind != IRTypeU32 {
		return fmt.Errorf("msl: N11 only supports array<u32> storage, got %s", s.Type)
	}
	return nil
}

func storageRewrite(storages []IRStorage) map[string]string {
	// device 指针已命名；标识符无需改写，
	// 但保持 map 为空——下标表达式直接使用名字。
	_ = storages
	return nil
}

func validateMSLUniforms(uniforms []IRUniform) error {
	if len(uniforms) == 0 {
		return nil
	}
	for _, u := range uniforms {
		if u.Group != 0 || u.Binding != 0 {
			return fmt.Errorf("msl: N8 only supports @group(0) @binding(0), got group=%d binding=%d", u.Group, u.Binding)
		}
		if u.Type.Kind != IRTypeVec4F {
			return fmt.Errorf("msl: N8 only supports vec4f uniforms, got %s", u.Type)
		}
	}
	return nil
}

func writeMSLUniforms(b *strings.Builder, uniforms []IRUniform) error {
	if len(uniforms) == 0 {
		return nil
	}
	b.WriteString("struct _gpu_uniforms {\n")
	for _, u := range uniforms {
		ty, err := mslType(u.Type)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "  %s %s;\n", ty, u.Name)
	}
	b.WriteString("};\n\n")
	return nil
}

func writeMSLFunc(b *strings.Builder, fn *IRFunc, uniforms []IRUniform) error {
	switch fn.Stage {
	case StageVertex:
		return writeMSLVertex(b, fn, uniforms)
	case StageFragment:
		return writeMSLFragment(b, fn, uniforms)
	default:
		return fmt.Errorf("wgsl msl: unsupported stage %q", fn.Stage)
	}
}

func uniformRewrite(uniforms []IRUniform) map[string]string {
	if len(uniforms) == 0 {
		return nil
	}
	m := make(map[string]string, len(uniforms))
	for _, u := range uniforms {
		m[u.Name] = "_gpu_u." + u.Name
	}
	return m
}

func writeMSLVertex(b *strings.Builder, fn *IRFunc, uniforms []IRUniform) error {
	outName := fn.Name + "_out"
	retTy, err := mslType(fn.Result.Type)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "struct %s {\n  %s value [[position]];\n};\n\n", outName, retTy)
	fmt.Fprintf(b, "vertex %s %s(", outName, fn.Name)
	for i, p := range fn.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		pt, err := mslType(p.Type)
		if err != nil {
			return err
		}
		attr, err := mslParamAttr(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s %s %s", pt, p.Name, attr)
	}
	if usesUniform(fn, uniforms) {
		if len(fn.Params) > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "constant _gpu_uniforms& _gpu_u [[buffer(%d)]]", uniforms[0].Binding)
	}
	b.WriteString(") {\n")
	fmt.Fprintf(b, "  %s out;\n", outName)
	rw := uniformRewrite(uniforms)
	for _, st := range fn.Body {
		if err := writeMSLStmt(b, st, "out.value", rw); err != nil {
			return err
		}
	}
	b.WriteString("  return out;\n}\n")
	return nil
}

func writeMSLFragment(b *strings.Builder, fn *IRFunc, uniforms []IRUniform) error {
	retTy, err := mslType(fn.Result.Type)
	if err != nil {
		return err
	}
	retAttr := ""
	if fn.Result.Location >= 0 {
		retAttr = fmt.Sprintf(" [[color(%d)]]", fn.Result.Location)
	}
	fmt.Fprintf(b, "fragment %s %s(", retTy, fn.Name)
	n := 0
	for _, p := range fn.Params {
		if n > 0 {
			b.WriteString(", ")
		}
		pt, err := mslType(p.Type)
		if err != nil {
			return err
		}
		attr, err := mslParamAttr(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s %s %s", pt, p.Name, attr)
		n++
	}
	if usesUniform(fn, uniforms) {
		if n > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "constant _gpu_uniforms& _gpu_u [[buffer(%d)]]", uniforms[0].Binding)
	}
	b.WriteString(")")
	b.WriteString(retAttr)
	b.WriteString(" {\n")
	rw := uniformRewrite(uniforms)
	for _, st := range fn.Body {
		if err := writeMSLStmt(b, st, "", rw); err != nil {
			return err
		}
	}
	b.WriteString("}\n")
	return nil
}

func mslParamAttr(p IRParam) (string, error) {
	switch p.Builtin {
	case IRBuiltinVertexIndex:
		return "[[vertex_id]]", nil
	case IRBuiltinNone:
		if p.Location >= 0 {
			return fmt.Sprintf("[[attribute(%d)]]", p.Location), nil
		}
		return "", nil
	default:
		return "", fmt.Errorf("msl: unsupported param builtin on %s", p.Name)
	}
}

func writeMSLStmt(b *strings.Builder, st IRStmt, vertexOutAssign string, rw map[string]string) error {
	switch s := st.(type) {
	case *IRVar:
		if s.Type.Kind == IRTypeArray {
			return writeMSLArrayVar(b, s, rw)
		}
		ty, err := mslType(s.Type)
		if err != nil {
			return err
		}
		init, err := mslExpr(s.Init, rw)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "  %s %s = %s;\n", ty, s.Name, init)
		return nil
	case *IRReturn:
		if s.Value == nil {
			b.WriteString("  return;\n")
			return nil
		}
		val, err := mslExpr(s.Value, rw)
		if err != nil {
			return err
		}
		if vertexOutAssign != "" {
			fmt.Fprintf(b, "  %s = %s;\n", vertexOutAssign, val)
			return nil
		}
		fmt.Fprintf(b, "  return %s;\n", val)
		return nil
	case *IRAssign:
		dest, err := mslExpr(s.Dest, rw)
		if err != nil {
			return err
		}
		val, err := mslExpr(s.Value, rw)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "  %s = %s;\n", dest, val)
		return nil
	default:
		return fmt.Errorf("msl: unsupported stmt %T", st)
	}
}

func writeMSLArrayVar(b *strings.Builder, s *IRVar, rw map[string]string) error {
	if s.Type.Elem == nil {
		return fmt.Errorf("msl: array without elem")
	}
	elem, err := mslType(*s.Type.Elem)
	if err != nil {
		return err
	}
	init, err := mslExpr(s.Init, rw)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "  %s %s[%d] = %s;\n", elem, s.Name, s.Type.Len, init)
	return nil
}

func mslType(t IRType) (string, error) {
	switch t.Kind {
	case IRTypeVoid:
		return "void", nil
	case IRTypeF32:
		return "float", nil
	case IRTypeU32:
		return "uint", nil
	case IRTypeVec2F:
		return "float2", nil
	case IRTypeVec3F:
		return "float3", nil
	case IRTypeVec4F:
		return "float4", nil
	case IRTypeArray:
		if t.Elem == nil {
			return "", fmt.Errorf("array without elem")
		}
		elem, err := mslType(*t.Elem)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s[%d]", elem, t.Len), nil
	default:
		return "", fmt.Errorf("msl: unsupported type %s", t)
	}
}

func mslExpr(e IRExpr, rw map[string]string) (string, error) {
	switch x := e.(type) {
	case *IRIdent:
		if rw != nil {
			if alt, ok := rw[x.Name]; ok {
				return alt, nil
			}
		}
		return x.Name, nil
	case *IRFloat:
		return mslFloat(x.Value), nil
	case *IRUint:
		return fmt.Sprintf("%du", x.Value), nil
	case *IRIndex:
		base, err := mslExpr(x.Base, rw)
		if err != nil {
			return "", err
		}
		idx, err := mslExpr(x.Index, rw)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s[%s]", base, idx), nil
	case *IRConstruct:
		return mslConstruct(x, rw)
	default:
		return "", fmt.Errorf("msl: unsupported expr %T", e)
	}
}

func mslConstruct(c *IRConstruct, rw map[string]string) (string, error) {
	args := make([]string, len(c.Args))
	for i, a := range c.Args {
		s, err := mslExpr(a, rw)
		if err != nil {
			return "", err
		}
		args[i] = s
	}
	joined := strings.Join(args, ", ")
	switch c.Typ.Kind {
	case IRTypeVec2F:
		return "float2(" + joined + ")", nil
	case IRTypeVec3F:
		return "float3(" + joined + ")", nil
	case IRTypeVec4F:
		return "float4(" + joined + ")", nil
	case IRTypeArray:
		return "{ " + joined + " }", nil
	default:
		return "", fmt.Errorf("msl: unsupported ctor %s", c.Typ)
	}
}

func mslFloat(v float32) string {
	// 生成 MSL 可接受的十进制形式；整数结果保留尾部 .0。
	s := fmt.Sprintf("%g", v)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}
