package wgsl

import "testing"

func TestLowerIRTriangle(t *testing.T) {
	m, err := Parse(triangleWGSL)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := m.LowerIR()
	if err != nil {
		t.Fatal(err)
	}
	if len(ir.Functions) != 2 {
		t.Fatalf("functions: %d", len(ir.Functions))
	}

	vs := ir.Entry(StageVertex)
	if vs == nil || vs.Name != "vs_main" {
		t.Fatalf("vs: %#v", vs)
	}
	if len(vs.Params) != 1 {
		t.Fatalf("vs params: %+v", vs.Params)
	}
	p := vs.Params[0]
	if p.Name != "vi" || p.Type.Kind != IRTypeU32 || p.Builtin != IRBuiltinVertexIndex || p.Location != -1 {
		t.Fatalf("vi: %+v", p)
	}
	if vs.Result.Type.Kind != IRTypeVec4F || vs.Result.Builtin != IRBuiltinPosition || vs.Result.Location != -1 {
		t.Fatalf("vs result: %+v", vs.Result)
	}
	if len(vs.Body) != 2 {
		t.Fatalf("vs body: %d", len(vs.Body))
	}

	v0, ok := vs.Body[0].(*IRVar)
	if !ok || v0.Name != "pos" || v0.Type.Kind != IRTypeArray || v0.Type.Len != 3 {
		t.Fatalf("pos var: %#v", vs.Body[0])
	}
	if v0.Type.Elem == nil || v0.Type.Elem.Kind != IRTypeVec2F {
		t.Fatalf("pos elem: %#v", v0.Type.Elem)
	}
	ctor, ok := v0.Init.(*IRConstruct)
	if !ok || len(ctor.Args) != 3 {
		t.Fatalf("pos init: %#v", v0.Init)
	}
	// 第二个顶点应为折叠后的负值：(-0.5, -0.5)
	v1, ok := ctor.Args[1].(*IRConstruct)
	if !ok || len(v1.Args) != 2 {
		t.Fatalf("v1: %#v", ctor.Args[1])
	}
	for i, a := range v1.Args {
		f, ok := a.(*IRFloat)
		if !ok || f.Value != -0.5 {
			t.Fatalf("v1[%d]=%#v", i, a)
		}
	}

	ret, ok := vs.Body[1].(*IRReturn)
	if !ok {
		t.Fatalf("return: %#v", vs.Body[1])
	}
	rc, ok := ret.Value.(*IRConstruct)
	if !ok || rc.Typ.Kind != IRTypeVec4F || len(rc.Args) != 3 {
		t.Fatalf("return ctor: %#v", ret.Value)
	}
	idx, ok := rc.Args[0].(*IRIndex)
	if !ok || idx.Typ.Kind != IRTypeVec2F {
		t.Fatalf("index: %#v", rc.Args[0])
	}
	if id, ok := idx.Base.(*IRIdent); !ok || id.Name != "pos" {
		t.Fatalf("index base: %#v", idx.Base)
	}
	if id, ok := idx.Index.(*IRIdent); !ok || id.Name != "vi" || id.Typ.Kind != IRTypeU32 {
		t.Fatalf("index: %#v", idx.Index)
	}
	if f, ok := rc.Args[1].(*IRFloat); !ok || f.Value != 0 {
		t.Fatalf("z: %#v", rc.Args[1])
	}
	if f, ok := rc.Args[2].(*IRFloat); !ok || f.Value != 1 {
		t.Fatalf("w: %#v", rc.Args[2])
	}

	fs := ir.Entry(StageFragment)
	if fs == nil || fs.Name != "fs_main" {
		t.Fatalf("fs: %#v", fs)
	}
	if len(fs.Params) != 0 {
		t.Fatalf("fs params: %+v", fs.Params)
	}
	if fs.Result.Type.Kind != IRTypeVec4F || fs.Result.Builtin != IRBuiltinNone || fs.Result.Location != 0 {
		t.Fatalf("fs result: %+v", fs.Result)
	}
	if len(fs.Body) != 1 {
		t.Fatalf("fs body: %d", len(fs.Body))
	}
	fsRet, ok := fs.Body[0].(*IRReturn)
	if !ok {
		t.Fatalf("fs return: %#v", fs.Body[0])
	}
	color, ok := fsRet.Value.(*IRConstruct)
	if !ok || len(color.Args) != 4 {
		t.Fatalf("color: %#v", fsRet.Value)
	}
	want := []float32{1.0, 0.2, 0.1, 1.0}
	for i, w := range want {
		f, ok := color.Args[i].(*IRFloat)
		if !ok || f.Value != w {
			t.Fatalf("color[%d]=%#v want %v", i, color.Args[i], w)
		}
	}
}

func TestLowerIRRejectsUnknownBuiltin(t *testing.T) {
	src := `
@vertex
fn vs_main(@builtin(instance_index) i: u32) -> @builtin(position) vec4f {
  return vec4f(0.0, 0.0, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(1.0, 0.0, 0.0, 1.0);
}
`
	m, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.LowerIR(); err == nil {
		t.Fatal("expected error for unsupported builtin")
	}
}
