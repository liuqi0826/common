package wgsl

import "testing"

const triangleWGSL = `
@vertex
fn vs_main(@builtin(vertex_index) vi: u32) -> @builtin(position) vec4f {
  var pos = array<vec2f, 3>(
    vec2f(0.0, 0.5),
    vec2f(-0.5, -0.5),
    vec2f(0.5, -0.5)
  );
  return vec4f(pos[vi], 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4f {
  return vec4f(1.0, 0.2, 0.1, 1.0);
}
`

func TestParseTriangleShader(t *testing.T) {
	m, err := Parse(triangleWGSL)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(m.Ast.Functions) != 2 {
		t.Fatalf("expected 2 functions, got %d", len(m.Ast.Functions))
	}

	vs := m.Ast.Functions[0]
	if vs.Name != "vs_main" || vs.Stage != StageVertex || !vs.EntryPoint {
		t.Fatalf("vs: %+v", vs)
	}
	if len(vs.Attrs) != 1 || vs.Attrs[0].Name != "vertex" {
		t.Fatalf("vs attrs: %+v", vs.Attrs)
	}
	if len(vs.Params) != 1 || vs.Params[0].Name != "vi" {
		t.Fatalf("vs params: %+v", vs.Params)
	}
	p0 := vs.Params[0]
	if p0.Type == nil || p0.Type.Name != "u32" {
		t.Fatalf("vi type: %+v", p0.Type)
	}
	if len(p0.Attrs) != 1 || p0.Attrs[0].Name != "builtin" {
		t.Fatalf("vi attrs: %+v", p0.Attrs)
	}
	if id, ok := p0.Attrs[0].Args[0].(*IdentExpr); !ok || id.Name != "vertex_index" {
		t.Fatalf("vi builtin arg: %+v", p0.Attrs[0].Args)
	}
	if len(vs.ReturnAttrs) != 1 || vs.ReturnAttrs[0].Name != "builtin" {
		t.Fatalf("vs return attrs: %+v", vs.ReturnAttrs)
	}
	if id, ok := vs.ReturnAttrs[0].Args[0].(*IdentExpr); !ok || id.Name != "position" {
		t.Fatalf("position arg: %+v", vs.ReturnAttrs[0].Args)
	}
	if vs.ReturnType == nil || vs.ReturnType.Name != "vec4f" {
		t.Fatalf("vs return type: %+v", vs.ReturnType)
	}
	if len(vs.Body) != 2 {
		t.Fatalf("vs body stmts: %d", len(vs.Body))
	}

	varStmt, ok := vs.Body[0].(*VarStmt)
	if !ok || varStmt.Name != "pos" {
		t.Fatalf("vs var: %#v", vs.Body[0])
	}
	arrCall, ok := varStmt.Init.(*CallExpr)
	if !ok {
		t.Fatalf("pos init not call: %#v", varStmt.Init)
	}
	arrTy, ok := arrCall.Callee.(*TypeExpr)
	if !ok || arrTy.Name != "array" || len(arrTy.Args) != 2 {
		t.Fatalf("array type: %#v", arrCall.Callee)
	}
	if el, ok := arrTy.Args[0].(*TypeExpr); !ok || el.Name != "vec2f" {
		t.Fatalf("array elem: %#v", arrTy.Args[0])
	}
	if n, ok := arrTy.Args[1].(*LitExpr); !ok || n.Text != "3" {
		t.Fatalf("array len: %#v", arrTy.Args[1])
	}
	if len(arrCall.Args) != 3 {
		t.Fatalf("array ctor args: %d", len(arrCall.Args))
	}
	// 第二个顶点带一元减号：vec2f(-0.5, -0.5)
	v1, ok := arrCall.Args[1].(*CallExpr)
	if !ok || len(v1.Args) != 2 {
		t.Fatalf("v1: %#v", arrCall.Args[1])
	}
	for i, a := range v1.Args {
		u, ok := a.(*UnaryExpr)
		if !ok || u.Op != "-" {
			t.Fatalf("v1 arg %d not unary-: %#v", i, a)
		}
		if lit, ok := u.X.(*LitExpr); !ok || lit.Text != "0.5" {
			t.Fatalf("v1 arg %d: %#v", i, u.X)
		}
	}

	ret, ok := vs.Body[1].(*ReturnStmt)
	if !ok {
		t.Fatalf("vs return: %#v", vs.Body[1])
	}
	retCall, ok := ret.Value.(*CallExpr)
	if !ok || len(retCall.Args) != 3 {
		t.Fatalf("return call: %#v", ret.Value)
	}
	idx, ok := retCall.Args[0].(*IndexExpr)
	if !ok {
		t.Fatalf("pos[vi]: %#v", retCall.Args[0])
	}
	if base, ok := idx.Base.(*IdentExpr); !ok || base.Name != "pos" {
		t.Fatalf("index base: %#v", idx.Base)
	}
	if ix, ok := idx.Index.(*IdentExpr); !ok || ix.Name != "vi" {
		t.Fatalf("index: %#v", idx.Index)
	}

	fs := m.Ast.Functions[1]
	if fs.Name != "fs_main" || fs.Stage != StageFragment || !fs.EntryPoint {
		t.Fatalf("fs: %+v", fs)
	}
	if len(fs.Params) != 0 {
		t.Fatalf("fs params: %+v", fs.Params)
	}
	if len(fs.ReturnAttrs) != 1 || fs.ReturnAttrs[0].Name != "location" {
		t.Fatalf("fs return attrs: %+v", fs.ReturnAttrs)
	}
	if lit, ok := fs.ReturnAttrs[0].Args[0].(*LitExpr); !ok || lit.Text != "0" {
		t.Fatalf("location arg: %+v", fs.ReturnAttrs[0].Args)
	}
	if fs.ReturnType == nil || fs.ReturnType.Name != "vec4f" {
		t.Fatalf("fs return type: %+v", fs.ReturnType)
	}
	if len(fs.Body) != 1 {
		t.Fatalf("fs body: %d", len(fs.Body))
	}
	fsRet, ok := fs.Body[0].(*ReturnStmt)
	if !ok {
		t.Fatalf("fs return: %#v", fs.Body[0])
	}
	fsCall, ok := fsRet.Value.(*CallExpr)
	if !ok || len(fsCall.Args) != 4 {
		t.Fatalf("fs color: %#v", fsRet.Value)
	}
	want := []string{"1.0", "0.2", "0.1", "1.0"}
	for i, w := range want {
		lit, ok := fsCall.Args[i].(*LitExpr)
		if !ok || lit.Text != w {
			t.Fatalf("color[%d]: %#v want %s", i, fsCall.Args[i], w)
		}
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	_, err := Parse(`fn bad( {`)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateRequiresEntryPoints(t *testing.T) {
	m, err := Parse(`fn helper() { return; }`)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Validate(); err == nil {
		t.Fatal("expected validate error")
	}
}
