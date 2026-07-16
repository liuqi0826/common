package wgsl

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// SPIR-V 文件头魔数。
const spirvMagic = 0x07230203

// 三角形发射器用到的 SPIR-V 操作码子集（W3.3）。
const (
	spvOpCapability         = 17
	spvOpMemoryModel        = 14
	spvOpEntryPoint         = 15
	spvOpExecutionMode      = 16
	spvOpDecorate           = 71
	spvOpMemberDecorate     = 72
	spvOpTypeVoid           = 19
	spvOpTypeInt            = 21
	spvOpTypeFloat          = 22
	spvOpTypeVector         = 23
	spvOpTypeArray          = 28
	spvOpTypeStruct         = 30
	spvOpTypePointer        = 32
	spvOpTypeFunction       = 33
	spvOpConstant           = 43
	spvOpFunction           = 54
	spvOpFunctionEnd        = 56
	spvOpVariable           = 59
	spvOpLoad               = 61
	spvOpStore              = 62
	spvOpAccessChain        = 65
	spvOpCompositeConstruct = 80
	spvOpLabel              = 248
	spvOpReturn             = 253
)

const (
	spvCapabilityShader = 1

	spvAddressingLogical = 0
	spvMemoryGLSL450     = 1

	spvExecModelVertex   = 0
	spvExecModelFragment = 4

	spvExecModeOriginUpperLeft = 7

	spvStorageUniform  = 2
	spvStorageInput    = 1
	spvStorageOutput   = 3
	spvStorageFunction = 7

	spvDecorationBlock         = 2
	spvDecorationArrayStride   = 6
	spvDecorationBuiltIn       = 11
	spvDecorationLocation      = 30
	spvDecorationBinding       = 33
	spvDecorationDescriptorSet = 34
	spvDecorationOffset        = 35

	spvBuiltInPosition    = 0
	spvBuiltInVertexIndex = 42

	spvFunctionControlNone = 0
)

// SpirvModule 是小端序 SPIR-V 字流。
type SpirvModule struct {
	Words []uint32
}

// Bytes 返回 SPIR-V 二进制编码。
func (this *SpirvModule) Bytes() []byte {
	out := make([]byte, len(this.Words)*4)
	for i, w := range this.Words {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return out
}

// LowerSPIRV 将 IR 模块降低为面向 Vulkan 的 SPIR-V 二进制子集。
func (this *IRModule) LowerSPIRV() (*SpirvModule, error) {
	if this == nil {
		return nil, fmt.Errorf("wgsl spirv: nil ir")
	}
	if cs := this.Entry(StageCompute); cs != nil {
		b := newSpvBuilder()
		if err := b.emitComputeModule(this.Storages, cs); err != nil {
			return nil, err
		}
		return &SpirvModule{Words: b.finishCompute()}, nil
	}
	vs := this.Entry(StageVertex)
	fs := this.Entry(StageFragment)
	if vs == nil || fs == nil {
		return nil, fmt.Errorf("wgsl spirv: need vertex and fragment entries")
	}
	b := newSpvBuilder()
	if err := b.emitModule(this.Uniforms, vs, fs); err != nil {
		return nil, err
	}
	return &SpirvModule{Words: b.finish()}, nil
}

type spvBuilder struct {
	ann   []uint32 // 装饰指令
	types []uint32
	fns   []uint32

	next uint32

	tyVoid  uint32
	tyF32   uint32
	tyU32   uint32
	tyV2    uint32
	tyV3    uint32
	tyV4    uint32
	tyFnV   uint32
	tyInU   uint32            // Input u32*
	tyInV2  uint32            // Input vec2*
	tyOutV  uint32            // Output vec4*
	tyFnV2  uint32            // Function vec2*
	tyFnArr map[string]uint32 // Function array*

	fConst map[float32]uint32
	uConst map[uint32]uint32
	arrTy  map[string]uint32

	viPtr     uint32
	posOut    uint32
	fragOut   uint32
	uboVar    uint32 // Uniform 块变量（共享 UBO）
	vsFunc    uint32
	fsFunc    uint32
	vsName    string
	fsName    string
	locInputs map[int]uint32 // @location → Input 变量 id
	vsIfaces  []uint32       // vertex EntryPoint 接口 id
	fsIfaces  []uint32       // fragment EntryPoint 接口 id

	// uniformMembers 将 WGSL uniform 名映射到 uboVar 上的 AccessChain 信息。
	uniformMembers map[string]spvUniformMember
	tyUniformV4Ptr uint32 // Uniform vec4*

	// 计算着色器相关状态（N10）
	workgroup       [3]uint32
	storageVar      uint32
	storageName     string
	tyUniformU32Ptr uint32
}

type spvUniformMember struct {
	member uint32
	valTy  uint32
	ptrTy  uint32
}

func newSpvBuilder() *spvBuilder {
	return &spvBuilder{
		next:           1,
		fConst:         map[float32]uint32{},
		uConst:         map[uint32]uint32{},
		arrTy:          map[string]uint32{},
		tyFnArr:        map[string]uint32{},
		locInputs:      map[int]uint32{},
		uniformMembers: map[string]spvUniformMember{},
	}
}

func (this *spvBuilder) id() uint32 {
	id := this.next
	this.next++
	return id
}

func (this *spvBuilder) emitTo(dst *[]uint32, opcode uint32, ops ...uint32) {
	wc := uint32(1 + len(ops))
	*dst = append(*dst, wc<<16|opcode)
	*dst = append(*dst, ops...)
}

func (this *spvBuilder) emitStrTo(dst *[]uint32, opcode uint32, before []uint32, s string, after ...uint32) {
	sw := encodeSPIRVString(s)
	ops := append(append([]uint32{}, before...), sw...)
	ops = append(ops, after...)
	this.emitTo(dst, opcode, ops...)
}

func encodeSPIRVString(s string) []uint32 {
	buf := append([]byte(s), 0)
	for len(buf)%4 != 0 {
		buf = append(buf, 0)
	}
	out := make([]uint32, len(buf)/4)
	for i := range out {
		out[i] = uint32(buf[i*4]) |
			uint32(buf[i*4+1])<<8 |
			uint32(buf[i*4+2])<<16 |
			uint32(buf[i*4+3])<<24
	}
	return out
}

func (this *spvBuilder) finish() []uint32 {
	hdr := []uint32{
		spirvMagic,
		0x00010000, // SPIR-V 1.0
		0,          // 生成器
		this.next,  // 边界（bound）
		0,          // schema（模式）
	}
	var preamble []uint32
	this.emitTo(&preamble, spvOpCapability, spvCapabilityShader)
	this.emitTo(&preamble, spvOpMemoryModel, spvAddressingLogical, spvMemoryGLSL450)
	this.emitEntryPoint(&preamble, spvExecModelVertex, this.vsFunc, this.vsName, this.vsIfaces)
	this.emitEntryPoint(&preamble, spvExecModelFragment, this.fsFunc, this.fsName, this.fsIfaces)
	this.emitTo(&preamble, spvOpExecutionMode, this.fsFunc, spvExecModeOriginUpperLeft)

	out := append(hdr, preamble...)
	out = append(out, this.ann...)
	out = append(out, this.types...)
	out = append(out, this.fns...)
	return out
}

// emitEntryPoint 发射 OpEntryPoint，布局为：model、funcId、name、interfaceIds...
func (this *spvBuilder) emitEntryPoint(dst *[]uint32, model, funcID uint32, name string, ifaces []uint32) {
	this.emitStrTo(dst, spvOpEntryPoint, []uint32{model, funcID}, name, ifaces...)
}

func (this *spvBuilder) emitModule(uniforms []IRUniform, vs, fs *IRFunc) error {
	this.vsName = vs.Name
	this.fsName = fs.Name

	needVI := false
	var locParams []IRParam
	for _, p := range vs.Params {
		switch {
		case p.Builtin == IRBuiltinVertexIndex:
			needVI = true
		case p.Builtin == IRBuiltinNone && p.Location >= 0:
			if p.Type.Kind != IRTypeVec2F {
				return fmt.Errorf("spirv: N5 only supports @location vec2f vertex inputs, got %s", p.Type)
			}
			locParams = append(locParams, p)
		default:
			return fmt.Errorf("spirv: unsupported vs param %s", p.Name)
		}
	}

	if err := validateSPIRVUniforms(uniforms); err != nil {
		return err
	}

	// 先预留接口与入口 id（finish 中的 EntryPoint 会引用它们）。
	if needVI {
		this.viPtr = this.id()
	}
	for _, p := range locParams {
		this.locInputs[p.Location] = this.id()
	}
	this.posOut = this.id()
	this.fragOut = this.id()
	if len(uniforms) > 0 {
		this.uboVar = this.id()
	}
	this.vsFunc = this.id()
	this.fsFunc = this.id()

	this.vsIfaces = nil
	if needVI {
		this.vsIfaces = append(this.vsIfaces, this.viPtr)
	}
	for _, p := range locParams {
		this.vsIfaces = append(this.vsIfaces, this.locInputs[p.Location])
	}
	this.vsIfaces = append(this.vsIfaces, this.posOut)
	if this.uboVar != 0 && usesUniform(vs, uniforms) {
		this.vsIfaces = append(this.vsIfaces, this.uboVar)
	}

	this.fsIfaces = []uint32{this.fragOut}
	if this.uboVar != 0 && usesUniform(fs, uniforms) {
		this.fsIfaces = append(this.fsIfaces, this.uboVar)
	}

	// 发射前从两个函数收集常量 / 数组类型。
	if err := collectConsts(vs, this); err != nil {
		return err
	}
	if err := collectConsts(fs, this); err != nil {
		return err
	}
	for i := range uniforms {
		this.uConst[uint32(i)] = 0 // AccessChain 用的成员下标
	}

	// 接口装饰
	if needVI {
		this.emitTo(&this.ann, spvOpDecorate, this.viPtr, spvDecorationBuiltIn, spvBuiltInVertexIndex)
	}
	for _, p := range locParams {
		this.emitTo(&this.ann, spvOpDecorate, this.locInputs[p.Location], spvDecorationLocation, uint32(p.Location))
	}
	this.emitTo(&this.ann, spvOpDecorate, this.posOut, spvDecorationBuiltIn, spvBuiltInPosition)
	this.emitTo(&this.ann, spvOpDecorate, this.fragOut, spvDecorationLocation, 0)
	if this.uboVar != 0 {
		this.emitTo(&this.ann, spvOpDecorate, this.uboVar, spvDecorationDescriptorSet, uniforms[0].Group)
		this.emitTo(&this.ann, spvOpDecorate, this.uboVar, spvDecorationBinding, uniforms[0].Binding)
	}

	// 核心类型
	this.tyVoid = this.id()
	this.emitTo(&this.types, spvOpTypeVoid, this.tyVoid)
	this.tyF32 = this.id()
	this.emitTo(&this.types, spvOpTypeFloat, this.tyF32, 32)
	this.tyU32 = this.id()
	this.emitTo(&this.types, spvOpTypeInt, this.tyU32, 32, 0)
	this.tyV2 = this.id()
	this.emitTo(&this.types, spvOpTypeVector, this.tyV2, this.tyF32, 2)
	this.tyV3 = this.id()
	this.emitTo(&this.types, spvOpTypeVector, this.tyV3, this.tyF32, 3)
	this.tyV4 = this.id()
	this.emitTo(&this.types, spvOpTypeVector, this.tyV4, this.tyF32, 4)
	this.tyFnV = this.id()
	this.emitTo(&this.types, spvOpTypeFunction, this.tyFnV, this.tyVoid)

	if needVI {
		this.tyInU = this.id()
		this.emitTo(&this.types, spvOpTypePointer, this.tyInU, spvStorageInput, this.tyU32)
	}
	if len(locParams) > 0 {
		this.tyInV2 = this.id()
		this.emitTo(&this.types, spvOpTypePointer, this.tyInV2, spvStorageInput, this.tyV2)
	}
	this.tyOutV = this.id()
	this.emitTo(&this.types, spvOpTypePointer, this.tyOutV, spvStorageOutput, this.tyV4)
	this.tyFnV2 = this.id()
	this.emitTo(&this.types, spvOpTypePointer, this.tyFnV2, spvStorageFunction, this.tyV2)

	// 发射已收集的 u32/f32 常量与数组类型（在类型使用前先把 ArrayStride 写入 ann：
	// 现在把 ArrayStride 写入 ann，再把数组类型写入 types）。
	for _, v := range sortedFloats(this.fConst) {
		id := this.id()
		this.fConst[v] = id
		this.emitTo(&this.types, spvOpConstant, this.tyF32, id, math.Float32bits(v))
	}
	for _, v := range sortedUints(this.uConst) {
		id := this.id()
		this.uConst[v] = id
		this.emitTo(&this.types, spvOpConstant, this.tyU32, id, v)
	}
	// 集合里以 IRType 字符串为键、占位 0 存于 arrTy 的数组类型
	for key := range this.arrTy {
		t, err := parseArrKey(key)
		if err != nil {
			return err
		}
		elem := this.baseTypeID(*t.Elem)
		lenID := this.uConst[uint32(t.Len)]
		if lenID == 0 {
			// 确保长度常量存在
			lenID = this.id()
			this.uConst[uint32(t.Len)] = lenID
			this.emitTo(&this.types, spvOpConstant, this.tyU32, lenID, uint32(t.Len))
		}
		id := this.id()
		this.arrTy[key] = id
		stride := arrayStride(*t.Elem)
		this.emitTo(&this.ann, spvOpDecorate, id, spvDecorationArrayStride, stride)
		this.emitTo(&this.types, spvOpTypeArray, id, elem, lenID)
		ptr := this.id()
		this.tyFnArr[key] = ptr
		this.emitTo(&this.types, spvOpTypePointer, ptr, spvStorageFunction, id)
	}

	if err := this.emitUniformBlock(uniforms); err != nil {
		return err
	}

	// 全局接口变量
	if needVI {
		this.emitTo(&this.types, spvOpVariable, this.tyInU, this.viPtr, spvStorageInput)
	}
	for _, p := range locParams {
		this.emitTo(&this.types, spvOpVariable, this.tyInV2, this.locInputs[p.Location], spvStorageInput)
	}
	this.emitTo(&this.types, spvOpVariable, this.tyOutV, this.posOut, spvStorageOutput)
	this.emitTo(&this.types, spvOpVariable, this.tyOutV, this.fragOut, spvStorageOutput)

	if err := this.emitFunc(vs, this.vsFunc, this.posOut); err != nil {
		return err
	}
	if err := this.emitFunc(fs, this.fsFunc, this.fragOut); err != nil {
		return err
	}
	return nil
}

func validateSPIRVUniforms(uniforms []IRUniform) error {
	if len(uniforms) == 0 {
		return nil
	}
	group, binding := uniforms[0].Group, uniforms[0].Binding
	for _, u := range uniforms {
		if u.Group != group || u.Binding != binding {
			return fmt.Errorf("spirv: N6 packs uniforms into one UBO; all must share group/binding, got group=%d binding=%d", u.Group, u.Binding)
		}
		if u.Type.Kind != IRTypeVec4F {
			return fmt.Errorf("spirv: N6 only supports vec4f uniforms, got %s", u.Type)
		}
	}
	return nil
}

func usesUniform(fn *IRFunc, uniforms []IRUniform) bool {
	if fn == nil || len(uniforms) == 0 {
		return false
	}
	names := map[string]bool{}
	for _, u := range uniforms {
		names[u.Name] = true
	}
	var walkExpr func(IRExpr) bool
	walkExpr = func(e IRExpr) bool {
		switch x := e.(type) {
		case *IRIdent:
			return names[x.Name]
		case *IRConstruct:
			for _, a := range x.Args {
				if walkExpr(a) {
					return true
				}
			}
		case *IRIndex:
			return walkExpr(x.Base) || walkExpr(x.Index)
		}
		return false
	}
	for _, st := range fn.Body {
		switch s := st.(type) {
		case *IRVar:
			if walkExpr(s.Init) {
				return true
			}
		case *IRReturn:
			if s.Value != nil && walkExpr(s.Value) {
				return true
			}
		}
	}
	return false
}

func (this *spvBuilder) emitUniformBlock(uniforms []IRUniform) error {
	if len(uniforms) == 0 {
		return nil
	}
	memberTys := make([]uint32, len(uniforms))
	for i := range uniforms {
		memberTys[i] = this.tyV4
	}
	tyStruct := this.id()
	this.emitTo(&this.ann, spvOpDecorate, tyStruct, spvDecorationBlock)
	offset := uint32(0)
	for i := range uniforms {
		this.emitTo(&this.ann, spvOpMemberDecorate, tyStruct, uint32(i), spvDecorationOffset, offset)
		offset += 16
	}
	this.emitTo(&this.types, spvOpTypeStruct, append([]uint32{tyStruct}, memberTys...)...)

	tyUboPtr := this.id()
	this.emitTo(&this.types, spvOpTypePointer, tyUboPtr, spvStorageUniform, tyStruct)
	this.tyUniformV4Ptr = this.id()
	this.emitTo(&this.types, spvOpTypePointer, this.tyUniformV4Ptr, spvStorageUniform, this.tyV4)
	this.emitTo(&this.types, spvOpVariable, tyUboPtr, this.uboVar, spvStorageUniform)

	for i, u := range uniforms {
		this.uniformMembers[u.Name] = spvUniformMember{
			member: uint32(i),
			valTy:  this.tyV4,
			ptrTy:  this.tyUniformV4Ptr,
		}
	}
	return nil
}

func arrayStride(elem IRType) uint32 {
	switch elem.Kind {
	case IRTypeVec2F:
		return 8
	case IRTypeVec3F, IRTypeVec4F:
		return 16
	default:
		return 4
	}
}

func (this *spvBuilder) baseTypeID(t IRType) uint32 {
	switch t.Kind {
	case IRTypeF32:
		return this.tyF32
	case IRTypeU32:
		return this.tyU32
	case IRTypeVec2F:
		return this.tyV2
	case IRTypeVec3F:
		return this.tyV3
	case IRTypeVec4F:
		return this.tyV4
	default:
		return 0
	}
}

func (this *spvBuilder) typeID(t IRType) (uint32, error) {
	switch t.Kind {
	case IRTypeVoid:
		return this.tyVoid, nil
	case IRTypeF32:
		return this.tyF32, nil
	case IRTypeU32:
		return this.tyU32, nil
	case IRTypeVec2F:
		return this.tyV2, nil
	case IRTypeVec3F:
		return this.tyV3, nil
	case IRTypeVec4F:
		return this.tyV4, nil
	case IRTypeArray:
		id, ok := this.arrTy[t.String()]
		if !ok || id == 0 {
			return 0, fmt.Errorf("spirv: missing array type %s", t)
		}
		return id, nil
	default:
		return 0, fmt.Errorf("spirv: unsupported type %s", t)
	}
}

// collectConsts 遍历 IR，将 float/uint 字面量与数组类型登记到 map（值为 0 占位）。
func collectConsts(fn *IRFunc, b *spvBuilder) error {
	var walkExpr func(IRExpr) error
	walkExpr = func(e IRExpr) error {
		switch x := e.(type) {
		case *IRFloat:
			b.fConst[x.Value] = 0
		case *IRUint:
			b.uConst[x.Value] = 0
		case *IRConstruct:
			if x.Typ.Kind == IRTypeArray {
				b.arrTy[x.Typ.String()] = 0
				b.uConst[uint32(x.Typ.Len)] = 0
			}
			for _, a := range x.Args {
				if err := walkExpr(a); err != nil {
					return err
				}
			}
		case *IRIndex:
			if err := walkExpr(x.Base); err != nil {
				return err
			}
			return walkExpr(x.Index)
		case *IRIdent:
			// 无需处理
		default:
			if e != nil {
				return fmt.Errorf("spirv collect: %T", e)
			}
		}
		return nil
	}
	for _, st := range fn.Body {
		switch s := st.(type) {
		case *IRVar:
			if s.Type.Kind == IRTypeArray {
				b.arrTy[s.Type.String()] = 0
				b.uConst[uint32(s.Type.Len)] = 0
			}
			if err := walkExpr(s.Init); err != nil {
				return err
			}
		case *IRReturn:
			if s.Value != nil {
				if err := walkExpr(s.Value); err != nil {
					return err
				}
			}
		case *IRAssign:
			if err := walkExpr(s.Dest); err != nil {
				return err
			}
			if err := walkExpr(s.Value); err != nil {
				return err
			}
		}
	}
	return nil
}

func sortedFloats(m map[float32]uint32) []float32 {
	out := make([]float32, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	// 按位模式大致稳定排序
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if math.Float32bits(out[j]) < math.Float32bits(out[i]) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func sortedUints(m map[uint32]uint32) []uint32 {
	out := make([]uint32, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func parseArrKey(key string) (IRType, error) {
	// 键来自 IRType.String()：array<vec2f,3>
	const prefix = "array<"
	if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, ">") {
		return IRType{}, fmt.Errorf("bad array key %q", key)
	}
	inner := key[len(prefix) : len(key)-1]
	comma := strings.LastIndexByte(inner, ',')
	if comma < 0 {
		return IRType{}, fmt.Errorf("bad array key %q", key)
	}
	elemName := inner[:comma]
	n, err := strconv.Atoi(inner[comma+1:])
	if err != nil {
		return IRType{}, fmt.Errorf("bad array key %q", key)
	}
	elem := IRType{}
	switch elemName {
	case "vec2f":
		elem.Kind = IRTypeVec2F
	case "vec3f":
		elem.Kind = IRTypeVec3F
	case "vec4f":
		elem.Kind = IRTypeVec4F
	case "f32":
		elem.Kind = IRTypeF32
	default:
		return IRType{}, fmt.Errorf("unsupported array elem %q", elemName)
	}
	return IRType{Kind: IRTypeArray, Elem: &elem, Len: n}, nil
}

func (this *spvBuilder) emitFunc(fn *IRFunc, funcID, outVar uint32) error {
	ptrEnv := map[string]uint32{}
	env := map[string]uint32{}

	for _, p := range fn.Params {
		switch p.Builtin {
		case IRBuiltinVertexIndex:
			ptrEnv[p.Name] = this.viPtr
		case IRBuiltinNone:
			if p.Location < 0 {
				return fmt.Errorf("spirv: undecorated param %s", p.Name)
			}
			ptr, ok := this.locInputs[p.Location]
			if !ok || ptr == 0 {
				return fmt.Errorf("spirv: missing input for @location(%d)", p.Location)
			}
			ptrEnv[p.Name] = ptr
		default:
			return fmt.Errorf("spirv: unsupported param %s", p.Name)
		}
	}

	this.emitTo(&this.fns, spvOpFunction, this.tyVoid, funcID, spvFunctionControlNone, this.tyFnV)
	label := this.id()
	this.emitTo(&this.fns, spvOpLabel, label)

	type local struct {
		name string
		ptr  uint32
		init IRExpr
	}
	var locals []local
	for _, st := range fn.Body {
		if v, ok := st.(*IRVar); ok {
			var ptrTy uint32
			if v.Type.Kind == IRTypeArray {
				ptrTy = this.tyFnArr[v.Type.String()]
				if ptrTy == 0 {
					return fmt.Errorf("spirv: no function ptr type for %s", v.Type)
				}
			} else {
				return fmt.Errorf("spirv: only array locals supported in subset, got %s", v.Type)
			}
			ptr := this.id()
			this.emitTo(&this.fns, spvOpVariable, ptrTy, ptr, spvStorageFunction)
			locals = append(locals, local{name: v.Name, ptr: ptr, init: v.Init})
			ptrEnv[v.Name] = ptr
		}
	}

	li := 0
	for _, st := range fn.Body {
		switch s := st.(type) {
		case *IRVar:
			lv := locals[li]
			li++
			val, err := this.emitExpr(s.Init, env, ptrEnv)
			if err != nil {
				return err
			}
			this.emitTo(&this.fns, spvOpStore, lv.ptr, val)
		case *IRReturn:
			if s.Value != nil {
				val, err := this.emitExpr(s.Value, env, ptrEnv)
				if err != nil {
					return err
				}
				this.emitTo(&this.fns, spvOpStore, outVar, val)
			}
			this.emitTo(&this.fns, spvOpReturn)
		default:
			return fmt.Errorf("spirv: stmt %T", st)
		}
	}
	this.emitTo(&this.fns, spvOpFunctionEnd)
	return nil
}

func (this *spvBuilder) emitExpr(e IRExpr, env, ptrEnv map[string]uint32) (uint32, error) {
	switch x := e.(type) {
	case *IRFloat:
		id := this.fConst[x.Value]
		if id == 0 {
			return 0, fmt.Errorf("spirv: missing f32 const %v", x.Value)
		}
		return id, nil
	case *IRUint:
		id := this.uConst[x.Value]
		if id == 0 {
			return 0, fmt.Errorf("spirv: missing u32 const %v", x.Value)
		}
		return id, nil
	case *IRIdent:
		if u, ok := this.uniformMembers[x.Name]; ok {
			idx := this.uConst[u.member]
			if idx == 0 {
				return 0, fmt.Errorf("spirv: missing member index const %d", u.member)
			}
			chain := this.id()
			this.emitTo(&this.fns, spvOpAccessChain, u.ptrTy, chain, this.uboVar, idx)
			id := this.id()
			this.emitTo(&this.fns, spvOpLoad, u.valTy, id, chain)
			return id, nil
		}
		if ptr, ok := ptrEnv[x.Name]; ok {
			ty, err := this.typeID(x.Typ)
			if err != nil {
				return 0, err
			}
			id := this.id()
			this.emitTo(&this.fns, spvOpLoad, ty, id, ptr)
			return id, nil
		}
		if v, ok := env[x.Name]; ok {
			return v, nil
		}
		return 0, fmt.Errorf("spirv: unknown ident %q", x.Name)
	case *IRConstruct:
		return this.emitConstruct(x, env, ptrEnv)
	case *IRIndex:
		name := ""
		if id, ok := x.Base.(*IRIdent); ok {
			name = id.Name
		} else {
			return 0, fmt.Errorf("spirv: index base must be ident")
		}
		basePtr, ok := ptrEnv[name]
		if !ok {
			return 0, fmt.Errorf("spirv: index base %q not a variable", name)
		}
		idx, err := this.emitExpr(x.Index, env, ptrEnv)
		if err != nil {
			return 0, err
		}
		chain := this.id()
		this.emitTo(&this.fns, spvOpAccessChain, this.tyFnV2, chain, basePtr, idx)
		loaded := this.id()
		this.emitTo(&this.fns, spvOpLoad, this.tyV2, loaded, chain)
		return loaded, nil
	default:
		return 0, fmt.Errorf("spirv: expr %T", e)
	}
}

func (this *spvBuilder) emitConstruct(c *IRConstruct, env, ptrEnv map[string]uint32) (uint32, error) {
	ty, err := this.typeID(c.Typ)
	if err != nil {
		return 0, err
	}
	var ops []uint32
	if c.Typ.Kind == IRTypeVec4F && len(c.Args) == 3 && c.Args[0].TypeOf().Kind == IRTypeVec2F {
		for _, a := range c.Args {
			id, err := this.emitExpr(a, env, ptrEnv)
			if err != nil {
				return 0, err
			}
			ops = append(ops, id)
		}
	} else {
		ops = make([]uint32, len(c.Args))
		for i, a := range c.Args {
			id, err := this.emitExpr(a, env, ptrEnv)
			if err != nil {
				return 0, err
			}
			ops[i] = id
		}
	}
	id := this.id()
	this.emitTo(&this.fns, spvOpCompositeConstruct, append([]uint32{ty, id}, ops...)...)
	return id, nil
}
