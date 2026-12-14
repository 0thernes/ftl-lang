// Package parser parses FTL source into an AST.
package parser

import (
	"fmt"

	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/lexer"
)

// Parse turns source into a file.
func Parse(src string) (*ast.File, error) {
	toks, err := lexer.Lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(parseError); ok {
				err = e
				return
			}
			panic(r)
		}
	}()
	f := p.parseFile()
	if err != nil {
		return nil, err
	}
	return f, nil
}

type parseError struct{ msg string }

func (e parseError) Error() string { return e.msg }

type parser struct {
	toks []lexer.Token
	i    int
}

func (p *parser) peek() lexer.Token {
	if p.i >= len(p.toks) {
		return lexer.Token{Kind: lexer.EOF}
	}
	return p.toks[p.i]
}

func (p *parser) bump() lexer.Token {
	t := p.peek()
	if p.i < len(p.toks) {
		p.i++
	}
	return t
}

func (p *parser) fail(t lexer.Token, msg string) {
	panic(parseError{msg: fmt.Sprintf("%d:%d: %s", t.Line, t.Col, msg)})
}

func (p *parser) want(k lexer.Kind) lexer.Token {
	t := p.peek()
	if t.Kind != k {
		p.fail(t, fmt.Sprintf("expected %s, found %s", k, t.Kind))
	}
	return p.bump()
}

func (p *parser) parseFile() *ast.File {
	f := &ast.File{}
	for p.peek().Kind != lexer.EOF {
		switch p.peek().Kind {
		case lexer.Import:
			f.Imports = append(f.Imports, p.parseImport())
		case lexer.Const:
			f.Consts = append(f.Consts, p.parseConst())
		case lexer.Struct:
			f.Structs = append(f.Structs, p.parseStruct())
		case lexer.Enum:
			f.Enums = append(f.Enums, p.parseEnum())
		case lexer.Trait:
			f.Traits = append(f.Traits, p.parseTrait())
		case lexer.Impl:
			im, fns := p.parseImpl()
			f.Impls = append(f.Impls, im)
			f.Funcs = append(f.Funcs, fns...)
		case lexer.Fn, lexer.Extern:
			f.Funcs = append(f.Funcs, p.parseFunc())
		default:
			p.fail(p.peek(), "expected fn, struct, enum, trait, impl, const, import, or extern")
		}
	}
	return f
}

func (p *parser) parseImport() *ast.ImportDecl {
	kw := p.want(lexer.Import)
	s := p.want(lexer.String)
	p.want(lexer.Semi)
	return &ast.ImportDecl{P: pos(kw), Path: s.Lit}
}

func (p *parser) parseConst() *ast.ConstDecl {
	kw := p.want(lexer.Const)
	name := p.want(lexer.Ident)
	p.want(lexer.Colon)
	ty := p.parseType()
	p.want(lexer.Assign)
	v := p.parseExpr()
	p.want(lexer.Semi)
	return &ast.ConstDecl{P: pos(kw), Name: name.Lit, Type: ty, Value: v}
}

func (p *parser) parseTrait() *ast.TraitDecl {
	kw := p.want(lexer.Trait)
	name := p.want(lexer.Ident)
	p.want(lexer.LBrace)
	var methods []string
	for p.peek().Kind != lexer.RBrace && p.peek().Kind != lexer.EOF {
		p.want(lexer.Fn)
		id := p.want(lexer.Ident)
		methods = append(methods, id.Lit)
		for p.peek().Kind != lexer.Semi && p.peek().Kind != lexer.EOF && p.peek().Kind != lexer.RBrace {
			p.bump()
		}
		if p.peek().Kind == lexer.Semi {
			p.bump()
		}
	}
	p.want(lexer.RBrace)
	return &ast.TraitDecl{P: pos(kw), Name: name.Lit, Methods: methods}
}

func (p *parser) parseImpl() (*ast.ImplDecl, []*ast.FuncDecl) {
	kw := p.want(lexer.Impl)
	tr := p.want(lexer.Ident)
	if p.peek().Kind != lexer.For {
		p.fail(p.peek(), "expected for")
	}
	p.bump()
	ty := p.want(lexer.Ident)
	p.want(lexer.LBrace)
	var fns []*ast.FuncDecl
	for p.peek().Kind == lexer.Fn {
		fns = append(fns, p.parseFunc())
	}
	p.want(lexer.RBrace)
	return &ast.ImplDecl{P: pos(kw), Trait: tr.Lit, Type: ty.Lit}, fns
}

func (p *parser) parseEnum() *ast.EnumDecl {
	kw := p.want(lexer.Enum)
	name := p.want(lexer.Ident)
	p.want(lexer.LBrace)
	var vars []ast.Variant
	for p.peek().Kind != lexer.RBrace && p.peek().Kind != lexer.EOF {
		id := p.want(lexer.Ident)
		v := ast.Variant{P: pos(id), Name: id.Lit}
		if p.peek().Kind == lexer.LParen {
			p.bump()
			v.Type = p.parseType()
			p.want(lexer.RParen)
		}
		if p.peek().Kind == lexer.Comma {
			p.bump()
		}
		vars = append(vars, v)
	}
	p.want(lexer.RBrace)
	return &ast.EnumDecl{P: pos(kw), Name: name.Lit, Variants: vars}
}

func (p *parser) parseStruct() *ast.StructDecl {
	kw := p.want(lexer.Struct)
	packed := false
	align := 0
	for p.peek().Kind == lexer.Packed || (p.peek().Kind == lexer.Ident && p.peek().Lit == "align") {
		if p.peek().Kind == lexer.Packed {
			p.bump()
			packed = true
			continue
		}
		p.bump()
		p.want(lexer.LParen)
		n := p.want(lexer.Int)
		p.want(lexer.RParen)
		align = int(n.Val)
	}
	name := p.want(lexer.Ident)
	p.want(lexer.LBrace)
	var fields []ast.Field
	for p.peek().Kind != lexer.RBrace && p.peek().Kind != lexer.EOF {
		id := p.want(lexer.Ident)
		p.want(lexer.Colon)
		ty := p.parseType()
		bits := 0
		if p.peek().Kind == lexer.Colon {
			p.bump()
			b := p.want(lexer.Int)
			bits = int(b.Val)
		}
		p.want(lexer.Semi)
		fields = append(fields, ast.Field{P: ast.Pos{Line: id.Line, Col: id.Col}, Name: id.Lit, Type: ty, Bits: bits})
	}
	p.want(lexer.RBrace)
	return &ast.StructDecl{P: pos(kw), Packed: packed, Align: align, Name: name.Lit, Fields: fields}
}

func (p *parser) parseFunc() *ast.FuncDecl {
	ext := false
	var kw lexer.Token
	if p.peek().Kind == lexer.Extern {
		ext = true
		kw = p.bump()
		p.want(lexer.Fn)
	} else {
		kw = p.want(lexer.Fn)
	}
	var recv *ast.Param
	var name lexer.Token
	if p.peek().Kind == lexer.LParen {
		p.bump()
		rn := p.want(lexer.Ident)
		p.want(lexer.Colon)
		rt := p.parseType()
		p.want(lexer.RParen)
		recv = &ast.Param{P: pos(rn), Name: rn.Lit, Type: rt}
		name = p.want(lexer.Ident)
	} else {
		name = p.want(lexer.Ident)
	}
	var tparams, bounds []string
	if p.peek().Kind == lexer.Lt {
		p.bump()
		for {
			id := p.want(lexer.Ident)
			tparams = append(tparams, id.Lit)
			bound := ""
			if p.peek().Kind == lexer.Colon {
				p.bump()
				b := p.want(lexer.Ident)
				bound = b.Lit
			}
			bounds = append(bounds, bound)
			if p.peek().Kind == lexer.Comma {
				p.bump()
				continue
			}
			break
		}
		p.want(lexer.Gt)
	}
	p.want(lexer.LParen)
	var params []ast.Param
	if p.peek().Kind != lexer.RParen {
		for {
			id := p.want(lexer.Ident)
			p.want(lexer.Colon)
			ty := p.parseType()
			params = append(params, ast.Param{P: pos(id), Name: id.Lit, Type: ty})
			if p.peek().Kind == lexer.Comma {
				p.bump()
				continue
			}
			break
		}
	}
	p.want(lexer.RParen)
	var result ast.TypeExpr
	if p.peek().Kind == lexer.Arrow {
		p.bump()
		result = p.parseType()
	}
	var hasEnergy bool
	var energy int64
	swap := false
	for p.peek().Kind == lexer.At {
		p.bump()
		ann := p.want(lexer.Ident)
		switch ann.Lit {
		case "energy":
			p.want(lexer.LParen)
			n := p.want(lexer.Int)
			p.want(lexer.RParen)
			hasEnergy = true
			energy = n.Val
		case "swap":
			swap = true
		default:
			p.fail(ann, "unknown annotation @"+ann.Lit)
		}
	}
	if ext {
		p.want(lexer.Semi)
		return &ast.FuncDecl{P: pos(kw), Name: name.Lit, TypeParams: tparams, Bounds: bounds, Receiver: recv, Params: params, Result: result, Extern: true, HasEnergy: hasEnergy, Energy: energy, Swap: swap}
	}
	body := p.parseBlock()
	return &ast.FuncDecl{P: pos(kw), Name: name.Lit, TypeParams: tparams, Bounds: bounds, Receiver: recv, Params: params, Result: result, Body: body, HasEnergy: hasEnergy, Energy: energy, Swap: swap}
}

func (p *parser) parseType() ast.TypeExpr {
	t := p.peek()
	if t.Kind == lexer.Fn {
		return p.parseFuncType()
	}
	if t.Kind == lexer.LParen {
		// Tuple type (int, i32) — distinguished from a parenthesized type by a comma.
		if p.i+2 < len(p.toks) && p.looksLikeTupleType() {
			return p.parseTupleType()
		}
	}
	if t.Kind == lexer.LBrack {
		p.bump()
		elem := p.parseType()
		p.want(lexer.RBrack)
		return &ast.SliceType{P: pos(t), Elem: elem}
	}
	id := p.want(lexer.Ident)
	return &ast.NamedType{P: pos(id), Name: id.Lit}
}

func (p *parser) parseFuncType() ast.TypeExpr {
	kw := p.want(lexer.Fn)
	p.want(lexer.LParen)
	var params []ast.TypeExpr
	if p.peek().Kind != lexer.RParen {
		for {
			params = append(params, p.parseType())
			if p.peek().Kind == lexer.Comma {
				p.bump()
				continue
			}
			break
		}
	}
	p.want(lexer.RParen)
	var result ast.TypeExpr
	if p.peek().Kind == lexer.Arrow {
		p.bump()
		result = p.parseType()
	}
	return &ast.FuncTypeExpr{P: pos(kw), Params: params, Result: result}
}

func (p *parser) looksLikeTupleType() bool {
	// Called when peek is '('. Scan for a comma before the matching ')' at depth 1.
	depth := 0
	for i := p.i; i < len(p.toks); i++ {
		switch p.toks[i].Kind {
		case lexer.LParen, lexer.LBrack, lexer.LBrace:
			depth++
		case lexer.RParen, lexer.RBrack, lexer.RBrace:
			depth--
			if depth == 0 {
				return false
			}
		case lexer.Comma:
			if depth == 1 {
				return true
			}
		case lexer.EOF:
			return false
		}
	}
	return false
}

func (p *parser) parseTupleType() ast.TypeExpr {
	// Represented as a named type "tuple" is wrong. Use a struct-like slice of types
	// stored as a FuncTypeExpr with no arrow meaning a tuple. Callers check Params and a nil Result
	// only when the keyword wasn't fn. Use a dedicated encoding: NamedType is insufficient.
	// We encode tuples as FuncTypeExpr with P set and Result nil AND Params set, but function
	// types also have Result nil for void. Distinguish by a leading dummy?
	// Better: the first "param" is fine and we set a sentinel via the keyword position Col = -1.
	kw := p.want(lexer.LParen)
	var params []ast.TypeExpr
	for {
		params = append(params, p.parseType())
		if p.peek().Kind == lexer.Comma {
			p.bump()
			if p.peek().Kind == lexer.RParen {
				break
			}
			continue
		}
		break
	}
	p.want(lexer.RParen)
	return &ast.FuncTypeExpr{P: ast.Pos{Line: kw.Line, Col: -kw.Col}, Params: params}
}

func (p *parser) parseBlock() *ast.Block {
	t := p.want(lexer.LBrace)
	var stmts []ast.Stmt
	for p.peek().Kind != lexer.RBrace && p.peek().Kind != lexer.EOF {
		stmts = append(stmts, p.parseStmt())
	}
	p.want(lexer.RBrace)
	return &ast.Block{P: pos(t), Stmts: stmts}
}

func (p *parser) parseStmt() ast.Stmt {
	switch p.peek().Kind {
	case lexer.Let:
		return p.parseLet(false)
	case lexer.Var:
		return p.parseLet(true)
	case lexer.If:
		return p.parseIf()
	case lexer.While:
		return p.parseWhile()
	case lexer.For:
		return p.parseFor()
	case lexer.Return:
		return p.parseReturn()
	case lexer.Defer:
		return p.parseDefer()
	case lexer.Match:
		return p.parseMatch()
	case lexer.Region:
		return p.parseRegion()
	default:
		e := p.parseExpr()
		if p.peek().Kind == lexer.Assign {
			p.bump()
			if !assignable(e) {
				p.fail(p.peek(), "invalid assignment target")
			}
			v := p.parseExpr()
			p.want(lexer.Semi)
			return &ast.AssignStmt{P: e.At(), Target: e, Value: v}
		}
		p.want(lexer.Semi)
		return &ast.ExprStmt{P: e.At(), X: e}
	}
}

func assignable(e ast.Expr) bool {
	switch e.(type) {
	case *ast.Ident, *ast.Index, *ast.FieldExpr:
		return true
	default:
		return false
	}
}

func (p *parser) parseLet(mut bool) ast.Stmt {
	kw := p.bump()
	name := p.want(lexer.Ident)
	var ty ast.TypeExpr
	if p.peek().Kind == lexer.Colon {
		p.bump()
		ty = p.parseType()
	}
	p.want(lexer.Assign)
	v := p.parseExpr()
	p.want(lexer.Semi)
	return &ast.LetStmt{P: pos(kw), Mut: mut, Name: name.Lit, Type: ty, Value: v}
}

func (p *parser) parseIf() ast.Stmt {
	kw := p.want(lexer.If)
	cond := p.parseExpr()
	then := p.parseBlock()
	var els ast.Stmt
	if p.peek().Kind == lexer.Else {
		p.bump()
		if p.peek().Kind == lexer.If {
			els = p.parseIf()
		} else {
			els = p.parseBlock()
		}
	}
	return &ast.IfStmt{P: pos(kw), Cond: cond, Then: then, Else: els}
}

func (p *parser) parseRegion() ast.Stmt {
	kw := p.want(lexer.Region)
	var budget ast.Expr
	if p.peek().Kind == lexer.Ident && p.peek().Lit == "bounded" {
		p.bump()
		p.want(lexer.LParen)
		budget = p.parseExpr()
		p.want(lexer.RParen)
	}
	body := p.parseBlock()
	return &ast.RegionStmt{P: pos(kw), Budget: budget, Body: body}
}

func (p *parser) parseWhile() ast.Stmt {
	kw := p.want(lexer.While)
	cond := p.parseExpr()
	body := p.parseBlock()
	return &ast.WhileStmt{P: pos(kw), Cond: cond, Body: body}
}

func (p *parser) parseFor() ast.Stmt {
	kw := p.want(lexer.For)
	name := p.want(lexer.Ident)
	p.want(lexer.In)
	lo := p.parseExpr()
	p.want(lexer.DotDot)
	hi := p.parseExpr()
	body := p.parseBlock()
	return &ast.ForStmt{P: pos(kw), Name: name.Lit, Lo: lo, Hi: hi, Body: body}
}

func (p *parser) parseDefer() ast.Stmt {
	kw := p.want(lexer.Defer)
	body := p.parseStmt()
	return &ast.DeferStmt{P: pos(kw), Body: body}
}

func (p *parser) parseMatch() ast.Stmt {
	kw := p.want(lexer.Match)
	scrut := p.parseExpr()
	p.want(lexer.LBrace)
	var arms []ast.MatchArm
	for p.peek().Kind != lexer.RBrace && p.peek().Kind != lexer.EOF {
		var variant, bind string
		if p.peek().Kind == lexer.Ident && p.peek().Lit == "_" {
			p.bump()
			variant = "_"
		} else {
			id := p.want(lexer.Ident)
			variant = id.Lit
			if p.peek().Kind == lexer.LParen {
				p.bump()
				b := p.want(lexer.Ident)
				bind = b.Lit
				p.want(lexer.RParen)
			}
		}
		p.want(lexer.Arrow) // `=>` is not a token. We use `->`?
		// The design uses `=>`. Lexer doesn't have fat arrow. Accept `->` as the arm arrow
		// so we don't steal `=`. Document arms as `Variant -> { ... }`.
		body := p.parseBlock()
		if p.peek().Kind == lexer.Comma {
			p.bump()
		}
		arms = append(arms, ast.MatchArm{Variant: variant, Bind: bind, Body: body})
	}
	p.want(lexer.RBrace)
	return &ast.MatchStmt{P: pos(kw), Scrut: scrut, Arms: arms}
}

func (p *parser) parseReturn() ast.Stmt {
	kw := p.want(lexer.Return)
	if p.peek().Kind == lexer.Semi {
		p.bump()
		return &ast.ReturnStmt{P: pos(kw)}
	}
	v := p.parseExpr()
	p.want(lexer.Semi)
	return &ast.ReturnStmt{P: pos(kw), Value: v}
}

func (p *parser) parseExpr() ast.Expr { return p.parseBinary(1) }

func (p *parser) parseBinary(minPrec int) ast.Expr {
	left := p.parseUnary()
	for {
		op, prec, ok := infix(p.peek().Kind)
		if !ok || prec < minPrec {
			return left
		}
		p.bump()
		if op == "as" {
			ty := p.parseType()
			left = &ast.Cast{P: left.At(), X: left, Type: ty}
			continue
		}
		right := p.parseBinary(prec + 1)
		left = &ast.Binary{P: left.At(), Op: op, L: left, R: right}
	}
}

func infix(k lexer.Kind) (string, int, bool) {
	switch k {
	case lexer.Or:
		return "||", 1, true
	case lexer.And:
		return "&&", 2, true
	case lexer.Eq:
		return "==", 3, true
	case lexer.NotEq:
		return "!=", 3, true
	case lexer.Lt:
		return "<", 4, true
	case lexer.LtEq:
		return "<=", 4, true
	case lexer.Gt:
		return ">", 4, true
	case lexer.GtEq:
		return ">=", 4, true
	case lexer.Plus:
		return "+", 5, true
	case lexer.Minus:
		return "-", 5, true
	case lexer.Star:
		return "*", 6, true
	case lexer.Slash:
		return "/", 6, true
	case lexer.Percent:
		return "%", 6, true
	case lexer.Shl:
		return "<<", 6, true
	case lexer.Shr:
		return ">>", 6, true
	case lexer.Amp:
		return "&", 5, true
	case lexer.Caret:
		return "^", 5, true
	case lexer.Pipe:
		return "|", 5, true
	case lexer.As:
		return "as", 7, true
	default:
		return "", 0, false
	}
}

func (p *parser) parseUnary() ast.Expr {
	t := p.peek()
	if t.Kind == lexer.Not || t.Kind == lexer.Minus || t.Kind == lexer.Tilde {
		p.bump()
		op := "!"
		switch t.Kind {
		case lexer.Minus:
			op = "-"
		case lexer.Tilde:
			op = "~"
		}
		x := p.parseUnary()
		return &ast.Unary{P: pos(t), Op: op, X: x}
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() ast.Expr {
	e := p.parsePrimary()
	for {
		switch p.peek().Kind {
		case lexer.LBrack:
			br := p.bump()
			idx := p.parseExpr()
			if p.peek().Kind == lexer.DotDot {
				p.bump()
				lo := p.parseExpr()
				p.want(lexer.RBrack)
				e = &ast.BitSlice{P: pos(br), X: e, Hi: idx, Lo: lo}
				continue
			}
			p.want(lexer.RBrack)
			e = &ast.Index{P: pos(br), X: e, I: idx}
		case lexer.ColonColon:
			id, ok := e.(*ast.Ident)
			if !ok {
				p.fail(p.peek(), "type arguments follow a function name")
			}
			p.bump()
			p.want(lexer.Lt)
			var targs []ast.TypeExpr
			for {
				targs = append(targs, p.parseType())
				if p.peek().Kind == lexer.Comma {
					p.bump()
					continue
				}
				break
			}
			p.want(lexer.Gt)
			args := p.parseCallArgs()
			e = &ast.Call{P: id.P, Func: id.Name, TypeArgs: targs, Args: args}
		case lexer.LParen:
			args := p.parseCallArgs()
			if id, ok := e.(*ast.Ident); ok {
				e = &ast.Call{P: id.P, Func: id.Name, Args: args}
			} else if f, ok := e.(*ast.FieldExpr); ok {
				e = &ast.MethodCall{P: f.P, Recv: f.X, Name: f.Name, Args: args}
			} else {
				e = &ast.Call{P: e.At(), Callee: e, Args: args}
			}
		case lexer.Dot:
			p.bump()
			var name string
			if p.peek().Kind == lexer.Int {
				n := p.bump()
				name = n.Lit
			} else {
				id := p.want(lexer.Ident)
				name = id.Lit
			}
			e = &ast.FieldExpr{P: e.At(), X: e, Name: name}
		default:
			return e
		}
	}
}

func (p *parser) parsePrimary() ast.Expr {
	t := p.peek()
	switch t.Kind {
	case lexer.Ident:
		p.bump()
		if p.peek().Kind == lexer.LBrace && isStructLitStart(p) {
			return p.parseStructLit(t)
		}
		return &ast.Ident{P: pos(t), Name: t.Lit}
	case lexer.Int:
		p.bump()
		return &ast.IntLit{P: pos(t), Val: t.Val}
	case lexer.Float:
		p.bump()
		return &ast.FloatLit{P: pos(t), Val: t.FVal}
	case lexer.Char:
		p.bump()
		return &ast.CharLit{P: pos(t), Val: byte(t.Val)}
	case lexer.Fn:
		return p.parseLambda()
	case lexer.String:
		p.bump()
		return &ast.StrLit{P: pos(t), Val: t.Lit}
	case lexer.True:
		p.bump()
		return &ast.BoolLit{P: pos(t), Val: true}
	case lexer.False:
		p.bump()
		return &ast.BoolLit{P: pos(t), Val: false}
	case lexer.LParen:
		p.bump()
		if p.peek().Kind == lexer.RParen {
			p.bump()
			return &ast.TupleLit{P: pos(t)}
		}
		first := p.parseExpr()
		if p.peek().Kind == lexer.Comma {
			elems := []ast.Expr{first}
			for p.peek().Kind == lexer.Comma {
				p.bump()
				if p.peek().Kind == lexer.RParen {
					break
				}
				elems = append(elems, p.parseExpr())
			}
			p.want(lexer.RParen)
			return &ast.TupleLit{P: pos(t), Elems: elems}
		}
		p.want(lexer.RParen)
		return first
	case lexer.Make:
		return p.parseMake()
	default:
		p.fail(t, fmt.Sprintf("expected expression, found %s", t.Kind))
		return nil
	}
}

// isStructLitStart reports whether `{` begins a struct literal rather than a block.
// A literal's first token is an identifier followed by `:`.
func isStructLitStart(p *parser) bool {
	// peek is LBrace. Look ahead.
	if p.i+1 >= len(p.toks) {
		return false
	}
	n1 := p.toks[p.i+1]
	if n1.Kind == lexer.RBrace {
		return true
	}
	if n1.Kind != lexer.Ident || p.i+2 >= len(p.toks) {
		return false
	}
	return p.toks[p.i+2].Kind == lexer.Colon
}

func (p *parser) parseStructLit(name lexer.Token) ast.Expr {
	p.want(lexer.LBrace)
	var fields []ast.FieldInit
	if p.peek().Kind != lexer.RBrace {
		for {
			id := p.want(lexer.Ident)
			p.want(lexer.Colon)
			v := p.parseExpr()
			fields = append(fields, ast.FieldInit{Name: id.Lit, Value: v})
			if p.peek().Kind == lexer.Comma {
				p.bump()
				if p.peek().Kind == lexer.RBrace {
					break
				}
				continue
			}
			break
		}
	}
	p.want(lexer.RBrace)
	return &ast.StructLit{P: pos(name), Name: name.Lit, Fields: fields}
}

func (p *parser) parseCallArgs() []ast.Expr {
	p.want(lexer.LParen)
	var args []ast.Expr
	if p.peek().Kind != lexer.RParen {
		for {
			args = append(args, p.parseExpr())
			if p.peek().Kind == lexer.Comma {
				p.bump()
				continue
			}
			break
		}
	}
	p.want(lexer.RParen)
	return args
}

func (p *parser) parseLambda() ast.Expr {
	kw := p.want(lexer.Fn)
	p.want(lexer.LParen)
	var params []ast.Param
	if p.peek().Kind != lexer.RParen {
		for {
			id := p.want(lexer.Ident)
			p.want(lexer.Colon)
			ty := p.parseType()
			params = append(params, ast.Param{P: pos(id), Name: id.Lit, Type: ty})
			if p.peek().Kind == lexer.Comma {
				p.bump()
				continue
			}
			break
		}
	}
	p.want(lexer.RParen)
	var result ast.TypeExpr
	if p.peek().Kind == lexer.Arrow {
		p.bump()
		result = p.parseType()
	}
	body := p.parseBlock()
	return &ast.Lambda{P: pos(kw), Params: params, Result: result, Body: body}
}

func (p *parser) parseMake() ast.Expr {
	t := p.want(lexer.Make)
	p.want(lexer.LParen)
	p.want(lexer.LBrack)
	elem := p.parseType()
	p.want(lexer.RBrack)
	p.want(lexer.Comma)
	n := p.parseExpr()
	p.want(lexer.RParen)
	return &ast.MakeExpr{P: pos(t), Elem: elem, Len: n}
}

func pos(t lexer.Token) ast.Pos { return ast.Pos{Line: t.Line, Col: t.Col} }
