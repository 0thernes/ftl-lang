package check

import "github.com/0thernes/ftl/internal/ast"

func cloneFunc(fn *ast.FuncDecl) *ast.FuncDecl {
	out := *fn
	out.Params = cloneParams(fn.Params)
	if fn.Receiver != nil {
		r := *fn.Receiver
		r.Type = cloneType(fn.Receiver.Type)
		out.Receiver = &r
	}
	out.Result = cloneType(fn.Result)
	out.Body = cloneBlock(fn.Body)
	return &out
}

func cloneParams(ps []ast.Param) []ast.Param {
	out := make([]ast.Param, len(ps))
	for i, p := range ps {
		out[i] = p
		out[i].Type = cloneType(p.Type)
	}
	return out
}

func cloneType(t ast.TypeExpr) ast.TypeExpr {
	if t == nil {
		return nil
	}
	switch t := t.(type) {
	case *ast.NamedType:
		c := *t
		return &c
	case *ast.SliceType:
		return &ast.SliceType{P: t.P, Elem: cloneType(t.Elem)}
	case *ast.FuncTypeExpr:
		ft := &ast.FuncTypeExpr{P: t.P, Result: cloneType(t.Result)}
		for _, p := range t.Params {
			ft.Params = append(ft.Params, cloneType(p))
		}
		return ft
	default:
		return t
	}
}

func cloneBlock(b *ast.Block) *ast.Block {
	if b == nil {
		return nil
	}
	out := &ast.Block{P: b.P}
	for _, s := range b.Stmts {
		out.Stmts = append(out.Stmts, cloneStmt(s))
	}
	return out
}

func cloneStmt(s ast.Stmt) ast.Stmt {
	switch s := s.(type) {
	case *ast.Block:
		return cloneBlock(s)
	case *ast.LetStmt:
		c := *s
		c.Type = cloneType(s.Type)
		c.Value = cloneExpr(s.Value)
		return &c
	case *ast.AssignStmt:
		return &ast.AssignStmt{P: s.P, Target: cloneExpr(s.Target), Value: cloneExpr(s.Value)}
	case *ast.IfStmt:
		c := &ast.IfStmt{P: s.P, Cond: cloneExpr(s.Cond), Then: cloneBlock(s.Then)}
		if s.Else != nil {
			c.Else = cloneStmt(s.Else)
		}
		return c
	case *ast.WhileStmt:
		return &ast.WhileStmt{P: s.P, Cond: cloneExpr(s.Cond), Body: cloneBlock(s.Body)}
	case *ast.ForStmt:
		return &ast.ForStmt{P: s.P, Name: s.Name, Lo: cloneExpr(s.Lo), Hi: cloneExpr(s.Hi), Body: cloneBlock(s.Body)}
	case *ast.ReturnStmt:
		return &ast.ReturnStmt{P: s.P, Value: cloneExpr(s.Value)}
	case *ast.ExprStmt:
		return &ast.ExprStmt{P: s.P, X: cloneExpr(s.X)}
	case *ast.DeferStmt:
		return &ast.DeferStmt{P: s.P, Body: cloneStmt(s.Body)}
	case *ast.MatchStmt:
		c := &ast.MatchStmt{P: s.P, Scrut: cloneExpr(s.Scrut)}
		for _, a := range s.Arms {
			c.Arms = append(c.Arms, ast.MatchArm{Variant: a.Variant, Bind: a.Bind, Body: cloneBlock(a.Body)})
		}
		return c
	default:
		return s
	}
}

func cloneExpr(e ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	switch e := e.(type) {
	case *ast.Ident:
		c := *e
		return &c
	case *ast.IntLit:
		c := *e
		return &c
	case *ast.FloatLit:
		c := *e
		return &c
	case *ast.StrLit:
		c := *e
		return &c
	case *ast.CharLit:
		c := *e
		return &c
	case *ast.BoolLit:
		c := *e
		return &c
	case *ast.Unary:
		return &ast.Unary{P: e.P, Op: e.Op, X: cloneExpr(e.X)}
	case *ast.Binary:
		return &ast.Binary{P: e.P, Op: e.Op, L: cloneExpr(e.L), R: cloneExpr(e.R)}
	case *ast.Call:
		c := &ast.Call{P: e.P, Func: e.Func, Callee: cloneExpr(e.Callee)}
		for _, a := range e.Args {
			c.Args = append(c.Args, cloneExpr(a))
		}
		for _, t := range e.TypeArgs {
			c.TypeArgs = append(c.TypeArgs, cloneType(t))
		}
		return c
	case *ast.Index:
		return &ast.Index{P: e.P, X: cloneExpr(e.X), I: cloneExpr(e.I)}
	case *ast.FieldExpr:
		return &ast.FieldExpr{P: e.P, X: cloneExpr(e.X), Name: e.Name}
	case *ast.Cast:
		return &ast.Cast{P: e.P, X: cloneExpr(e.X), Type: cloneType(e.Type)}
	case *ast.MakeExpr:
		return &ast.MakeExpr{P: e.P, Elem: cloneType(e.Elem), Len: cloneExpr(e.Len)}
	case *ast.StructLit:
		c := &ast.StructLit{P: e.P, Name: e.Name}
		for _, f := range e.Fields {
			c.Fields = append(c.Fields, ast.FieldInit{Name: f.Name, Value: cloneExpr(f.Value)})
		}
		return c
	case *ast.BitSlice:
		return &ast.BitSlice{P: e.P, X: cloneExpr(e.X), Hi: cloneExpr(e.Hi), Lo: cloneExpr(e.Lo)}
	case *ast.TupleLit:
		c := &ast.TupleLit{P: e.P}
		for _, el := range e.Elems {
			c.Elems = append(c.Elems, cloneExpr(el))
		}
		return c
	case *ast.Lambda:
		return &ast.Lambda{P: e.P, Params: cloneParams(e.Params), Result: cloneType(e.Result), Body: cloneBlock(e.Body)}
	case *ast.MethodCall:
		c := &ast.MethodCall{P: e.P, Recv: cloneExpr(e.Recv), Name: e.Name}
		for _, a := range e.Args {
			c.Args = append(c.Args, cloneExpr(a))
		}
		return c
	default:
		return e
	}
}

func substFunc(fn *ast.FuncDecl, sub map[string]ast.TypeExpr) {
	for i := range fn.Params {
		fn.Params[i].Type = substType(fn.Params[i].Type, sub)
	}
	if fn.Receiver != nil {
		fn.Receiver.Type = substType(fn.Receiver.Type, sub)
	}
	fn.Result = substType(fn.Result, sub)
	substBlock(fn.Body, sub)
}

func substType(t ast.TypeExpr, sub map[string]ast.TypeExpr) ast.TypeExpr {
	if t == nil {
		return nil
	}
	switch t := t.(type) {
	case *ast.NamedType:
		if r, ok := sub[t.Name]; ok {
			return cloneType(r)
		}
		return t
	case *ast.SliceType:
		t.Elem = substType(t.Elem, sub)
		return t
	case *ast.FuncTypeExpr:
		for i := range t.Params {
			t.Params[i] = substType(t.Params[i], sub)
		}
		t.Result = substType(t.Result, sub)
		return t
	default:
		return t
	}
}

func substBlock(b *ast.Block, sub map[string]ast.TypeExpr) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		substStmt(s, sub)
	}
}

func substStmt(s ast.Stmt, sub map[string]ast.TypeExpr) {
	switch s := s.(type) {
	case *ast.Block:
		substBlock(s, sub)
	case *ast.LetStmt:
		s.Type = substType(s.Type, sub)
		substExpr(s.Value, sub)
	case *ast.AssignStmt:
		substExpr(s.Target, sub)
		substExpr(s.Value, sub)
	case *ast.IfStmt:
		substExpr(s.Cond, sub)
		substBlock(s.Then, sub)
		if s.Else != nil {
			substStmt(s.Else, sub)
		}
	case *ast.WhileStmt:
		substExpr(s.Cond, sub)
		substBlock(s.Body, sub)
	case *ast.ForStmt:
		substExpr(s.Lo, sub)
		substExpr(s.Hi, sub)
		substBlock(s.Body, sub)
	case *ast.ReturnStmt:
		substExpr(s.Value, sub)
	case *ast.ExprStmt:
		substExpr(s.X, sub)
	case *ast.DeferStmt:
		substStmt(s.Body, sub)
	case *ast.MatchStmt:
		substExpr(s.Scrut, sub)
		for i := range s.Arms {
			substBlock(s.Arms[i].Body, sub)
		}
	}
}

func substExpr(e ast.Expr, sub map[string]ast.TypeExpr) {
	if e == nil {
		return
	}
	switch e := e.(type) {
	case *ast.Unary:
		substExpr(e.X, sub)
	case *ast.Binary:
		substExpr(e.L, sub)
		substExpr(e.R, sub)
	case *ast.Call:
		substExpr(e.Callee, sub)
		for _, a := range e.Args {
			substExpr(a, sub)
		}
		for i := range e.TypeArgs {
			e.TypeArgs[i] = substType(e.TypeArgs[i], sub)
		}
	case *ast.Index:
		substExpr(e.X, sub)
		substExpr(e.I, sub)
	case *ast.FieldExpr:
		substExpr(e.X, sub)
	case *ast.Cast:
		substExpr(e.X, sub)
		e.Type = substType(e.Type, sub)
	case *ast.MakeExpr:
		e.Elem = substType(e.Elem, sub)
		substExpr(e.Len, sub)
	case *ast.StructLit:
		for i := range e.Fields {
			substExpr(e.Fields[i].Value, sub)
		}
	case *ast.BitSlice:
		substExpr(e.X, sub)
		substExpr(e.Hi, sub)
		substExpr(e.Lo, sub)
	case *ast.TupleLit:
		for _, el := range e.Elems {
			substExpr(el, sub)
		}
	case *ast.Lambda:
		for i := range e.Params {
			e.Params[i].Type = substType(e.Params[i].Type, sub)
		}
		e.Result = substType(e.Result, sub)
		substBlock(e.Body, sub)
	case *ast.MethodCall:
		substExpr(e.Recv, sub)
		for _, a := range e.Args {
			substExpr(a, sub)
		}
	}
}
