package wgsl

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

type kind int

const (
	tokEOF kind = iota
	tokIdent
	tokNumber
	tokAt       // @
	tokLParen   // (
	tokRParen   // )
	tokLBrace   // {
	tokRBrace   // }
	tokLBracket // [
	tokRBracket // ]
	tokLt       // <
	tokGt       // >
	tokComma
	tokColon
	tokSemi
	tokArrow // ->
	tokEq
	tokMinus // -
	tokOther
)

type token struct {
	kind kind
	text string
	line int
	col  int
}

func lex(src string) ([]token, error) {
	var toks []token
	line, col := 1, 1
	i := 0
	for i < len(src) {
		r, size := utf8.DecodeRuneInString(src[i:])
		startLine, startCol := line, col
		switch {
		case unicode.IsSpace(r):
			if r == '\n' {
				line++
				col = 1
			} else {
				col++
			}
			i += size
		case r == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case r == '@':
			toks = append(toks, token{tokAt, "@", startLine, startCol})
			i += size
			col++
		case r == '(':
			toks = append(toks, token{tokLParen, "(", startLine, startCol})
			i += size
			col++
		case r == ')':
			toks = append(toks, token{tokRParen, ")", startLine, startCol})
			i += size
			col++
		case r == '{':
			toks = append(toks, token{tokLBrace, "{", startLine, startCol})
			i += size
			col++
		case r == '}':
			toks = append(toks, token{tokRBrace, "}", startLine, startCol})
			i += size
			col++
		case r == '[':
			toks = append(toks, token{tokLBracket, "[", startLine, startCol})
			i += size
			col++
		case r == ']':
			toks = append(toks, token{tokRBracket, "]", startLine, startCol})
			i += size
			col++
		case r == '<':
			toks = append(toks, token{tokLt, "<", startLine, startCol})
			i += size
			col++
		case r == '>':
			toks = append(toks, token{tokGt, ">", startLine, startCol})
			i += size
			col++
		case r == ',':
			toks = append(toks, token{tokComma, ",", startLine, startCol})
			i += size
			col++
		case r == ':':
			toks = append(toks, token{tokColon, ":", startLine, startCol})
			i += size
			col++
		case r == ';':
			toks = append(toks, token{tokSemi, ";", startLine, startCol})
			i += size
			col++
		case r == '=':
			toks = append(toks, token{tokEq, "=", startLine, startCol})
			i += size
			col++
		case r == '-' && i+1 < len(src) && src[i+1] == '>':
			toks = append(toks, token{tokArrow, "->", startLine, startCol})
			i += 2
			col += 2
		case r == '-':
			toks = append(toks, token{tokMinus, "-", startLine, startCol})
			i += size
			col++
		case unicode.IsLetter(r) || r == '_':
			j := i + size
			c := col + 1
			for j < len(src) {
				rj, sj := utf8.DecodeRuneInString(src[j:])
				if !unicode.IsLetter(rj) && !unicode.IsDigit(rj) && rj != '_' {
					break
				}
				j += sj
				c++
			}
			toks = append(toks, token{tokIdent, src[i:j], startLine, startCol})
			i = j
			col = c
		case unicode.IsDigit(r) || r == '.':
			j := i + size
			c := col + 1
			for j < len(src) {
				rj, sj := utf8.DecodeRuneInString(src[j:])
				if !unicode.IsDigit(rj) && rj != '.' && rj != 'e' && rj != 'E' && rj != '-' && rj != '+' && rj != 'f' {
					break
				}
				j += sj
				c++
			}
			toks = append(toks, token{tokNumber, src[i:j], startLine, startCol})
			i = j
			col = c
		default:
			toks = append(toks, token{tokOther, string(r), startLine, startCol})
			i += size
			col++
		}
	}
	toks = append(toks, token{tokEOF, "", line, col})
	return toks, nil
}

func parse(toks []token) (*AST, error) {
	p := &parser{toks: toks}
	ast := &AST{}
	for p.cur().kind != tokEOF {
		attrs, err := p.parseAttributes()
		if err != nil {
			return nil, err
		}
		if p.cur().kind != tokIdent {
			return nil, fmt.Errorf("wgsl: line %d:%d: unexpected top-level %q", p.cur().line, p.cur().col, p.cur().text)
		}
		switch p.cur().text {
		case "fn":
			fn, err := p.parseFunctionWithAttrs(attrs)
			if err != nil {
				return nil, err
			}
			ast.Functions = append(ast.Functions, fn)
		case "var":
			g, err := p.parseGlobalVar(attrs)
			if err != nil {
				return nil, err
			}
			ast.Globals = append(ast.Globals, g)
		default:
			return nil, fmt.Errorf("wgsl: line %d:%d: unexpected top-level %q", p.cur().line, p.cur().col, p.cur().text)
		}
	}
	return ast, nil
}

type parser struct {
	toks []token
	i    int
}

func (this *parser) cur() token {
	if this.i >= len(this.toks) {
		return token{kind: tokEOF}
	}
	return this.toks[this.i]
}

func (this *parser) eat(k kind) (token, error) {
	t := this.cur()
	if t.kind != k {
		return t, fmt.Errorf("wgsl: line %d:%d: expected %s, got %q", t.line, t.col, kindName(k), t.text)
	}
	this.i++
	return t, nil
}

func kindName(k kind) string {
	switch k {
	case tokIdent:
		return "identifier"
	case tokNumber:
		return "number"
	case tokLParen:
		return "'('"
	case tokRParen:
		return "')'"
	case tokLBrace:
		return "'{'"
	case tokRBrace:
		return "'}'"
	case tokLBracket:
		return "'['"
	case tokRBracket:
		return "']'"
	case tokLt:
		return "'<'"
	case tokGt:
		return "'>'"
	case tokComma:
		return "','"
	case tokColon:
		return "':'"
	case tokSemi:
		return "';'"
	case tokArrow:
		return "'->'"
	case tokEq:
		return "'='"
	case tokMinus:
		return "'-'"
	case tokAt:
		return "'@'"
	default:
		return fmt.Sprintf("token(%d)", k)
	}
}

func (this *parser) parseAttributes() ([]Attribute, error) {
	var attrs []Attribute
	for this.cur().kind == tokAt {
		this.i++ // @
		name, err := this.eat(tokIdent)
		if err != nil {
			return nil, err
		}
		attr := Attribute{Name: name.text}
		if this.cur().kind == tokLParen {
			this.i++
			for this.cur().kind != tokRParen && this.cur().kind != tokEOF {
				arg, err := this.parsePrimary()
				if err != nil {
					return nil, err
				}
				attr.Args = append(attr.Args, arg)
				if this.cur().kind == tokComma {
					this.i++
				}
			}
			if _, err := this.eat(tokRParen); err != nil {
				return nil, err
			}
		}
		attrs = append(attrs, attr)
	}
	return attrs, nil
}

func (this *parser) applyStage(fn *Function, attrs []Attribute) {
	fn.Attrs = attrs
	for _, a := range attrs {
		switch a.Name {
		case StageVertex:
			fn.Stage = StageVertex
			fn.EntryPoint = true
		case StageFragment:
			fn.Stage = StageFragment
			fn.EntryPoint = true
		case StageCompute:
			fn.Stage = StageCompute
			fn.EntryPoint = true
		}
	}
}

func (this *parser) parseType() (*TypeExpr, error) {
	name, err := this.eat(tokIdent)
	if err != nil {
		return nil, err
	}
	t := &TypeExpr{Name: name.text}
	if this.cur().kind == tokLt {
		this.i++
		for this.cur().kind != tokGt && this.cur().kind != tokEOF {
			arg, err := this.parseTypeArg()
			if err != nil {
				return nil, err
			}
			t.Args = append(t.Args, arg)
			if this.cur().kind == tokComma {
				this.i++
			}
		}
		if _, err := this.eat(tokGt); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (this *parser) parseTypeArg() (Expr, error) {
	switch this.cur().kind {
	case tokNumber:
		t := this.cur()
		this.i++
		return &LitExpr{Text: t.text}, nil
	case tokMinus:
		this.i++
		t, err := this.eat(tokNumber)
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: "-", X: &LitExpr{Text: t.text}}, nil
	case tokIdent:
		return this.parseType()
	default:
		t := this.cur()
		return nil, fmt.Errorf("wgsl: line %d:%d: expected type argument, got %q", t.line, t.col, t.text)
	}
}

func (this *parser) parseFunction() (Function, error) {
	attrs, err := this.parseAttributes()
	if err != nil {
		return Function{}, err
	}
	return this.parseFunctionWithAttrs(attrs)
}

func (this *parser) parseGlobalVar(attrs []Attribute) (GlobalVar, error) {
	var g GlobalVar
	g.Attrs = attrs
	kw, err := this.eat(tokIdent)
	if err != nil {
		return g, err
	}
	if kw.text != "var" {
		return g, fmt.Errorf("wgsl: line %d:%d: expected var, got %q", kw.line, kw.col, kw.text)
	}
	// var<uniform|storage[, access]> name : type;
	// 或 var name : texture_2d<f32>|sampler;（无地址空间）
	if this.cur().kind == tokLt {
		this.i++
		space, err := this.eat(tokIdent)
		if err != nil {
			return g, err
		}
		g.AddressSpace = space.text
		if this.cur().kind == tokComma {
			this.i++
			access, err := this.eat(tokIdent)
			if err != nil {
				return g, err
			}
			g.Access = access.text
		}
		if _, err := this.eat(tokGt); err != nil {
			return g, err
		}
	}
	name, err := this.eat(tokIdent)
	if err != nil {
		return g, err
	}
	g.Name = name.text
	if _, err := this.eat(tokColon); err != nil {
		return g, err
	}
	typ, err := this.parseType()
	if err != nil {
		return g, err
	}
	g.Type = typ
	if _, err := this.eat(tokSemi); err != nil {
		return g, err
	}
	return g, nil
}

func (this *parser) parseFunctionWithAttrs(attrs []Attribute) (Function, error) {
	var fn Function
	this.applyStage(&fn, attrs)

	kw, err := this.eat(tokIdent)
	if err != nil {
		return fn, err
	}
	if kw.text != "fn" {
		return fn, fmt.Errorf("wgsl: line %d:%d: expected fn, got %q", kw.line, kw.col, kw.text)
	}
	name, err := this.eat(tokIdent)
	if err != nil {
		return fn, err
	}
	fn.Name = name.text

	if _, err := this.eat(tokLParen); err != nil {
		return fn, err
	}
	for this.cur().kind != tokRParen && this.cur().kind != tokEOF {
		paramAttrs, err := this.parseAttributes()
		if err != nil {
			return fn, err
		}
		paramName, err := this.eat(tokIdent)
		if err != nil {
			return fn, err
		}
		param := Param{Attrs: paramAttrs, Name: paramName.text}
		if this.cur().kind == tokColon {
			this.i++
			typ, err := this.parseType()
			if err != nil {
				return fn, err
			}
			param.Type = typ
		}
		fn.Params = append(fn.Params, param)
		if this.cur().kind == tokComma {
			this.i++
		}
	}
	if _, err := this.eat(tokRParen); err != nil {
		return fn, err
	}

	if this.cur().kind == tokArrow {
		this.i++
		retAttrs, err := this.parseAttributes()
		if err != nil {
			return fn, err
		}
		fn.ReturnAttrs = retAttrs
		typ, err := this.parseType()
		if err != nil {
			return fn, err
		}
		fn.ReturnType = typ
	}

	body, err := this.parseBlock()
	if err != nil {
		return fn, err
	}
	fn.Body = body
	return fn, nil
}

func (this *parser) parseBlock() ([]Stmt, error) {
	if _, err := this.eat(tokLBrace); err != nil {
		return nil, err
	}
	var stmts []Stmt
	for this.cur().kind != tokRBrace && this.cur().kind != tokEOF {
		st, err := this.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, st)
	}
	if _, err := this.eat(tokRBrace); err != nil {
		return nil, err
	}
	return stmts, nil
}

func (this *parser) parseStmt() (Stmt, error) {
	switch {
	case this.cur().kind == tokIdent && this.cur().text == "var":
		this.i++
		name, err := this.eat(tokIdent)
		if err != nil {
			return nil, err
		}
		st := &VarStmt{Name: name.text}
		if this.cur().kind == tokColon {
			this.i++
			typ, err := this.parseType()
			if err != nil {
				return nil, err
			}
			st.Type = typ
		}
		if _, err := this.eat(tokEq); err != nil {
			return nil, err
		}
		init, err := this.parseExpr()
		if err != nil {
			return nil, err
		}
		st.Init = init
		if _, err := this.eat(tokSemi); err != nil {
			return nil, err
		}
		return st, nil
	case this.cur().kind == tokIdent && this.cur().text == "return":
		this.i++
		st := &ReturnStmt{}
		if this.cur().kind != tokSemi {
			v, err := this.parseExpr()
			if err != nil {
				return nil, err
			}
			st.Value = v
		}
		if _, err := this.eat(tokSemi); err != nil {
			return nil, err
		}
		return st, nil
	default:
		lhs, err := this.parseExpr()
		if err != nil {
			return nil, err
		}
		if this.cur().kind != tokEq {
			t := this.cur()
			return nil, fmt.Errorf("wgsl: line %d:%d: unexpected statement start %q", t.line, t.col, t.text)
		}
		this.i++
		rhs, err := this.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := this.eat(tokSemi); err != nil {
			return nil, err
		}
		return &AssignStmt{Dest: lhs, Value: rhs}, nil
	}
}

func (this *parser) parseExpr() (Expr, error) {
	return this.parsePrimary()
}

func (this *parser) parsePrimary() (Expr, error) {
	var base Expr
	switch this.cur().kind {
	case tokMinus:
		this.i++
		x, err := this.parsePrimary()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: "-", X: x}, nil
	case tokNumber:
		t := this.cur()
		this.i++
		base = &LitExpr{Text: t.text}
	case tokIdent:
		// 可能是类型构造：ident / ident<template>(...)
		if this.isTypeConstructorStart() {
			typ, err := this.parseType()
			if err != nil {
				return nil, err
			}
			base = typ
		} else {
			t := this.cur()
			this.i++
			base = &IdentExpr{Name: t.text}
		}
	case tokLParen:
		this.i++
		e, err := this.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := this.eat(tokRParen); err != nil {
			return nil, err
		}
		base = e
	default:
		t := this.cur()
		return nil, fmt.Errorf("wgsl: line %d:%d: unexpected expression %q", t.line, t.col, t.text)
	}

	for {
		switch this.cur().kind {
		case tokLParen:
			this.i++
			var args []Expr
			for this.cur().kind != tokRParen && this.cur().kind != tokEOF {
				arg, err := this.parseExpr()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
				if this.cur().kind == tokComma {
					this.i++
				}
			}
			if _, err := this.eat(tokRParen); err != nil {
				return nil, err
			}
			base = &CallExpr{Callee: base, Args: args}
		case tokLBracket:
			this.i++
			idx, err := this.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := this.eat(tokRBracket); err != nil {
				return nil, err
			}
			base = &IndexExpr{Base: base, Index: idx}
		default:
			return base, nil
		}
	}
}

// isTypeConstructorStart 检测 '(' 之前是否为 ident<...> 或已知向量/数组类型名。
func (this *parser) isTypeConstructorStart() bool {
	if this.cur().kind != tokIdent {
		return false
	}
	name := this.cur().text
	if this.i+1 < len(this.toks) && this.toks[this.i+1].kind == tokLt {
		return true
	}
	switch name {
	case "vec2f", "vec3f", "vec4f", "vec2", "vec3", "vec4",
		"vec2i", "vec3i", "vec4i", "vec2u", "vec3u", "vec4u",
		"mat2x2f", "mat3x3f", "mat4x4f", "array":
		return true
	}
	return false
}
