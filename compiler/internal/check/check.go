// Package check type-checks FTL and decides which arrays can live on the stack.
package check

import (
	"fmt"

	"github.com/0thernes/ftl/internal/ast"
)

// Type is a resolved FTL type.
type Type interface {
	String() string
	isType()
}

type kind int

const (
	kindInt kind = iota
	kindI32
	kindBool
	kindStr
	kindVoid
	kindUntyped
)

// Basic is int, i32, bool, str, void, or an untyped integer.
type Basic struct{ K kind }

func (b Basic) isType() {}
func (b Basic) String() string {
	switch b.K {
	case kindInt:
		return "int"
	case kindI32:
		return "i32"
	case kindBool:
		return "bool"
	case kindStr:
		return "str"
	case kindVoid:
		return "void"
	case kindUntyped:
		return "untyped int"
	default:
		return "type"
	}
}

// Slice is a dynamically sized array.
type Slice struct{ Elem Type }

func (s Slice) isType()        {}
func (s Slice) String() string { return "[" + s.Elem.String() + "]" }

// Struct is a value type.
type Struct struct {
	Name   string
	Fields []Field
}

// Field is one struct field.
type Field struct {
	Name string
	Type Type
}

func (s Struct) isType()        {}
func (s Struct) String() string { return s.Name }

var (
	tInt     = Basic{kindInt}
	tI32     = Basic{kindI32}
	tBool    = Basic{kindBool}
	tStr     = Basic{kindStr}
	tVoid    = Basic{kindVoid}
	tUntyped = Basic{kindUntyped}
)

// Typed is the type of an expression, plus a constant value when it is untyped.
type Typed struct {
	T     Type
	Const *int64
}

// Info is the type checker's output, consumed by code generation.
type Info struct {
	Exprs   map[ast.Expr]Typed
	Lets    map[*ast.LetStmt]Type
	Stack   map[*ast.MakeExpr]bool
	Structs map[string]Struct
	Params  map[*ast.FuncDecl][]Type
	Results map[*ast.FuncDecl]Type
	Main    *ast.FuncDecl
}

type checkErr struct{ msg string }

func (e checkErr) Error() string { return e.msg }

type symbol struct {
	typ Type
	mut bool
}

type scope struct {
	parent *scope
	syms   map[string]*symbol
}

func (s *scope) lookup(name string) *symbol {
	for s != nil {
		if sym, ok := s.syms[name]; ok {
			return sym
		}
		s = s.parent
	}
	return nil
}

type sig struct {
	params []Type
	result Type
	decl   *ast.FuncDecl
}

// Check type-checks f.
func Check(f *ast.File) (*Info, error) {
	c := &checker{
		info: &Info{
			Exprs:   map[ast.Expr]Typed{},
			Lets:    map[*ast.LetStmt]Type{},
			Stack:   map[*ast.MakeExpr]bool{},
			Structs: map[string]Struct{},
			Params:  map[*ast.FuncDecl][]Type{},
			Results: map[*ast.FuncDecl]Type{},
		},
		structs: map[string]*Struct{},
		funcs:   map[string]*sig{},
	}
	var err error
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(checkErr); ok {
				err = e
				return
			}
			panic(r)
		}
	}()
	c.collect(f)
	for _, fn := range f.Funcs {
		c.checkFunc(fn)
		c.escape(fn)
	}
	if err != nil {
		return nil, err
	}
	return c.info, nil
}

type checker struct {
	info    *Info
	structs map[string]*Struct
	funcs   map[string]*sig
	scope   *scope
	fn      *ast.FuncDecl
	letInit bool
}

func (c *checker) err(p ast.Pos, msg string) {
	panic(checkErr{fmt.Sprintf("%d:%d: %s", p.Line, p.Col, msg)})
}

func (c *checker) push() { c.scope = &scope{parent: c.scope, syms: map[string]*symbol{}} }
func (c *checker) pop()  { c.scope = c.scope.parent }

func (c *checker) define(p ast.Pos, name string, typ Type, mut bool) {
	if c.scope.lookup(name) != nil {
		c.err(p, fmt.Sprintf("%s is already defined", name))
	}
	if _, ok := builtins[name]; ok {
		c.err(p, fmt.Sprintf("%s is a builtin", name))
	}
	c.scope.syms[name] = &symbol{typ: typ, mut: mut}
}

func (c *checker) collect(f *ast.File) {
	for _, s := range f.Structs {
		if _, ok := c.structs[s.Name]; ok {
			c.err(s.P, fmt.Sprintf("struct %s redefined", s.Name))
		}
		c.structs[s.Name] = &Struct{Name: s.Name}
	}
	for _, s := range f.Structs {
		st := c.structs[s.Name]
		seen := map[string]bool{}
		for _, field := range s.Fields {
			if seen[field.Name] {
				c.err(field.P, fmt.Sprintf("duplicate field %s", field.Name))
			}
			seen[field.Name] = true
			st.Fields = append(st.Fields, Field{Name: field.Name, Type: c.resolve(field.Type)})
		}
		c.info.Structs[s.Name] = *st
	}
	for _, fn := range f.Funcs {
		if _, ok := c.funcs[fn.Name]; ok {
			c.err(fn.P, fmt.Sprintf("function %s redefined", fn.Name))
		}
		if _, ok := builtins[fn.Name]; ok {
			c.err(fn.P, fmt.Sprintf("%s is a builtin", fn.Name))
		}
		sg := &sig{decl: fn, result: tVoid}
		seen := map[string]bool{}
		for _, p := range fn.Params {
			if seen[p.Name] {
				c.err(p.P, fmt.Sprintf("duplicate parameter %s", p.Name))
			}
			seen[p.Name] = true
			sg.params = append(sg.params, c.resolve(p.Type))
		}
		if fn.Result != nil {
			sg.result = c.resolve(fn.Result)
			if isVoid(sg.result) {
				c.err(fn.P, "function result cannot be void; omit the result type")
			}
		}
		c.funcs[fn.Name] = sg
		c.info.Params[fn] = sg.params
		c.info.Results[fn] = sg.result
		if fn.Name == "main" {
			c.info.Main = fn
		}
	}
	if c.info.Main == nil {
		c.err(ast.Pos{Line: 1, Col: 1}, "program needs fn main")
	}
	main := c.funcs["main"]
	if len(main.params) != 0 {
		c.err(main.decl.P, "main takes no parameters; use args()")
	}
	if !isVoid(main.result) && !isInt(main.result) {
		c.err(main.decl.P, "main must return int or nothing")
	}
}

func (c *checker) resolve(t ast.TypeExpr) Type {
	switch t := t.(type) {
	case *ast.NamedType:
		switch t.Name {
		case "int":
			return tInt
		case "i32":
			return tI32
		case "bool":
			return tBool
		case "str":
			return tStr
		default:
			st, ok := c.structs[t.Name]
			if !ok {
				c.err(t.P, fmt.Sprintf("unknown type %s", t.Name))
			}
			return *st
		}
	case *ast.SliceType:
		return Slice{Elem: c.resolve(t.Elem)}
	default:
		c.err(t.At(), "invalid type")
		return tVoid
	}
}

func (c *checker) checkFunc(fn *ast.FuncDecl) {
	c.fn = fn
	c.push()
	sg := c.funcs[fn.Name]
	for i, p := range fn.Params {
		c.define(p.P, p.Name, sg.params[i], false)
	}
	c.checkBlock(fn.Body)
	c.pop()
}

func (c *checker) checkBlock(b *ast.Block) {
	c.push()
	for _, s := range b.Stmts {
		c.checkStmt(s)
	}
	c.pop()
}

func (c *checker) checkStmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.Block:
		c.checkBlock(s)
	case *ast.LetStmt:
		c.letInit = true
		tv := c.expr(s.Value)
		c.letInit = false
		typ := tv.T
		if s.Type != nil {
			typ = c.adapt(s.Value.At(), tv, c.resolve(s.Type))
		} else if isUntyped(typ) {
			typ = tInt
			c.note(s.Value, tInt, tv.Const)
		}
		if isVoid(typ) {
			c.err(s.P, "cannot bind a void value")
		}
		c.define(s.P, s.Name, typ, s.Mut)
		c.info.Lets[s] = typ
	case *ast.AssignStmt:
		c.assign(s)
	case *ast.IfStmt:
		ct := c.expr(s.Cond)
		if !isBool(ct.T) {
			c.err(s.Cond.At(), "condition must be bool")
		}
		c.checkBlock(s.Then)
		if s.Else != nil {
			c.checkStmt(s.Else)
		}
	case *ast.WhileStmt:
		ct := c.expr(s.Cond)
		if !isBool(ct.T) {
			c.err(s.Cond.At(), "condition must be bool")
		}
		c.checkBlock(s.Body)
	case *ast.ForStmt:
		lo := c.expr(s.Lo)
		hi := c.expr(s.Hi)
		if _, ok := c.adaptOK(lo, tInt); !ok {
			c.err(s.Lo.At(), "loop start must be int")
		} else {
			c.note(s.Lo, tInt, lo.Const)
		}
		if _, ok := c.adaptOK(hi, tInt); !ok {
			c.err(s.Hi.At(), "loop end must be int")
		} else {
			c.note(s.Hi, tInt, hi.Const)
		}
		c.push()
		c.define(s.P, s.Name, tInt, false)
		c.checkBlock(s.Body)
		c.pop()
	case *ast.ReturnStmt:
		want := c.funcs[c.fn.Name].result
		if s.Value == nil {
			if !isVoid(want) {
				c.err(s.P, "missing return value")
			}
			return
		}
		if isVoid(want) {
			c.err(s.P, "void function cannot return a value")
		}
		got := c.expr(s.Value)
		c.adapt(s.Value.At(), got, want)
		c.note(s.Value, want, got.Const)
	case *ast.ExprStmt:
		c.expr(s.X)
	default:
		c.err(s.At(), "unknown statement")
	}
}

func (c *checker) assign(s *ast.AssignStmt) {
	switch t := s.Target.(type) {
	case *ast.Ident:
		sym := c.scope.lookup(t.Name)
		if sym == nil {
			c.err(t.P, fmt.Sprintf("undefined %s", t.Name))
		}
		if !sym.mut {
			c.err(t.P, fmt.Sprintf("cannot assign to %s", t.Name))
		}
		got := c.expr(s.Value)
		c.adapt(s.Value.At(), got, sym.typ)
		c.note(s.Value, sym.typ, got.Const)
	case *ast.Index:
		base := c.expr(t.X)
		idx := c.expr(t.I)
		if _, ok := c.adaptOK(idx, tInt); !ok {
			c.err(t.I.At(), "index must be int")
		}
		var elem Type
		switch bt := base.T.(type) {
		case Slice:
			elem = bt.Elem
		default:
			c.err(t.X.At(), "cannot index this value for assignment")
		}
		got := c.expr(s.Value)
		c.adapt(s.Value.At(), got, elem)
		c.note(s.Value, elem, got.Const)
	case *ast.FieldExpr:
		ft, root := c.fieldType(t)
		sym := c.scope.lookup(root)
		if sym == nil || !sym.mut {
			c.err(t.P, "cannot assign to a field of an immutable value")
		}
		got := c.expr(s.Value)
		c.adapt(s.Value.At(), got, ft)
		c.note(s.Value, ft, got.Const)
	default:
		c.err(s.P, "invalid assignment target")
	}
}

func (c *checker) fieldType(f *ast.FieldExpr) (Type, string) {
	base := c.expr(f.X)
	st, ok := base.T.(Struct)
	if !ok {
		c.err(f.P, "field access on a non-struct")
	}
	for _, field := range st.Fields {
		if field.Name == f.Name {
			root := rootName(f.X)
			return field.Type, root
		}
	}
	c.err(f.P, fmt.Sprintf("no field %s on %s", f.Name, st.Name))
	return tVoid, ""
}

func rootName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.FieldExpr:
		return rootName(e.X)
	default:
		return ""
	}
}

func (c *checker) expr(e ast.Expr) Typed {
	switch e := e.(type) {
	case *ast.Ident:
		sym := c.scope.lookup(e.Name)
		if sym == nil {
			c.err(e.P, fmt.Sprintf("undefined %s", e.Name))
		}
		return c.put(e, sym.typ, nil)
	case *ast.IntLit:
		return c.put(e, tUntyped, &e.Val)
	case *ast.StrLit:
		return c.put(e, tStr, nil)
	case *ast.BoolLit:
		return c.put(e, tBool, nil)
	case *ast.Unary:
		x := c.expr(e.X)
		if e.Op == "!" {
			if !isBool(x.T) {
				c.err(e.P, "! expects bool")
			}
			return c.put(e, tBool, nil)
		}
		if !isNumeric(x.T) {
			c.err(e.P, "unary minus expects a number")
		}
		var cst *int64
		if x.Const != nil {
			v := -*x.Const
			cst = &v
		}
		return c.put(e, x.T, cst)
	case *ast.Binary:
		return c.binary(e)
	case *ast.Call:
		return c.call(e)
	case *ast.Index:
		base := c.expr(e.X)
		idx := c.expr(e.I)
		if _, ok := c.adaptOK(idx, tInt); !ok {
			c.err(e.I.At(), "index must be int")
		}
		switch bt := base.T.(type) {
		case Basic:
			if bt.K == kindStr {
				return c.put(e, tI32, nil)
			}
		case Slice:
			return c.put(e, bt.Elem, nil)
		}
		c.err(e.X.At(), "cannot index this value")
	case *ast.FieldExpr:
		ft, _ := c.fieldType(e)
		return c.put(e, ft, nil)
	case *ast.Cast:
		x := c.expr(e.X)
		to := c.resolve(e.Type)
		if !canCast(x.T, to) {
			c.err(e.P, fmt.Sprintf("cannot cast %s to %s", x.T, to))
		}
		return c.put(e, to, nil)
	case *ast.MakeExpr:
		if !c.letInit {
			c.err(e.P, "make must initialize a variable")
		}
		elem := c.resolve(e.Elem)
		if isVoid(elem) {
			c.err(e.P, "cannot make an array of void")
		}
		n := c.expr(e.Len)
		if _, ok := c.adaptOK(n, tInt); !ok {
			c.err(e.Len.At(), "array length must be int")
		}
		return c.put(e, Slice{Elem: elem}, nil)
	case *ast.StructLit:
		st, ok := c.structs[e.Name]
		if !ok {
			c.err(e.P, fmt.Sprintf("unknown struct %s", e.Name))
		}
		if len(e.Fields) != len(st.Fields) {
			c.err(e.P, fmt.Sprintf("%s expects %d fields", st.Name, len(st.Fields)))
		}
		seen := map[string]bool{}
		for _, f := range e.Fields {
			if seen[f.Name] {
				c.err(e.P, fmt.Sprintf("duplicate field %s", f.Name))
			}
			seen[f.Name] = true
			var want Type
			found := false
			for _, sf := range st.Fields {
				if sf.Name == f.Name {
					want = sf.Type
					found = true
					break
				}
			}
			if !found {
				c.err(e.P, fmt.Sprintf("unknown field %s", f.Name))
			}
			got := c.expr(f.Value)
			c.adapt(f.Value.At(), got, want)
		}
		return c.put(e, *st, nil)
	default:
		c.err(e.At(), "unknown expression")
	}
	return Typed{}
}

func (c *checker) binary(e *ast.Binary) Typed {
	l := c.expr(e.L)
	r := c.expr(e.R)
	switch e.Op {
	case "&&", "||":
		if !isBool(l.T) || !isBool(r.T) {
			c.err(e.P, e.Op+" expects bool")
		}
		return c.put(e, tBool, nil)
	case "==", "!=":
		lt, rt, ok := c.unifyPair(l, r)
		if !ok || isVoid(lt) || !(same(lt, rt) && (isNumeric(lt) || isBool(lt))) {
			c.err(e.P, fmt.Sprintf("cannot compare %s and %s", l.T, r.T))
		}
		c.note(e.L, lt, l.Const)
		c.note(e.R, rt, r.Const)
		return c.put(e, tBool, nil)
	case "<", "<=", ">", ">=":
		lt, rt, ok := c.unifyPair(l, r)
		if !ok || !isNumeric(lt) || !same(lt, rt) {
			c.err(e.P, fmt.Sprintf("cannot compare %s and %s", l.T, r.T))
		}
		c.note(e.L, lt, l.Const)
		c.note(e.R, rt, r.Const)
		return c.put(e, tBool, nil)
	case "+", "-", "*", "/", "%":
		lt, rt, ok := c.unifyPair(l, r)
		if !ok || !isNumeric(lt) || !same(lt, rt) {
			c.err(e.P, fmt.Sprintf("%s does not apply to %s and %s", e.Op, l.T, r.T))
		}
		c.note(e.L, lt, l.Const)
		c.note(e.R, rt, r.Const)
		return c.put(e, lt, nil)
	default:
		c.err(e.P, "unknown operator "+e.Op)
		return Typed{}
	}
}

func (c *checker) call(e *ast.Call) Typed {
	if _, ok := builtins[e.Func]; ok {
		return c.builtin(e)
	}
	sg, ok := c.funcs[e.Func]
	if !ok {
		c.err(e.P, fmt.Sprintf("undefined function %s", e.Func))
	}
	if len(e.Args) != len(sg.params) {
		c.err(e.P, fmt.Sprintf("%s expects %d arguments", e.Func, len(sg.params)))
	}
	for i, arg := range e.Args {
		got := c.expr(arg)
		c.adapt(arg.At(), got, sg.params[i])
		c.note(arg, sg.params[i], got.Const)
	}
	return c.put(e, sg.result, nil)
}

func (c *checker) builtin(e *ast.Call) Typed {
	switch e.Func {
	case "len":
		if len(e.Args) != 1 {
			c.err(e.P, "len expects 1 argument")
		}
		t := c.expr(e.Args[0])
		if !isStr(t.T) && !isSlice(t.T) {
			c.err(e.Args[0].At(), "len expects a string or an array")
		}
		return c.put(e, tInt, nil)
	case "clock_ns", "args":
		if len(e.Args) != 0 {
			c.err(e.P, e.Func+" expects no arguments")
		}
		if e.Func == "args" {
			return c.put(e, Slice{Elem: tStr}, nil)
		}
		return c.put(e, tInt, nil)
	case "read_file":
		c.wantArgs(e, tStr)
		return c.put(e, tStr, nil)
	case "split_lines":
		c.wantArgs(e, tStr)
		return c.put(e, Slice{Elem: tStr}, nil)
	case "parse_int":
		c.wantArgs(e, tStr)
		return c.put(e, tInt, nil)
	case "keep":
		c.wantArgs(e, tInt)
		return c.put(e, tInt, nil)
	case "println", "print":
		if len(e.Args) != 1 {
			c.err(e.P, e.Func+" expects 1 argument")
		}
		t := c.expr(e.Args[0])
		if isUntyped(t.T) {
			c.note(e.Args[0], tInt, t.Const)
			t.T = tInt
		}
		if !isInt(t.T) && !isI32(t.T) && !isBool(t.T) && !isStr(t.T) {
			c.err(e.Args[0].At(), e.Func+" cannot print this type")
		}
		return c.put(e, tVoid, nil)
	case "report":
		if len(e.Args) != 3 {
			c.err(e.P, "report expects 3 arguments")
		}
		a0 := c.expr(e.Args[0])
		sl, ok := a0.T.(Slice)
		if !ok || !isInt(sl.Elem) {
			c.err(e.Args[0].At(), "report expects [int] samples")
		}
		a1 := c.expr(e.Args[1])
		a2 := c.expr(e.Args[2])
		if _, ok := c.adaptOK(a1, tInt); !ok {
			c.err(e.Args[1].At(), "report count must be int")
		}
		if _, ok := c.adaptOK(a2, tInt); !ok {
			c.err(e.Args[2].At(), "report checksum must be int")
		}
		return c.put(e, tVoid, nil)
	default:
		c.err(e.P, "unknown builtin")
		return Typed{}
	}
}

func (c *checker) wantArgs(e *ast.Call, types ...Type) {
	if len(e.Args) != len(types) {
		c.err(e.P, fmt.Sprintf("%s expects %d arguments", e.Func, len(types)))
	}
	for i, arg := range e.Args {
		got := c.expr(arg)
		c.adapt(arg.At(), got, types[i])
	}
}

func (c *checker) put(e ast.Expr, t Type, cst *int64) Typed {
	tv := Typed{T: t, Const: cst}
	c.info.Exprs[e] = tv
	return tv
}

func (c *checker) note(e ast.Expr, t Type, cst *int64) {
	cur, ok := c.info.Exprs[e]
	if !ok {
		return
	}
	if isUntyped(cur.T) && !isUntyped(t) {
		c.info.Exprs[e] = Typed{T: t, Const: cst}
	}
}

func (c *checker) adapt(p ast.Pos, got Typed, want Type) Type {
	t, ok := c.adaptOK(got, want)
	if !ok {
		c.err(p, fmt.Sprintf("expected %s, found %s", want, got.T))
	}
	return t
}

func (c *checker) adaptOK(got Typed, want Type) (Type, bool) {
	if isUntyped(got.T) {
		if isInt(want) {
			return want, true
		}
		if isI32(want) {
			if got.Const != nil && (*got.Const < -2147483648 || *got.Const > 2147483647) {
				return nil, false
			}
			return want, true
		}
		return nil, false
	}
	if same(got.T, want) {
		return want, true
	}
	return nil, false
}

func (c *checker) unifyPair(l, r Typed) (Type, Type, bool) {
	if isUntyped(l.T) && isUntyped(r.T) {
		return tInt, tInt, true
	}
	if isUntyped(l.T) {
		t, ok := c.adaptOK(l, r.T)
		return t, r.T, ok
	}
	if isUntyped(r.T) {
		t, ok := c.adaptOK(r, l.T)
		return l.T, t, ok
	}
	if same(l.T, r.T) {
		return l.T, r.T, true
	}
	return nil, nil, false
}

func same(a, b Type) bool {
	switch a := a.(type) {
	case Basic:
		bb, ok := b.(Basic)
		return ok && a.K == bb.K
	case Slice:
		bs, ok := b.(Slice)
		return ok && same(a.Elem, bs.Elem)
	case Struct:
		bs, ok := b.(Struct)
		return ok && a.Name == bs.Name
	default:
		return false
	}
}

func isUntyped(t Type) bool { b, ok := t.(Basic); return ok && b.K == kindUntyped }
func isInt(t Type) bool     { b, ok := t.(Basic); return ok && b.K == kindInt }
func isI32(t Type) bool     { b, ok := t.(Basic); return ok && b.K == kindI32 }
func isBool(t Type) bool    { b, ok := t.(Basic); return ok && b.K == kindBool }
func isStr(t Type) bool     { b, ok := t.(Basic); return ok && b.K == kindStr }
func isVoid(t Type) bool    { b, ok := t.(Basic); return ok && b.K == kindVoid }
func isNumeric(t Type) bool { return isInt(t) || isI32(t) || isUntyped(t) }
func isSlice(t Type) bool   { _, ok := t.(Slice); return ok }

func canCast(from, to Type) bool {
	if same(from, to) {
		return true
	}
	return (isInt(from) && isI32(to)) || (isI32(from) && isInt(to)) || (isUntyped(from) && (isInt(to) || isI32(to)))
}

var builtins = map[string]bool{
	"len": true, "clock_ns": true, "args": true, "read_file": true,
	"split_lines": true, "parse_int": true, "keep": true, "println": true,
	"print": true, "report": true,
}

// escape marks non-escaping array literals as stack allocations.
func (c *checker) escape(fn *ast.FuncDecl) {
	points := map[string]map[*ast.MakeExpr]bool{}
	for i := 0; i < 64; i++ {
		if !c.flow(fn.Body, points) {
			break
		}
	}
	escaping := map[string]bool{}
	escapedMake := map[*ast.MakeExpr]bool{}
	c.markEsc(fn.Body, escaping, escapedMake)
	for name := range escaping {
		for m := range points[name] {
			escapedMake[m] = true
		}
	}
	makeLoop := map[*ast.MakeExpr]int{}
	declLoop := map[string]int{}
	c.depths(fn.Body, 0, makeLoop, declLoop)
	direct := map[*ast.MakeExpr]string{}
	c.directMakes(fn.Body, direct)
	for m := range direct {
		if escapedMake[m] {
			continue
		}
		md := makeLoop[m]
		outside := false
		for n, set := range points {
			if !set[m] {
				continue
			}
			if declLoop[n] < md {
				outside = true
				break
			}
		}
		if !outside {
			c.info.Stack[m] = true
		}
	}
}

func (c *checker) flow(b *ast.Block, points map[string]map[*ast.MakeExpr]bool) bool {
	changed := false
	var walk func(stmts []ast.Stmt)
	walk = func(stmts []ast.Stmt) {
		for _, s := range stmts {
			switch s := s.(type) {
			case *ast.Block:
				walk(s.Stmts)
			case *ast.LetStmt:
				if add := c.makesOf(s.Value, points); len(add) > 0 {
					if unionMakes(points, s.Name, add) {
						changed = true
					}
				}
			case *ast.AssignStmt:
				if id, ok := s.Target.(*ast.Ident); ok {
					if add := c.makesOf(s.Value, points); len(add) > 0 {
						if unionMakes(points, id.Name, add) {
							changed = true
						}
					}
				}
			case *ast.IfStmt:
				walk(s.Then.Stmts)
				if s.Else != nil {
					walk([]ast.Stmt{s.Else})
				}
			case *ast.WhileStmt:
				walk(s.Body.Stmts)
			case *ast.ForStmt:
				walk(s.Body.Stmts)
			}
		}
	}
	walk(b.Stmts)
	return changed
}

func (c *checker) makesOf(e ast.Expr, points map[string]map[*ast.MakeExpr]bool) map[*ast.MakeExpr]bool {
	switch e := e.(type) {
	case *ast.MakeExpr:
		return map[*ast.MakeExpr]bool{e: true}
	case *ast.Ident:
		return copyMakes(points[e.Name])
	default:
		return nil
	}
}

func copyMakes(in map[*ast.MakeExpr]bool) map[*ast.MakeExpr]bool {
	if len(in) == 0 {
		return nil
	}
	out := map[*ast.MakeExpr]bool{}
	for k := range in {
		out[k] = true
	}
	return out
}

func unionMakes(points map[string]map[*ast.MakeExpr]bool, name string, add map[*ast.MakeExpr]bool) bool {
	cur := points[name]
	if cur == nil {
		cur = map[*ast.MakeExpr]bool{}
		points[name] = cur
	}
	changed := false
	for m := range add {
		if !cur[m] {
			cur[m] = true
			changed = true
		}
	}
	return changed
}

func (c *checker) markEsc(b *ast.Block, names map[string]bool, makes map[*ast.MakeExpr]bool) {
	var walk func(stmts []ast.Stmt)
	walk = func(stmts []ast.Stmt) {
		for _, s := range stmts {
			switch s := s.(type) {
			case *ast.Block:
				walk(s.Stmts)
			case *ast.IfStmt:
				walk(s.Then.Stmts)
				if s.Else != nil {
					walk([]ast.Stmt{s.Else})
				}
			case *ast.WhileStmt:
				walk(s.Body.Stmts)
			case *ast.ForStmt:
				walk(s.Body.Stmts)
			case *ast.ReturnStmt:
				if s.Value != nil {
					for _, n := range aliasNames(s.Value) {
						names[n] = true
					}
				}
			case *ast.ExprStmt:
				c.escCall(s.X, names, makes)
			case *ast.LetStmt:
				c.escCall(s.Value, names, makes)
			case *ast.AssignStmt:
				if _, ok := s.Target.(*ast.Ident); !ok {
					if m, ok := s.Value.(*ast.MakeExpr); ok {
						makes[m] = true
					}
					for _, n := range aliasNames(s.Value) {
						names[n] = true
					}
				}
				c.escCall(s.Value, names, makes)
			}
		}
	}
	walk(b.Stmts)
}

func (c *checker) escCall(e ast.Expr, names map[string]bool, makes map[*ast.MakeExpr]bool) {
	call, ok := e.(*ast.Call)
	if !ok {
		return
	}
	if builtins[call.Func] {
		return
	}
	for _, arg := range call.Args {
		if m, ok := arg.(*ast.MakeExpr); ok {
			makes[m] = true
		}
		for _, n := range aliasNames(arg) {
			names[n] = true
		}
	}
}

// aliasNames reports locals whose storage is retained by the expression result.
// Indexing copies an element, so the array itself is not retained.
func aliasNames(e ast.Expr) []string {
	switch e := e.(type) {
	case *ast.Ident:
		return []string{e.Name}
	case *ast.FieldExpr:
		return aliasNames(e.X)
	default:
		return nil
	}
}

func (c *checker) depths(b *ast.Block, depth int, makeLoop map[*ast.MakeExpr]int, declLoop map[string]int) {
	for _, s := range b.Stmts {
		switch s := s.(type) {
		case *ast.Block:
			c.depths(s, depth, makeLoop, declLoop)
		case *ast.LetStmt:
			declLoop[s.Name] = depth
			if m, ok := s.Value.(*ast.MakeExpr); ok {
				makeLoop[m] = depth
			}
		case *ast.IfStmt:
			c.depths(s.Then, depth, makeLoop, declLoop)
			if blk, ok := s.Else.(*ast.Block); ok {
				c.depths(blk, depth, makeLoop, declLoop)
			} else if iff, ok := s.Else.(*ast.IfStmt); ok {
				c.depths(&ast.Block{Stmts: []ast.Stmt{iff}}, depth, makeLoop, declLoop)
			}
		case *ast.WhileStmt:
			c.depths(s.Body, depth+1, makeLoop, declLoop)
		case *ast.ForStmt:
			declLoop[s.Name] = depth + 1
			c.depths(s.Body, depth+1, makeLoop, declLoop)
		}
	}
}

func (c *checker) directMakes(b *ast.Block, direct map[*ast.MakeExpr]string) {
	var walk func(stmts []ast.Stmt)
	walk = func(stmts []ast.Stmt) {
		for _, s := range stmts {
			switch s := s.(type) {
			case *ast.Block:
				walk(s.Stmts)
			case *ast.LetStmt:
				if m, ok := s.Value.(*ast.MakeExpr); ok {
					direct[m] = s.Name
				}
			case *ast.IfStmt:
				walk(s.Then.Stmts)
				if s.Else != nil {
					walk([]ast.Stmt{s.Else})
				}
			case *ast.WhileStmt:
				walk(s.Body.Stmts)
			case *ast.ForStmt:
				walk(s.Body.Stmts)
			}
		}
	}
	walk(b.Stmts)
}
