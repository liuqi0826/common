package wgsl

import "fmt"

const (
	spvOpExecutionModeLocalSize = 17 // OpExecutionMode LocalSize 的操作数

	spvExecModelGLCompute = 5

	spvDecorationBufferBlock = 3

	spvOpTypeRuntimeArray = 29
)

// finishCompute 为仅含 compute 的模块构建 SPIR-V（无图形入口点）。
func (this *spvBuilder) finishCompute() []uint32 {
	hdr := []uint32{
		spirvMagic,
		0x00010000,
		0,
		this.next,
		0,
	}
	var preamble []uint32
	this.emitTo(&preamble, spvOpCapability, spvCapabilityShader)
	this.emitTo(&preamble, spvOpMemoryModel, spvAddressingLogical, spvMemoryGLSL450)
	this.emitEntryPoint(&preamble, spvExecModelGLCompute, this.vsFunc, this.vsName, this.vsIfaces)
	wg := this.workgroup
	this.emitTo(&preamble, spvOpExecutionMode, this.vsFunc, spvOpExecutionModeLocalSize, wg[0], wg[1], wg[2])

	out := append(hdr, preamble...)
	out = append(out, this.ann...)
	out = append(out, this.types...)
	out = append(out, this.fns...)
	return out
}

// workgroup 暂存在 builder 上，供 compute LocalSize 使用。
func (this *spvBuilder) emitComputeModule(storages []IRStorage, cs *IRFunc) error {
	if len(storages) != 1 {
		return fmt.Errorf("spirv: N10 only supports one storage buffer, got %d", len(storages))
	}
	s := storages[0]
	if s.Group != 0 || s.Binding != 0 {
		return fmt.Errorf("spirv: N10 only supports @group(0) @binding(0)")
	}
	if !s.ReadWrite {
		return fmt.Errorf("spirv: N10 only supports read_write storage")
	}
	if s.Type.Kind != IRTypeArray || s.Type.Elem == nil || s.Type.Elem.Kind != IRTypeU32 {
		return fmt.Errorf("spirv: N10 only supports array<u32> storage, got %s", s.Type)
	}

	this.vsName = cs.Name
	this.workgroup = cs.Workgroup
	if this.workgroup[0] == 0 {
		this.workgroup[0] = 1
	}
	if this.workgroup[1] == 0 {
		this.workgroup[1] = 1
	}
	if this.workgroup[2] == 0 {
		this.workgroup[2] = 1
	}

	this.storageVar = this.id()
	this.vsFunc = this.id()
	this.vsIfaces = []uint32{this.storageVar}

	if err := collectConsts(cs, this); err != nil {
		return err
	}
	this.uConst[0] = 0
	this.uConst[42] = 0 // 确保常见字面量存在；collectConsts 可能已登记

	this.emitTo(&this.ann, spvOpDecorate, this.storageVar, spvDecorationDescriptorSet, s.Group)
	this.emitTo(&this.ann, spvOpDecorate, this.storageVar, spvDecorationBinding, s.Binding)

	this.tyVoid = this.id()
	this.emitTo(&this.types, spvOpTypeVoid, this.tyVoid)
	this.tyU32 = this.id()
	this.emitTo(&this.types, spvOpTypeInt, this.tyU32, 32, 0)
	this.tyFnV = this.id()
	this.emitTo(&this.types, spvOpTypeFunction, this.tyFnV, this.tyVoid)

	for _, v := range sortedUints(this.uConst) {
		id := this.id()
		this.uConst[v] = id
		this.emitTo(&this.types, spvOpConstant, this.tyU32, id, v)
	}

	rtArr := this.id()
	this.emitTo(&this.ann, spvOpDecorate, rtArr, spvDecorationArrayStride, 4)
	this.emitTo(&this.types, spvOpTypeRuntimeArray, rtArr, this.tyU32)

	tyStruct := this.id()
	this.emitTo(&this.ann, spvOpDecorate, tyStruct, spvDecorationBufferBlock)
	this.emitTo(&this.ann, spvOpMemberDecorate, tyStruct, 0, spvDecorationOffset, 0)
	this.emitTo(&this.types, spvOpTypeStruct, tyStruct, rtArr)

	tyUboPtr := this.id()
	this.emitTo(&this.types, spvOpTypePointer, tyUboPtr, spvStorageUniform, tyStruct)
	this.tyUniformU32Ptr = this.id()
	this.emitTo(&this.types, spvOpTypePointer, this.tyUniformU32Ptr, spvStorageUniform, this.tyU32)
	this.emitTo(&this.types, spvOpVariable, tyUboPtr, this.storageVar, spvStorageUniform)

	this.storageName = s.Name

	return this.emitComputeFunc(cs)
}

func (this *spvBuilder) emitComputeFunc(fn *IRFunc) error {
	this.emitTo(&this.fns, spvOpFunction, this.tyVoid, this.vsFunc, spvFunctionControlNone, this.tyFnV)
	label := this.id()
	this.emitTo(&this.fns, spvOpLabel, label)

	env := map[string]uint32{}
	ptrEnv := map[string]uint32{}

	for _, st := range fn.Body {
		switch s := st.(type) {
		case *IRAssign:
			if err := this.emitAssign(s, env, ptrEnv); err != nil {
				return err
			}
		case *IRReturn:
			this.emitTo(&this.fns, spvOpReturn)
		default:
			return fmt.Errorf("spirv compute: stmt %T", st)
		}
	}
	// 若函数体没有 return，则补上
	hasRet := false
	for _, st := range fn.Body {
		if _, ok := st.(*IRReturn); ok {
			hasRet = true
			break
		}
	}
	if !hasRet {
		this.emitTo(&this.fns, spvOpReturn)
	}
	this.emitTo(&this.fns, spvOpFunctionEnd)
	return nil
}

func (this *spvBuilder) emitAssign(s *IRAssign, env, ptrEnv map[string]uint32) error {
	idx, ok := s.Dest.(*IRIndex)
	if !ok {
		return fmt.Errorf("spirv compute: assign dest must be index")
	}
	base, ok := idx.Base.(*IRIdent)
	if !ok || base.Name != this.storageName {
		return fmt.Errorf("spirv compute: assign base must be storage %q", this.storageName)
	}
	member := this.uConst[0]
	arrIdx, err := this.emitExpr(idx.Index, env, ptrEnv)
	if err != nil {
		return err
	}
	val, err := this.emitExpr(s.Value, env, ptrEnv)
	if err != nil {
		return err
	}
	chain := this.id()
	this.emitTo(&this.fns, spvOpAccessChain, this.tyUniformU32Ptr, chain, this.storageVar, member, arrIdx)
	this.emitTo(&this.fns, spvOpStore, chain, val)
	return nil
}
