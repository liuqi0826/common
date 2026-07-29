// Package wgsl 提供面向原生后端的 WGSL 解析器与编译器。
package wgsl

import "fmt"

// 着色器阶段属性。
const (
	StageVertex   = "vertex"
	StageFragment = "fragment"
	StageCompute  = "compute"
)

// Module 表示已解析的 WGSL 模块。
type Module struct {
	Source string
	Ast    *AST
}

// AST 是简化的抽象语法树。
type AST struct {
	Globals   []GlobalVar
	Functions []Function
}

// GlobalVar 是模块作用域变量（uniform / storage / texture / sampler）。
type GlobalVar struct {
	Attrs        []Attribute
	Name         string
	AddressSpace string // 例如 "uniform"、"storage"；纹理/采样器可为空
	Access       string // 例如 storage 的 "read_write"
	Type         *TypeExpr
}

// Attribute 表示 @name 或 @name(args)。
type Attribute struct {
	Name string
	Args []Expr
}

// TypeExpr 是类型名，可带模板参数（例如 array<vec2f, 3>）。
type TypeExpr struct {
	Name string
	Args []Expr // 类型标识符或字面量
}

// Param 是函数参数。
type Param struct {
	Attrs []Attribute
	Name  string
	Type  *TypeExpr
}

// Function 是 WGSL 函数声明。
type Function struct {
	Name        string
	Stage       string
	EntryPoint  bool
	Attrs       []Attribute
	Params      []Param
	ReturnAttrs []Attribute
	ReturnType  *TypeExpr
	Body        []Stmt
}

// Stmt 是语句节点。
type Stmt interface{ stmtNode() }

// VarStmt 表示 `var name [: type] = init;`。
type VarStmt struct {
	Name string
	Type *TypeExpr
	Init Expr
}

func (*VarStmt) stmtNode() {}

// ReturnStmt 表示 `return [expr];`。
type ReturnStmt struct {
	Value Expr
}

func (*ReturnStmt) stmtNode() {}

// AssignStmt 表示 `dest = value;`。
type AssignStmt struct {
	Dest  Expr
	Value Expr
}

func (*AssignStmt) stmtNode() {}

// Expr 是表达式节点。
type Expr interface{ exprNode() }

// IdentExpr 是标识符。
type IdentExpr struct{ Name string }

func (*IdentExpr) exprNode() {}

// LitExpr 是数值（或其他）字面量，保留原文（例如 "0.5"、"3"）。
type LitExpr struct{ Text string }

func (*LitExpr) exprNode() {}

// UnaryExpr 是前缀运算符（例如 -0.5）。
type UnaryExpr struct {
	Op string
	X  Expr
}

func (*UnaryExpr) exprNode() {}

// CallExpr 表示 callee(args)——用于函数调用与类型构造。
type CallExpr struct {
	Callee Expr
	Args   []Expr
}

func (*CallExpr) exprNode() {}

// IndexExpr 表示 base[index]。
type IndexExpr struct {
	Base  Expr
	Index Expr
}

func (*IndexExpr) exprNode() {}

// TypeExpr 也可作为类型构造的调用目标，例如 vec2f(...)。
func (*TypeExpr) exprNode() {}

// Parse 将 WGSL 源码解析为 Module（覆盖三角形着色器所用子集）。
func Parse(source string) (*Module, error) {
	toks, err := lex(source)
	if err != nil {
		return nil, err
	}
	ast, err := parse(toks)
	if err != nil {
		return nil, err
	}
	return &Module{Source: source, Ast: ast}, nil
}

// Validate 对三角形 / compute 子集做基本语义检查。
func (this *Module) Validate() error {
	if this == nil || this.Ast == nil {
		return fmt.Errorf("wgsl: nil module")
	}
	var hasV, hasF, hasC bool
	for _, f := range this.Ast.Functions {
		if !f.EntryPoint {
			continue
		}
		switch f.Stage {
		case StageVertex:
			hasV = true
		case StageFragment:
			hasF = true
		case StageCompute:
			hasC = true
		}
	}
	if hasC {
		if hasV || hasF {
			return fmt.Errorf("wgsl: compute module must not mix graphics entry points")
		}
		return nil
	}
	if !hasV {
		return fmt.Errorf("wgsl: missing @vertex entry point")
	}
	if !hasF {
		return fmt.Errorf("wgsl: missing @fragment entry point")
	}
	return nil
}
