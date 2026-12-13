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
		case lexer.Struct:
			f.Structs = append(f.Structs, p.parseStruct())
		case lexer.Fn:
			f.Funcs = append(f.Funcs, p.parseFunc())
		default:
			p.fail(p.peek(), "expected fn or struct")
		}
	}
	return f
}

func (p *parser) parseStruct() *ast.StructDecl {
	kw := p.want(lexer.Struct)
	name := p.want(lexer.Ident)
	p.want(lexer.LBrace)
	var fields []ast.Field
	for p.peek().Kind != lexer.RBrace && p.peek().Kind != lexer.EOF {
		id := p.want(lexer.Ident)
		p.want(lexer.Colon)
		ty := p.parseType()
		p.want(lexer.Semi)
		fields = append(fields, ast.Field{P: ast.Pos{Line: id.Line, Col: id.Col}, Name: id.Lit, Type: ty})
	}
	p.want(lexer.RBrace)
	return &ast.StructDecl{P: pos(kw), Name: name.Lit, Fields: fields}
}

func (p *parser) parseFunc() *ast.FuncDecl {
	kw := p.want(lexer.Fn)
	name := p.want(lexer.Ident)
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
	return &ast.FuncDecl{P: pos(kw), Name: name.Lit, Params: params, Result: result, Body: body}
}

func (p *parser) parseType() ast.TypeExpr {
	t := p.peek()
	if t.Kind == lexer.LBrack {
		p.bump()
		elem := p.parseType()
		p.want(lexer.RBrack)
		return &ast.SliceType{P: pos(t), Elem: elem}
	}
	id := p.want(lexer.Ident)
	return &ast.NamedType{P: pos(id), Name: id.Lit}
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
	case lexer.As:
		return "as", 7, true
	default:
		return "", 0, false
	}
}

func (p *parser) parseUnary() ast.Expr {
	t := p.peek()
	if t.Kind == lexer.Not || t.Kind == lexer.Minus {
		p.bump()
		op := "!"
		if t.Kind == lexer.Minus {
			op = "-"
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
			p.want(lexer.RBrack)
			e = &ast.Index{P: pos(br), X: e, I: idx}
		case lexer.LParen:
			id, ok := e.(*ast.Ident)
			if !ok {
				p.fail(p.peek(), "only named functions can be called")
			}
			p.bump()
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
			e = &ast.Call{P: id.P, Func: id.Name, Args: args}
		case lexer.Dot:
			p.bump()
			name := p.want(lexer.Ident)
			e = &ast.FieldExpr{P: e.At(), X: e, Name: name.Lit}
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
		e := p.parseExpr()
		p.want(lexer.RParen)
		return e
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
