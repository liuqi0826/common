package wgsl

import (
	"fmt"
	"strconv"
	"strings"
)

// IRBuiltin 表示三角形子集中的 WGSL @builtin。
type IRBuiltin int

const (
	IRBuiltinNone IRBuiltin = iota
	IRBuiltinVertexIndex
	IRBuiltinPosition
)

// IRTypeKind 枚举三角形 IR 所用的具体类型。
type IRTypeKind int

const (
	IRTypeVoid IRTypeKind = iota
	IRTypeF32
	IRTypeU32
	IRTypeVec2F
	IRTypeVec3F
	IRTypeVec4F
	IRTypeArray
	IRTypeTexture2D
	IRTypeSampler
)

// IRType 是 IR 中已解析的类型。
type IRType struct {
	Kind IRTypeKind
	Elem *IRType // 数组元素类型
	Len  int     // 数组长度
}

func (this IRType) String() string {
	switch this.Kind {
	case IRTypeVoid:
		return "void"
	case IRTypeF32:
		return "f32"
	case IRTypeU32:
		return "u32"
	case IRTypeVec2F:
		return "vec2f"
	case IRTypeVec3F:
		return "vec3f"
	case IRTypeVec4F:
		return "vec4f"
	case IRTypeArray:
		el := "?"
		if this.Elem != nil {
			el = this.Elem.String()
		}
		return fmt.Sprintf("array<%s,%d>", el, this.Len)
	case IRTypeTexture2D:
		return "texture_2d<f32>"
	case IRTypeSampler:
		return "sampler"
	default:
		return "unknown"
	}
}

func (this IRType) Equal(o IRType) bool {
	if this.Kind != o.Kind || this.Len != o.Len {
		return false
	}
	if this.Elem == nil && o.Elem == nil {
		return true
	}
	if this.Elem == nil || o.Elem == nil {
		return false
	}
	return this.Elem.Equal(*o.Elem)
}

// IRModule 是 WGSL 模块的带类型 IR。
type IRModule struct {
	Uniforms  []IRUniform
	Storages  []IRStorage
	Textures  []IRTexture
	Samplers  []IRSampler
	Functions []*IRFunc
}

// IRTexture 是模块作用域的采样纹理绑定。
type IRTexture struct {
	Name    string
	Group   uint32
	Binding uint32
	Type    IRType
}

// IRSampler 是模块作用域的采样器绑定。
type IRSampler struct {
	Name    string
	Group   uint32
	Binding uint32
}

// IRUniform 是模块作用域的 uniform 变量。
type IRUniform struct {
	Name    string
	Group   uint32
	Binding uint32
	Type    IRType
}

// IRStorage 是模块作用域的 storage buffer 变量。
type IRStorage struct {
	Name      string
	Group     uint32
	Binding   uint32
	Type      IRType
	ReadWrite bool
}

// IRAssign 表示 dest = value。
type IRAssign struct {
	Dest  IRExpr
	Value IRExpr
}

func (*IRAssign) irStmt() {}

// Entry 返回指定阶段的第一个函数；若不存在则返回 nil。
func (this *IRModule) Entry(stage string) *IRFunc {
	if this == nil {
		return nil
	}
	for _, f := range this.Functions {
		if f.Stage == stage {
			return f
		}
	}
	return nil
}

// IRFunc 是单个着色器入口（vs、fs 或 cs）。
type IRFunc struct {
	Name      string
	Stage     string
	Params    []IRParam
	Result    IRResult
	Body      []IRStmt
	Workgroup [3]uint32 // 仅 compute；默认 1,1,1
}

// IRParam 是带装饰的函数参数。
type IRParam struct {
	Name     string
	Type     IRType
	Builtin  IRBuiltin
	Location int // 未设置时为 -1
}

// IRResult 是带装饰的返回类型。
type IRResult struct {
	Type     IRType
	Builtin  IRBuiltin
	Location int // 未设置时为 -1
}

// IRStmt 是 IR 语句。
type IRStmt interface{ irStmt() }

// IRVar 是带初始化的局部变量。
type IRVar struct {
	Name string
	Type IRType
	Init IRExpr
}

func (*IRVar) irStmt() {}

// IRReturn 是 return 语句。
type IRReturn struct {
	Value IRExpr // void 返回时为 nil
}

func (*IRReturn) irStmt() {}

// IRExpr 是带类型的 IR 表达式。
type IRExpr interface {
	irExpr()
	TypeOf() IRType
}

// IRIdent 引用局部变量或参数。
type IRIdent struct {
	Name string
	Typ  IRType
}

func (*IRIdent) irExpr()             {}
func (this *IRIdent) TypeOf() IRType { return this.Typ }

// IRFloat 是 f32 常量。
type IRFloat struct{ Value float32 }

func (*IRFloat) irExpr()             {}
func (this *IRFloat) TypeOf() IRType { return IRType{Kind: IRTypeF32} }

// IRUint 是 u32 常量。
type IRUint struct{ Value uint32 }

func (*IRUint) irExpr()             {}
func (this *IRUint) TypeOf() IRType { return IRType{Kind: IRTypeU32} }

// IRConstruct 构造向量或数组值。
type IRConstruct struct {
	Typ  IRType
	Args []IRExpr
}

func (*IRConstruct) irExpr()             {}
func (this *IRConstruct) TypeOf() IRType { return this.Typ }

// IRIndex 表示 base[index]。
type IRIndex struct {
	Base  IRExpr
	Index IRExpr
	Typ   IRType
}

func (*IRIndex) irExpr()             {}
func (this *IRIndex) TypeOf() IRType { return this.Typ }

// IRTextureSample 表示 textureSample(tex, samp, coords)。
type IRTextureSample struct {
	Texture IRExpr
	Sampler IRExpr
	Coords  IRExpr
	Typ     IRType
}

func (*IRTextureSample) irExpr()             {}
func (this *IRTextureSample) TypeOf() IRType { return this.Typ }

// LowerIR 将已校验的 AST 模块转为带类型 IR（vs/fs 或 compute 子集）。
func (this *Module) LowerIR() (*IRModule, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}
	out := &IRModule{}
	env := map[string]IRType{}
	var hasCompute bool
	for _, fn := range this.Ast.Functions {
		if fn.EntryPoint && fn.Stage == StageCompute {
			hasCompute = true
			break
		}
	}
	for _, g := range this.Ast.Globals {
		typ, err := resolveType(g.Type)
		if err != nil {
			return nil, fmt.Errorf("wgsl ir: global %s: %w", g.Name, err)
		}
		group, binding, err := resolveGroupBinding(g.Attrs)
		if err != nil {
			return nil, fmt.Errorf("wgsl ir: global %s: %w", g.Name, err)
		}
		switch {
		case g.AddressSpace == "uniform":
			u := IRUniform{Name: g.Name, Group: group, Binding: binding, Type: typ}
			out.Uniforms = append(out.Uniforms, u)
			env[g.Name] = typ
		case g.AddressSpace == "storage":
			rw := g.Access == "read_write" || g.Access == ""
			s := IRStorage{Name: g.Name, Group: group, Binding: binding, Type: typ, ReadWrite: rw}
			out.Storages = append(out.Storages, s)
			env[g.Name] = typ
		case typ.Kind == IRTypeTexture2D:
			t := IRTexture{Name: g.Name, Group: group, Binding: binding, Type: typ}
			out.Textures = append(out.Textures, t)
			env[g.Name] = typ
		case typ.Kind == IRTypeSampler:
			s := IRSampler{Name: g.Name, Group: group, Binding: binding}
			out.Samplers = append(out.Samplers, s)
			env[g.Name] = typ
		default:
			return nil, fmt.Errorf("wgsl ir: unsupported address space %q on %s", g.AddressSpace, g.Name)
		}
	}
	for _, fn := range this.Ast.Functions {
		if !fn.EntryPoint {
			continue
		}
		if hasCompute {
			if fn.Stage != StageCompute {
				return nil, fmt.Errorf("wgsl ir: unsupported stage %q on %s", fn.Stage, fn.Name)
			}
		} else if fn.Stage != StageVertex && fn.Stage != StageFragment {
			return nil, fmt.Errorf("wgsl ir: unsupported stage %q on %s", fn.Stage, fn.Name)
		}
		irFn, err := lowerFunc(fn, env)
		if err != nil {
			return nil, err
		}
		if fn.Stage == StageCompute {
			irFn.Workgroup = workgroupSize(fn.Attrs)
		}
		out.Functions = append(out.Functions, irFn)
	}
	if hasCompute {
		if out.Entry(StageCompute) == nil {
			return nil, fmt.Errorf("wgsl ir: missing compute entry")
		}
		return out, nil
	}
	if out.Entry(StageVertex) == nil {
		return nil, fmt.Errorf("wgsl ir: missing vertex entry")
	}
	if out.Entry(StageFragment) == nil {
		return nil, fmt.Errorf("wgsl ir: missing fragment entry")
	}
	return out, nil
}

func workgroupSize(attrs []Attribute) [3]uint32 {
	out := [3]uint32{1, 1, 1}
	for _, a := range attrs {
		if a.Name != "workgroup_size" || len(a.Args) == 0 {
			continue
		}
		for i := 0; i < len(a.Args) && i < 3; i++ {
			n, err := constInt(a.Args[i])
			if err != nil || n <= 0 {
				continue
			}
			out[i] = uint32(n)
		}
	}
	return out
}

func resolveGroupBinding(attrs []Attribute) (group, binding uint32, err error) {
	group, binding = 0, 0
	haveG, haveB := false, false
	for _, a := range attrs {
		switch a.Name {
		case "group":
			if len(a.Args) != 1 {
				return 0, 0, fmt.Errorf("@group needs 1 arg")
			}
			n, err := constInt(a.Args[0])
			if err != nil {
				return 0, 0, err
			}
			group = uint32(n)
			haveG = true
		case "binding":
			if len(a.Args) != 1 {
				return 0, 0, fmt.Errorf("@binding needs 1 arg")
			}
			n, err := constInt(a.Args[0])
			if err != nil {
				return 0, 0, err
			}
			binding = uint32(n)
			haveB = true
		}
	}
	if !haveG || !haveB {
		return 0, 0, fmt.Errorf("binding requires @group and @binding")
	}
	return group, binding, nil
}

func lowerFunc(fn Function, uniformEnv map[string]IRType) (*IRFunc, error) {
	ir := &IRFunc{Name: fn.Name, Stage: fn.Stage}
	env := map[string]IRType{}
	for k, v := range uniformEnv {
		env[k] = v
	}

	for _, p := range fn.Params {
		typ, err := resolveType(p.Type)
		if err != nil {
			return nil, fmt.Errorf("wgsl ir: %s param %s: %w", fn.Name, p.Name, err)
		}
		builtin, loc, err := resolveDecorations(p.Attrs)
		if err != nil {
			return nil, fmt.Errorf("wgsl ir: %s param %s: %w", fn.Name, p.Name, err)
		}
		ir.Params = append(ir.Params, IRParam{
			Name: p.Name, Type: typ, Builtin: builtin, Location: loc,
		})
		env[p.Name] = typ
	}

	retTy := IRType{Kind: IRTypeVoid}
	if fn.ReturnType != nil {
		t, err := resolveType(fn.ReturnType)
		if err != nil {
			return nil, fmt.Errorf("wgsl ir: %s return: %w", fn.Name, err)
		}
		retTy = t
	}
	builtin, loc, err := resolveDecorations(fn.ReturnAttrs)
	if err != nil {
		return nil, fmt.Errorf("wgsl ir: %s return: %w", fn.Name, err)
	}
	ir.Result = IRResult{Type: retTy, Builtin: builtin, Location: loc}

	for _, st := range fn.Body {
		s, err := lowerStmt(st, env)
		if err != nil {
			return nil, fmt.Errorf("wgsl ir: %s: %w", fn.Name, err)
		}
		ir.Body = append(ir.Body, s)
	}
	return ir, nil
}

func lowerStmt(st Stmt, env map[string]IRType) (IRStmt, error) {
	switch s := st.(type) {
	case *VarStmt:
		init, err := lowerExpr(s.Init, env)
		if err != nil {
			return nil, err
		}
		typ := init.TypeOf()
		if s.Type != nil {
			decl, err := resolveType(s.Type)
			if err != nil {
				return nil, err
			}
			if !decl.Equal(typ) {
				return nil, fmt.Errorf("var %s type mismatch: declared %s, got %s", s.Name, decl, typ)
			}
			typ = decl
		}
		env[s.Name] = typ
		return &IRVar{Name: s.Name, Type: typ, Init: init}, nil
	case *ReturnStmt:
		if s.Value == nil {
			return &IRReturn{}, nil
		}
		v, err := lowerExpr(s.Value, env)
		if err != nil {
			return nil, err
		}
		return &IRReturn{Value: v}, nil
	case *AssignStmt:
		dest, err := lowerExpr(s.Dest, env)
		if err != nil {
			return nil, err
		}
		val, err := lowerExpr(s.Value, env)
		if err != nil {
			return nil, err
		}
		return &IRAssign{Dest: dest, Value: val}, nil
	default:
		return nil, fmt.Errorf("unsupported statement %T", st)
	}
}

func lowerExpr(e Expr, env map[string]IRType) (IRExpr, error) {
	switch x := e.(type) {
	case *IdentExpr:
		ty, ok := env[x.Name]
		if !ok {
			return nil, fmt.Errorf("unknown ident %q", x.Name)
		}
		return &IRIdent{Name: x.Name, Typ: ty}, nil
	case *LitExpr:
		return lowerLiteral(x.Text)
	case *UnaryExpr:
		if x.Op != "-" {
			return nil, fmt.Errorf("unsupported unary %q", x.Op)
		}
		inner, err := lowerExpr(x.X, env)
		if err != nil {
			return nil, err
		}
		if f, ok := inner.(*IRFloat); ok {
			return &IRFloat{Value: -f.Value}, nil
		}
		return nil, fmt.Errorf("unary - only on f32 literals in this subset")
	case *CallExpr:
		if id, ok := x.Callee.(*IdentExpr); ok && id.Name == "textureSample" {
			return lowerTextureSample(x, env)
		}
		return lowerConstruct(x, env)
	case *IndexExpr:
		base, err := lowerExpr(x.Base, env)
		if err != nil {
			return nil, err
		}
		idx, err := lowerExpr(x.Index, env)
		if err != nil {
			return nil, err
		}
		bt := base.TypeOf()
		if bt.Kind != IRTypeArray || bt.Elem == nil {
			return nil, fmt.Errorf("index base is not array: %s", bt)
		}
		if idx.TypeOf().Kind != IRTypeU32 {
			return nil, fmt.Errorf("index must be u32, got %s", idx.TypeOf())
		}
		return &IRIndex{Base: base, Index: idx, Typ: *bt.Elem}, nil
	case *TypeExpr:
		// 本子集中，裸类型（未调用）不能作为值。
		return nil, fmt.Errorf("type %s used as value", x.Name)
	default:
		return nil, fmt.Errorf("unsupported expr %T", e)
	}
}

func lowerTextureSample(call *CallExpr, env map[string]IRType) (IRExpr, error) {
	if len(call.Args) != 3 {
		return nil, fmt.Errorf("textureSample expects 3 args (texture, sampler, coords)")
	}
	tex, err := lowerExpr(call.Args[0], env)
	if err != nil {
		return nil, fmt.Errorf("textureSample texture: %w", err)
	}
	samp, err := lowerExpr(call.Args[1], env)
	if err != nil {
		return nil, fmt.Errorf("textureSample sampler: %w", err)
	}
	coords, err := lowerExpr(call.Args[2], env)
	if err != nil {
		return nil, fmt.Errorf("textureSample coords: %w", err)
	}
	if tex.TypeOf().Kind != IRTypeTexture2D {
		return nil, fmt.Errorf("textureSample: first arg must be texture_2d, got %s", tex.TypeOf())
	}
	if samp.TypeOf().Kind != IRTypeSampler {
		return nil, fmt.Errorf("textureSample: second arg must be sampler, got %s", samp.TypeOf())
	}
	if coords.TypeOf().Kind != IRTypeVec2F {
		return nil, fmt.Errorf("textureSample: coords must be vec2f, got %s", coords.TypeOf())
	}
	return &IRTextureSample{
		Texture: tex,
		Sampler: samp,
		Coords:  coords,
		Typ:     IRType{Kind: IRTypeVec4F},
	}, nil
}

func lowerConstruct(call *CallExpr, env map[string]IRType) (IRExpr, error) {
	tyExpr, ok := call.Callee.(*TypeExpr)
	if !ok {
		return nil, fmt.Errorf("only type constructors supported, got %T", call.Callee)
	}
	typ, err := resolveType(tyExpr)
	if err != nil {
		return nil, err
	}
	args := make([]IRExpr, 0, len(call.Args))
	for i, a := range call.Args {
		ae, err := lowerExpr(a, env)
		if err != nil {
			return nil, fmt.Errorf("ctor arg %d: %w", i, err)
		}
		args = append(args, ae)
	}
	switch typ.Kind {
	case IRTypeVec2F:
		if len(args) != 2 || !allF32(args) {
			return nil, fmt.Errorf("vec2f expects 2xf32")
		}
	case IRTypeVec3F:
		if len(args) != 3 || !allF32(args) {
			return nil, fmt.Errorf("vec3f expects 3xf32")
		}
	case IRTypeVec4F:
		if err := checkVec4Args(args); err != nil {
			return nil, err
		}
	case IRTypeArray:
		if typ.Len != len(args) {
			return nil, fmt.Errorf("array length %d but got %d args", typ.Len, len(args))
		}
		for i, a := range args {
			if !a.TypeOf().Equal(*typ.Elem) {
				return nil, fmt.Errorf("array elem %d: want %s got %s", i, typ.Elem, a.TypeOf())
			}
		}
	default:
		return nil, fmt.Errorf("unsupported constructor %s", typ)
	}
	return &IRConstruct{Typ: typ, Args: args}, nil
}

func checkVec4Args(args []IRExpr) error {
	// 三角形着色器使用 vec4f(vec2f, f32, f32) 与 vec4f(f32,f32,f32,f32)。
	if len(args) == 4 && allF32(args) {
		return nil
	}
	if len(args) == 3 && args[0].TypeOf().Kind == IRTypeVec2F &&
		args[1].TypeOf().Kind == IRTypeF32 && args[2].TypeOf().Kind == IRTypeF32 {
		return nil
	}
	return fmt.Errorf("vec4f: unsupported argument shapes")
}

func allF32(args []IRExpr) bool {
	for _, a := range args {
		if a.TypeOf().Kind != IRTypeF32 {
			return false
		}
	}
	return true
}

func lowerLiteral(text string) (IRExpr, error) {
	t := strings.TrimSuffix(text, "f")
	if strings.ContainsAny(t, ".eE") || strings.HasSuffix(text, "f") {
		v, err := strconv.ParseFloat(t, 32)
		if err != nil {
			return nil, fmt.Errorf("bad float literal %q: %w", text, err)
		}
		return &IRFloat{Value: float32(v)}, nil
	}
	u, err := strconv.ParseUint(t, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("bad int literal %q: %w", text, err)
	}
	return &IRUint{Value: uint32(u)}, nil
}

func resolveType(t *TypeExpr) (IRType, error) {
	if t == nil {
		return IRType{}, fmt.Errorf("nil type")
	}
	switch t.Name {
	case "f32":
		return IRType{Kind: IRTypeF32}, nil
	case "u32":
		return IRType{Kind: IRTypeU32}, nil
	case "vec2f", "vec2<f32>":
		return IRType{Kind: IRTypeVec2F}, nil
	case "vec3f":
		return IRType{Kind: IRTypeVec3F}, nil
	case "vec4f":
		return IRType{Kind: IRTypeVec4F}, nil
	case "array":
		if len(t.Args) < 1 || len(t.Args) > 2 {
			return IRType{}, fmt.Errorf("array expects 1 or 2 template args")
		}
		elemTE, ok := t.Args[0].(*TypeExpr)
		if !ok {
			return IRType{}, fmt.Errorf("array element must be a type")
		}
		elem, err := resolveType(elemTE)
		if err != nil {
			return IRType{}, err
		}
		if len(t.Args) == 1 {
			return IRType{Kind: IRTypeArray, Elem: &elem, Len: 0}, nil
		}
		n, err := constInt(t.Args[1])
		if err != nil {
			return IRType{}, err
		}
		return IRType{Kind: IRTypeArray, Elem: &elem, Len: n}, nil
	case "texture_2d":
		// Phase A：仅 texture_2d<f32>
		return IRType{Kind: IRTypeTexture2D}, nil
	case "sampler":
		return IRType{Kind: IRTypeSampler}, nil
	default:
		return IRType{}, fmt.Errorf("unsupported type %q", t.Name)
	}
}

func constInt(e Expr) (int, error) {
	switch x := e.(type) {
	case *LitExpr:
		n, err := strconv.Atoi(x.Text)
		if err != nil {
			return 0, err
		}
		return n, nil
	case *UnaryExpr:
		if x.Op != "-" {
			return 0, fmt.Errorf("bad const")
		}
		n, err := constInt(x.X)
		if err != nil {
			return 0, err
		}
		return -n, nil
	default:
		return 0, fmt.Errorf("expected int constant, got %T", e)
	}
}

func resolveDecorations(attrs []Attribute) (IRBuiltin, int, error) {
	builtin := IRBuiltinNone
	loc := -1
	for _, a := range attrs {
		switch a.Name {
		case "builtin":
			if len(a.Args) != 1 {
				return 0, -1, fmt.Errorf("@builtin needs 1 arg")
			}
			id, ok := a.Args[0].(*IdentExpr)
			if !ok {
				return 0, -1, fmt.Errorf("@builtin arg must be ident")
			}
			switch id.Name {
			case "vertex_index":
				builtin = IRBuiltinVertexIndex
			case "position":
				builtin = IRBuiltinPosition
			default:
				return 0, -1, fmt.Errorf("unsupported @builtin(%s)", id.Name)
			}
		case "location":
			if len(a.Args) != 1 {
				return 0, -1, fmt.Errorf("@location needs 1 arg")
			}
			lit, ok := a.Args[0].(*LitExpr)
			if !ok {
				return 0, -1, fmt.Errorf("@location arg must be literal")
			}
			n, err := strconv.Atoi(lit.Text)
			if err != nil {
				return 0, -1, err
			}
			loc = n
		case StageVertex, StageFragment, StageCompute:
			// 阶段属性应在函数上；若出现在别处则忽略
		default:
			return 0, -1, fmt.Errorf("unsupported attribute @%s", a.Name)
		}
	}
	return builtin, loc, nil
}
