// Package check type-checks FTL and decides which arrays can live on the stack.
package check

import (
	"fmt"
	"strings"

	"github.com/0thernes/ftl/internal/ast"
)

// Type is a resolved FTL type.
type Type interface {
	String() string
	isType()
}

type kind int

const (
	kindInt kind = iota // i64, also spelled int
	kindI8
	kindI16
	kindI32
	kindU8
	kindU16
	kindU32
	kindU64
	kindF32
	kindF64
	kindBool
	kindStr
	kindRaw
	kindVec4
	kindTrit
	kindPosit
	kindQ16
	kindGenome
	kindVoid
	kindUntyped
	kindUntypedFloat
)

// Basic is int, i32, bool, str, void, or an untyped integer.
type Basic struct{ K kind }

func (b Basic) isType() {}
func (b Basic) String() string {
	switch b.K {
	case kindInt:
		return "int"
	case kindI8:
		return "i8"
	case kindI16:
		return "i16"
	case kindI32:
		return "i32"
	case kindU8:
		return "u8"
	case kindU16:
		return "u16"
	case kindU32:
		return "u32"
	case kindU64:
		return "u64"
	case kindF32:
		return "f32"
	case kindF64:
		return "f64"
	case kindBool:
		return "bool"
	case kindStr:
		return "str"
	case kindRaw:
		return "rawptr"
	case kindVec4:
		return "vec4i32"
	case kindTrit:
		return "trit"
	case kindPosit:
		return "posit16"
	case kindQ16:
		return "q16"
	case kindGenome:
		return "genome"
	case kindVoid:
		return "void"
	case kindUntyped:
		return "untyped int"
	case kindUntypedFloat:
		return "untyped float"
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
	tI8      = Basic{kindI8}
	tI16     = Basic{kindI16}
	tI32     = Basic{kindI32}
	tU8      = Basic{kindU8}
	tU16     = Basic{kindU16}
	tU32     = Basic{kindU32}
	tU64     = Basic{kindU64}
	tF32     = Basic{kindF32}
	tF64     = Basic{kindF64}
	tBool    = Basic{kindBool}
	tStr     = Basic{kindStr}
	tRaw     = Basic{kindRaw}
	tVec4    = Basic{kindVec4}
	tTrit    = Basic{kindTrit}
	tPosit   = Basic{kindPosit}
	tQ16     = Basic{kindQ16}
	tGenome  = Basic{kindGenome}
	tVoid    = Basic{kindVoid}
	tUntyped = Basic{kindUntyped}
	tUFloat  = Basic{kindUntypedFloat}
)

func namedBasic(name string) (Basic, bool) {
	switch name {
	case "int", "i64":
		return tInt, true
	case "i8":
		return tI8, true
	case "i16":
		return tI16, true
	case "i32":
		return tI32, true
	case "u8", "byte":
		return tU8, true
	case "u16":
		return tU16, true
	case "u32":
		return tU32, true
	case "u64":
		return tU64, true
	case "f32":
		return tF32, true
	case "f64":
		return tF64, true
	case "bool":
		return tBool, true
	case "str":
		return tStr, true
	case "rawptr":
		return tRaw, true
	case "vec4i32":
		return tVec4, true
	case "trit":
		return tTrit, true
	case "posit16":
		return tPosit, true
	case "q16":
		return tQ16, true
	case "genome":
		return tGenome, true
	default:
		return Basic{}, false
	}
}

// Tuple is an anonymous product.
type Tuple struct{ Elems []Type }

func (t Tuple) isType() {}
func (t Tuple) String() string {
	s := "("
	for i, e := range t.Elems {
		if i > 0 {
			s += ", "
		}
		s += e.String()
	}
	return s + ")"
}

// FuncT is a function value.
type FuncT struct {
	Params []Type
	Result Type
}

func (f FuncT) isType() {}
func (f FuncT) String() string {
	s := "fn("
	for i, p := range f.Params {
		if i > 0 {
			s += ", "
		}
		s += p.String()
	}
	s += ")"
	if f.Result != nil && !isVoid(f.Result) {
		s += " -> " + f.Result.String()
	}
	return s
}

// Closure is a function value that captured locals by copy.
type Closure struct{ Fn FuncT }

func (c Closure) isType()        {}
func (c Closure) String() string { return c.Fn.String() }

// Capture is one local copied into a closure environment.
type Capture struct {
	Name string
	Type Type
}

// Typed is the type of an expression, plus a constant value when it is untyped.
type Typed struct {
	T     Type
	Const *int64
}

// Info is the type checker's output, consumed by code generation.
type Info struct {
	Exprs       map[ast.Expr]Typed
	Lets        map[*ast.LetStmt]Type
	Stack       map[*ast.MakeExpr]bool
	Structs     map[string]Struct
	EnumPayload map[string]Type
	Params      map[*ast.FuncDecl][]Type
	Results     map[*ast.FuncDecl]Type
	Captures    map[string][]Capture
	Main        *ast.FuncDecl
}

type checkErr struct{ msg string }

func (e checkErr) Error() string { return e.msg }

type symbol struct {
	typ   Type
	mut   bool
	owner *ast.FuncDecl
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
func Check(f *ast.File) (info *Info, err error) {
	c := &checker{
		info: &Info{
			Exprs:       map[ast.Expr]Typed{},
			Lets:        map[*ast.LetStmt]Type{},
			Stack:       map[*ast.MakeExpr]bool{},
			Structs:     map[string]Struct{},
			EnumPayload: map[string]Type{},
			Params:      map[*ast.FuncDecl][]Type{},
			Results:     map[*ast.FuncDecl]Type{},
			Captures:    map[string][]Capture{},
		},
		structs:    map[string]*Struct{},
		funcs:      map[string]*sig{},
		methods:    map[string]map[string]*sig{},
		enums:      map[string]*enumInfo{},
		variants:   map[string]*variantInfo{},
		generic:    map[string]*ast.FuncDecl{},
		impls:      map[string]map[string]bool{},
		traits:     map[string][]string{},
		regionVars: map[string]bool{},
	}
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
	c.push()
	for _, cn := range f.Consts {
		c.checkConst(cn)
	}
	for _, fn := range f.Funcs {
		if len(fn.TypeParams) > 0 || fn.Extern || fn.Body == nil {
			continue
		}
		c.checkFunc(fn)
		c.escape(fn)
	}
	c.pop()
	if err != nil {
		return nil, err
	}
	return c.info, nil
}

type enumInfo struct {
	name     string
	variants []variantInfo
}

type variantInfo struct {
	enum    string
	name    string
	index   int
	payload Type // nil if unit
	unit    bool
}

type checker struct {
	info        *Info
	structs     map[string]*Struct
	funcs       map[string]*sig
	methods     map[string]map[string]*sig
	enums       map[string]*enumInfo
	variants    map[string]*variantInfo
	generic     map[string]*ast.FuncDecl
	impls       map[string]map[string]bool
	traits      map[string][]string
	regionDepth int
	regionVars  map[string]bool
	caps        []Capture
	scope       *scope
	fn          *ast.FuncDecl
	letInit     bool
	file        *ast.File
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
	c.scope.syms[name] = &symbol{typ: typ, mut: mut, owner: c.fn}
}

func (c *checker) collect(f *ast.File) {
	c.file = f
	for _, e := range f.Enums {
		if _, ok := c.enums[e.Name]; ok {
			c.err(e.P, fmt.Sprintf("enum %s redefined", e.Name))
		}
		info := &enumInfo{name: e.Name}
		for i, v := range e.Variants {
			vi := variantInfo{enum: e.Name, name: v.Name, index: i, unit: v.Type == nil}
			if v.Type != nil {
				vi.payload = c.resolve(v.Type)
				vi.unit = false
				c.info.EnumPayload[e.Name+"."+v.Name] = vi.payload
			}
			if _, ok := c.variants[v.Name]; ok {
				c.err(v.P, fmt.Sprintf("variant %s redefined", v.Name))
			}
			c.variants[v.Name] = &vi
			info.variants = append(info.variants, vi)
		}
		c.enums[e.Name] = info
	}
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
	for _, tr := range f.Traits {
		if _, ok := c.traits[tr.Name]; ok {
			c.err(tr.P, "trait "+tr.Name+" redefined")
		}
		c.traits[tr.Name] = tr.Methods
	}
	for _, fn := range f.Funcs {
		c.collectFunc(fn)
	}
	for _, im := range f.Impls {
		methods, ok := c.traits[im.Trait]
		if !ok {
			c.err(im.P, "unknown trait "+im.Trait)
		}
		if c.impls[im.Type] == nil {
			c.impls[im.Type] = map[string]bool{}
		}
		c.impls[im.Type][im.Trait] = true
		for _, name := range methods {
			if c.methods[im.Type][name] == nil {
				c.err(im.P, fmt.Sprintf("%s does not implement %s: missing %s", im.Type, im.Trait, name))
			}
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

func (c *checker) collectFunc(fn *ast.FuncDecl) {
	key := fn.Name
	if fn.Receiver != nil {
		nt, ok := fn.Receiver.Type.(*ast.NamedType)
		if !ok {
			c.err(fn.Receiver.P, "method receiver must be a named type")
		}
		key = nt.Name + "_" + fn.Name
		if c.methods[nt.Name] == nil {
			c.methods[nt.Name] = map[string]*sig{}
		}
	}
	if _, ok := c.funcs[key]; ok {
		c.err(fn.P, fmt.Sprintf("function %s redefined", key))
	}
	if fn.Receiver == nil {
		if _, ok := builtins[fn.Name]; ok {
			c.err(fn.P, fmt.Sprintf("%s is a builtin", fn.Name))
		}
	}
	if len(fn.TypeParams) > 0 {
		c.generic[fn.Name] = fn
		return
	}
	sg := &sig{decl: fn, result: tVoid}
	seen := map[string]bool{}
	if fn.Receiver != nil {
		sg.params = append(sg.params, c.resolve(fn.Receiver.Type))
	}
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
	c.funcs[key] = sg
	c.info.Params[fn] = sg.params
	c.info.Results[fn] = sg.result
	if fn.Receiver != nil {
		nt := fn.Receiver.Type.(*ast.NamedType)
		c.methods[nt.Name][fn.Name] = sg
	}
	if fn.Name == "main" && fn.Receiver == nil {
		c.info.Main = fn
	}
}

func (c *checker) checkConst(cn *ast.ConstDecl) {
	tv := c.expr(cn.Value)
	want := c.resolve(cn.Type)
	c.adapt(cn.Value.At(), tv, want)
	c.note(cn.Value, want, tv.Const)
	c.define(cn.P, cn.Name, want, false)
}

func (c *checker) resolve(t ast.TypeExpr) Type {
	switch t := t.(type) {
	case *ast.NamedType:
		if b, ok := namedBasic(t.Name); ok {
			return b
		}
		if st, ok := c.structs[t.Name]; ok {
			return *st
		}
		if e, ok := c.enums[t.Name]; ok {
			return BasicEnum{Name: e.name}
		}
		c.err(t.P, fmt.Sprintf("unknown type %s", t.Name))
	case *ast.SliceType:
		return Slice{Elem: c.resolve(t.Elem)}
	case *ast.FuncTypeExpr:
		if t.P.Col < 0 {
			var elems []Type
			for _, p := range t.Params {
				elems = append(elems, c.resolve(p))
			}
			return Tuple{Elems: elems}
		}
		var params []Type
		for _, p := range t.Params {
			params = append(params, c.resolve(p))
		}
		var res Type = tVoid
		if t.Result != nil {
			res = c.resolve(t.Result)
		}
		return FuncT{Params: params, Result: res}
	default:
		c.err(t.At(), "invalid type")
	}
	return tVoid
}

// BasicEnum is a tagged union named in source.
type BasicEnum struct{ Name string }

func (e BasicEnum) isType()        {}
func (e BasicEnum) String() string { return e.Name }

func (c *checker) checkFunc(fn *ast.FuncDecl) {
	c.checkFuncScope(fn, false)
}

func (c *checker) checkFuncScope(fn *ast.FuncDecl, atRoot bool) {
	if fn.Body == nil {
		return
	}
	saved := c.scope
	savedFn := c.fn
	if atRoot {
		root := c.scope
		for root != nil && root.parent != nil {
			root = root.parent
		}
		c.scope = root
	}
	c.fn = fn
	savedRV := c.regionVars
	c.regionVars = map[string]bool{}
	c.push()
	key := fn.Name
	if fn.Receiver != nil {
		nt := fn.Receiver.Type.(*ast.NamedType)
		key = nt.Name + "_" + fn.Name
		c.define(fn.Receiver.P, fn.Receiver.Name, c.resolve(fn.Receiver.Type), false)
	}
	sg := c.funcs[key]
	start := 0
	if fn.Receiver != nil {
		start = 1
	}
	pi := 0
	for i := start; i < len(sg.params); i++ {
		p := fn.Params[pi]
		c.define(p.P, p.Name, sg.params[i], false)
		pi++
	}
	c.checkBlock(fn.Body)
	c.freeOnce(fn.Body)
	c.regionVars = savedRV
	c.pop()
	c.scope = saved
	c.fn = savedFn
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
		if c.regionDepth > 0 {
			if _, ok := s.Value.(*ast.MakeExpr); ok {
				c.regionVars[s.Name] = true
			}
		}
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
		key := c.fn.Name
		if c.fn.Receiver != nil {
			nt := c.fn.Receiver.Type.(*ast.NamedType)
			key = nt.Name + "_" + c.fn.Name
		}
		want := c.funcs[key].result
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
		if c.regionDepth > 0 && (isSlice(want) || isRaw(want)) {
			c.err(s.P, "cannot return memory that belongs to a region")
		}
	case *ast.ExprStmt:
		c.expr(s.X)
	case *ast.DeferStmt:
		c.checkStmt(s.Body)
	case *ast.MatchStmt:
		c.checkMatch(s)
	case *ast.RegionStmt:
		if s.Budget != nil {
			b := c.expr(s.Budget)
			if _, ok := c.adaptOK(b, tInt); !ok {
				c.err(s.Budget.At(), "region budget must be int")
			}
		}
		c.regionDepth++
		c.checkBlock(s.Body)
		c.regionDepth--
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
	if tup, ok := base.T.(Tuple); ok {
		idx := 0
		for _, c0 := range f.Name {
			if c0 < '0' || c0 > '9' {
				c.err(f.P, "tuple fields are .0, .1, ...")
			}
			idx = idx*10 + int(c0-'0')
		}
		if idx < 0 || idx >= len(tup.Elems) {
			c.err(f.P, "tuple index out of range")
		}
		return tup.Elems[idx], rootName(f.X)
	}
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
			if v, ok := c.variants[e.Name]; ok && v.unit {
				return c.put(e, BasicEnum{Name: v.enum}, nil)
			}
			c.err(e.P, fmt.Sprintf("undefined %s", e.Name))
		}
		if c.fn != nil && strings.HasPrefix(c.fn.Name, "lambda_") && sym.owner != nil && sym.owner != c.fn {
			c.noteCapture(e.Name, sym.typ)
		}
		return c.put(e, sym.typ, nil)
	case *ast.IntLit:
		return c.put(e, tUntyped, &e.Val)
	case *ast.FloatLit:
		return c.put(e, tUFloat, nil)
	case *ast.CharLit:
		v := int64(e.Val)
		return c.put(e, tU8, &v)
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
		if e.Op == "~" {
			if !isIntegral(x.T) && !isUntyped(x.T) {
				c.err(e.P, "~ expects an integer")
			}
			return c.put(e, x.T, nil)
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
	case *ast.BitSlice:
		x := c.expr(e.X)
		if !isIntegral(x.T) && !isUntyped(x.T) {
			c.err(e.P, "bit slice expects an integer")
		}
		c.expr(e.Hi)
		c.expr(e.Lo)
		typ := x.T
		if isUntyped(typ) {
			typ = tInt
		}
		return c.put(e, typ, nil)
	case *ast.TupleLit:
		var elems []Type
		for _, el := range e.Elems {
			tv := c.expr(el)
			if isUntyped(tv.T) {
				tv.T = tInt
				c.note(el, tInt, tv.Const)
			}
			elems = append(elems, tv.T)
		}
		return c.put(e, Tuple{Elems: elems}, nil)
	case *ast.Lambda:
		return c.checkLambda(e)
	case *ast.MethodCall:
		return c.checkMethod(e)
	default:
		c.err(e.At(), "unknown expression")
	}
	return Typed{}
}

func isTrit(t Type) bool {
	b, ok := t.(Basic)
	return ok && b.K == kindTrit
}
func isPosit(t Type) bool {
	b, ok := t.(Basic)
	return ok && b.K == kindPosit
}
func isQ16(t Type) bool {
	b, ok := t.(Basic)
	return ok && b.K == kindQ16
}
func isGenome(t Type) bool {
	b, ok := t.(Basic)
	return ok && b.K == kindGenome
}
func isNumericLike(t Type) bool {
	return isNumeric(t) || isTrit(t) || isPosit(t) || isQ16(t) || isUntyped(t) || isUntypedFloat(t)
}

func (c *checker) binary(e *ast.Binary) Typed {
	l := c.expr(e.L)
	r := c.expr(e.R)
	if isTrit(l.T) || isTrit(r.T) || isPosit(l.T) || isPosit(r.T) || isQ16(l.T) || isQ16(r.T) {
		lt, rt, ok := c.unifyPair(l, r)
		if !ok {
			c.err(e.P, fmt.Sprintf("%s does not apply to %s and %s", e.Op, l.T, r.T))
		}
		switch e.Op {
		case "+", "-", "*":
			c.note(e.L, lt, l.Const)
			c.note(e.R, rt, r.Const)
			return c.put(e, lt, nil)
		case "/":
			if isTrit(lt) {
				c.err(e.P, "/ does not apply to trit")
			}
			c.note(e.L, lt, l.Const)
			c.note(e.R, rt, r.Const)
			return c.put(e, lt, nil)
		case "==", "!=", "<", "<=", ">", ">=":
			c.note(e.L, lt, l.Const)
			c.note(e.R, rt, r.Const)
			return c.put(e, tBool, nil)
		default:
			c.err(e.P, fmt.Sprintf("%s does not apply to %s", e.Op, lt))
		}
	}
	if l.T.String() == "vec4i32" && r.T.String() == "vec4i32" {
		switch e.Op {
		case "+", "-", "*", "&", "|", "^":
			return c.put(e, tVec4, nil)
		}
	}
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
		if e.Op == "%" && isFloat(lt) {
			c.err(e.P, "% does not apply to floats")
		}
		c.note(e.L, lt, l.Const)
		c.note(e.R, rt, r.Const)
		return c.put(e, lt, nil)
	case "&", "|", "^", "<<", ">>":
		lt, rt, ok := c.unifyPair(l, r)
		if !ok || !isIntegral(lt) || !same(lt, rt) {
			c.err(e.P, fmt.Sprintf("%s expects two integers of the same type", e.Op))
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
	if e.Callee != nil {
		ft, ok := c.expr(e.Callee).T.(FuncT)
		if !ok {
			c.err(e.P, "call of a non-function")
		}
		if len(e.Args) != len(ft.Params) {
			c.err(e.P, "wrong number of arguments")
		}
		for i, arg := range e.Args {
			got := c.expr(arg)
			c.adapt(arg.At(), got, ft.Params[i])
		}
		return c.put(e, ft.Result, nil)
	}
	if len(e.TypeArgs) > 0 {
		return c.instantiate(e)
	}
	if v, ok := c.variants[e.Func]; ok {
		return c.construct(e, v)
	}
	if _, ok := builtins[e.Func]; ok {
		return c.builtin(e)
	}
	sg, ok := c.funcs[e.Func]
	if !ok {
		if sym := c.scope.lookup(e.Func); sym != nil {
			ft, isFn := sym.typ.(FuncT)
			if cl, ok := sym.typ.(Closure); ok {
				ft = cl.Fn
				isFn = true
			}
			if isFn {
				if len(e.Args) != len(ft.Params) {
					c.err(e.P, "wrong number of arguments")
				}
				for i, arg := range e.Args {
					got := c.expr(arg)
					c.adapt(arg.At(), got, ft.Params[i])
				}
				id := &ast.Ident{P: e.P, Name: e.Func}
				c.info.Exprs[id] = Typed{T: sym.typ}
				e.Callee = id
				e.Func = ""
				res := ft.Result
				if res == nil {
					res = tVoid
				}
				return c.put(e, res, nil)
			}
		}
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
		if !isStr(t.T) && !isSlice(t.T) && !isGenome(t.T) {
			c.err(e.Args[0].At(), "len expects a string, an array, or a genome")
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
		if !isNumeric(t.T) && !isBool(t.T) && !isStr(t.T) && !isTrit(t.T) && !isPosit(t.T) && !isQ16(t.T) && !isGenome(t.T) {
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
	case "free":
		if len(e.Args) != 1 {
			c.err(e.P, "free expects 1 argument")
		}
		t := c.expr(e.Args[0])
		if !isSlice(t.T) && !isRaw(t.T) {
			c.err(e.Args[0].At(), "free expects an array or rawptr")
		}
		if id, ok := e.Args[0].(*ast.Ident); ok && c.regionVars[id.Name] {
			c.err(e.P, "region memory is released when the region ends")
		}
		return c.put(e, tVoid, nil)
	case "region_left":
		if len(e.Args) != 0 {
			c.err(e.P, "region_left expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "region_fit":
		c.wantArgs(e, tInt)
		return c.put(e, tBool, nil)
	case "cap_open", "cap_narrow", "cap_spend":
		c.wantArgs(e, tInt)
		return c.put(e, tVoid, nil)
	case "cap_left", "cap_ceiling":
		if len(e.Args) != 0 {
			c.err(e.P, e.Func+" expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "checkpoint":
		if len(e.Args) != 2 {
			c.err(e.P, "checkpoint expects a path and a string")
		}
		c.wantArgs(e, tStr, tStr)
		return c.put(e, tVoid, nil)
	case "dot_i8":
		c.wantI8Pair(e)
		return c.put(e, tInt, nil)
	case "dot_i8_isa":
		if len(e.Args) != 3 {
			c.err(e.P, "dot_i8_isa expects two [i8] arrays and an isa id")
		}
		c.wantI8Pair(e)
		isa := c.expr(e.Args[2])
		if _, ok := c.adaptOK(isa, tInt); !ok {
			c.err(e.Args[2].At(), "isa id must be int")
		}
		return c.put(e, tInt, nil)
	case "dot_i8_threads":
		if len(e.Args) != 3 {
			c.err(e.P, "dot_i8_threads expects two [i8] arrays and a thread count")
		}
		c.wantI8Pair(e)
		threads := c.expr(e.Args[2])
		if _, ok := c.adaptOK(threads, tInt); !ok {
			c.err(e.Args[2].At(), "thread count must be int")
		}
		return c.put(e, tInt, nil)
	case "cpu_count":
		if len(e.Args) != 0 {
			c.err(e.P, "cpu_count expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "genome":
		c.wantArgs(e, tStr)
		return c.put(e, tGenome, nil)
	case "mutate":
		if len(e.Args) != 2 {
			c.err(e.P, "mutate expects a genome and a bit index")
		}
		g := c.expr(e.Args[0])
		if !isGenome(g.T) {
			c.err(e.Args[0].At(), "mutate expects a genome")
		}
		ix := c.expr(e.Args[1])
		if _, ok := c.adaptOK(ix, tInt); !ok {
			c.err(e.Args[1].At(), "bit index must be int")
		}
		return c.put(e, tGenome, nil)
	case "crossover":
		if len(e.Args) != 3 {
			c.err(e.P, "crossover expects two genomes and a point")
		}
		if !isGenome(c.expr(e.Args[0]).T) || !isGenome(c.expr(e.Args[1]).T) {
			c.err(e.P, "crossover expects genomes")
		}
		pt := c.expr(e.Args[2])
		if _, ok := c.adaptOK(pt, tInt); !ok {
			c.err(e.Args[2].At(), "crossover point must be int")
		}
		return c.put(e, tGenome, nil)
	case "genome_bit":
		if len(e.Args) != 2 {
			c.err(e.P, "genome_bit expects a genome and an index")
		}
		if !isGenome(c.expr(e.Args[0]).T) {
			c.err(e.Args[0].At(), "genome_bit expects a genome")
		}
		bi := c.expr(e.Args[1])
		if _, ok := c.adaptOK(bi, tInt); !ok {
			c.err(e.Args[1].At(), "bit index must be int")
		}
		return c.put(e, tInt, nil)
	case "philox":
		if len(e.Args) != 7 {
			c.err(e.P, "philox expects seed, domain, entity, organ, tick, purpose, idx")
		}
		for _, a := range e.Args {
			got := c.expr(a)
			if _, ok := c.adaptOK(got, tInt); !ok {
				c.err(a.At(), "philox arguments must be int")
			}
		}
		return c.put(e, tInt, nil)
	case "entropy":
		if len(e.Args) != 0 {
			c.err(e.P, "entropy expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "energy_scalar":
		c.err(e.P, "scalar energy shortcut")
		return c.put(e, tVoid, nil)
	case "energy_limit":
		c.wantArgs(e, tInt)
		return c.put(e, tVoid, nil)
	case "ledger_pool":
		c.wantArgs(e, tInt)
		return c.put(e, tInt, nil)
	case "ledger_ok":
		if len(e.Args) != 0 {
			c.err(e.P, "ledger_ok expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "world_init", "world_ticks":
		c.wantArgs(e, tInt)
		return c.put(e, tVoid, nil)
	case "world_hash":
		if len(e.Args) != 0 {
			c.err(e.P, "world_hash expects no arguments")
		}
		return c.put(e, tStr, nil)
	case "milestone":
		c.wantArgs(e, tInt)
		return c.put(e, tInt, nil)
	case "energy_left":
		if len(e.Args) != 0 {
			c.err(e.P, "energy_left expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "swap":
		c.checkSwap(e)
		return c.put(e, tVoid, nil)
	case "substrate":
		if len(e.Args) != 5 {
			c.err(e.P, "substrate expects a verb and four ints")
		}
		for _, a := range e.Args {
			got := c.expr(a)
			if _, ok := c.adaptOK(got, tInt); !ok {
				c.err(a.At(), "substrate arguments must be int")
			}
		}
		return c.put(e, Tuple{Elems: []Type{tInt, tInt}}, nil)
	case "fail":
		c.wantArgs(e, tStr)
		return c.put(e, tVoid, nil)
	case "popcount", "clz", "ctz":
		if len(e.Args) != 1 {
			c.err(e.P, e.Func+" expects 1 argument")
		}
		t := c.expr(e.Args[0])
		if !isIntegral(t.T) && !isUntyped(t.T) {
			c.err(e.Args[0].At(), e.Func+" expects an integer")
		}
		return c.put(e, tInt, nil)
	case "rotl", "rotr", "sat_add":
		if len(e.Args) != 2 {
			c.err(e.P, e.Func+" expects 2 arguments")
		}
		a := c.expr(e.Args[0])
		b := c.expr(e.Args[1])
		if !isIntegral(a.T) && !isUntyped(a.T) {
			c.err(e.Args[0].At(), e.Func+" expects an integer")
		}
		c.adapt(e.Args[1].At(), b, a.T)
		typ := a.T
		if isUntyped(typ) {
			typ = tInt
		}
		return c.put(e, typ, nil)
	case "env":
		c.wantArgs(e, tStr)
		return c.put(e, tStr, nil)
	case "str_concat", "cstr":
		if e.Func == "cstr" {
			c.wantArgs(e, tStr)
			return c.put(e, tRaw, nil)
		}
		c.wantArgs(e, tStr, tStr)
		return c.put(e, tStr, nil)
	case "vec4i32":
		if len(e.Args) != 4 {
			c.err(e.P, "vec4i32 expects 4 arguments")
		}
		for _, a := range e.Args {
			got := c.expr(a)
			c.adapt(a.At(), got, tI32)
		}
		return c.put(e, tVec4, nil)
	case "lane":
		if len(e.Args) != 2 {
			c.err(e.P, "lane expects 2 arguments")
		}
		v := c.expr(e.Args[0])
		if _, ok := v.T.(Basic); !ok || v.T.String() != "vec4i32" {
			c.err(e.Args[0].At(), "lane expects vec4i32")
		}
		idx := c.expr(e.Args[1])
		c.adapt(e.Args[1].At(), idx, tInt)
		return c.put(e, tI32, nil)
	case "map_new":
		if len(e.Args) != 0 {
			c.err(e.P, "map_new expects no arguments")
		}
		return c.put(e, tRaw, nil)
	case "map_set":
		c.wantArgs(e, tRaw, tStr, tInt)
		return c.put(e, tVoid, nil)
	case "map_get":
		c.wantArgs(e, tRaw, tStr)
		return c.put(e, tInt, nil)
	case "map_has":
		c.wantArgs(e, tRaw, tStr)
		return c.put(e, tBool, nil)
	case "thread_spawn":
		if len(e.Args) != 1 {
			c.err(e.P, "thread_spawn expects a fn() -> void")
		}
		ft := c.expr(e.Args[0])
		sig, ok := ft.T.(FuncT)
		if !ok || len(sig.Params) != 0 || !isVoid(sig.Result) {
			c.err(e.Args[0].At(), "thread_spawn expects fn() -> void")
		}
		return c.put(e, tInt, nil)
	case "thread_join":
		c.wantArgs(e, tInt)
		return c.put(e, tVoid, nil)
	case "chan_new":
		if len(e.Args) != 0 {
			c.err(e.P, "chan_new expects no arguments")
		}
		return c.put(e, tInt, nil)
	case "chan_send":
		c.wantArgs(e, tInt, tInt)
		return c.put(e, tVoid, nil)
	case "chan_recv":
		c.wantArgs(e, tInt)
		return c.put(e, tInt, nil)
	case "alloc_raw":
		c.wantArgs(e, tInt)
		return c.put(e, tRaw, nil)
	case "free_raw":
		c.wantArgs(e, tRaw)
		return c.put(e, tVoid, nil)
	case "store_u8":
		c.wantArgs(e, tRaw, tU8)
		return c.put(e, tVoid, nil)
	case "load_u8":
		c.wantArgs(e, tRaw)
		return c.put(e, tU8, nil)
	default:
		c.err(e.P, "unknown builtin")
		return Typed{}
	}
}

func (c *checker) wantI8Pair(e *ast.Call) {
	if len(e.Args) < 2 {
		c.err(e.P, "expected two [i8] arrays")
	}
	for i := 0; i < 2; i++ {
		t := c.expr(e.Args[i])
		sl, ok := t.T.(Slice)
		if !ok || !isI8(sl.Elem) {
			c.err(e.Args[i].At(), "expected [i8]")
		}
	}
}

func isI8(t Type) bool {
	b, ok := t.(Basic)
	return ok && b.K == kindI8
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
	if isUntyped(got.T) && isTrit(want) {
		if got.Const != nil && (*got.Const < -1 || *got.Const > 1) {
			return nil, false
		}
		return want, true
	}
	if isUntypedFloat(got.T) && (isPosit(want) || isQ16(want)) {
		return want, true
	}
	if isUntyped(got.T) {
		if isIntegral(want) {
			if got.Const != nil && !fits(*got.Const, want) {
				return nil, false
			}
			return want, true
		}
		return nil, false
	}
	if isUntypedFloat(got.T) && isFloat(want) {
		return want, true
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
	case Tuple:
		bt, ok := b.(Tuple)
		if !ok || len(a.Elems) != len(bt.Elems) {
			return false
		}
		for i := range a.Elems {
			if !same(a.Elems[i], bt.Elems[i]) {
				return false
			}
		}
		return true
	case FuncT:
		bf, ok := b.(FuncT)
		if !ok || len(a.Params) != len(bf.Params) || !same(a.Result, bf.Result) {
			return false
		}
		for i := range a.Params {
			if !same(a.Params[i], bf.Params[i]) {
				return false
			}
		}
		return true
	case BasicEnum:
		be, ok := b.(BasicEnum)
		return ok && a.Name == be.Name
	case Closure:
		bc, ok := b.(Closure)
		return ok && same(a.Fn, bc.Fn)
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
func isNumeric(t Type) bool { return isIntegral(t) || isFloat(t) || isUntyped(t) || isUntypedFloat(t) }
func isSlice(t Type) bool   { _, ok := t.(Slice); return ok }

func isIntegral(t Type) bool {
	b, ok := t.(Basic)
	if !ok {
		return false
	}
	switch b.K {
	case kindInt, kindI8, kindI16, kindI32, kindU8, kindU16, kindU32, kindU64:
		return true
	default:
		return false
	}
}

func isFloat(t Type) bool {
	b, ok := t.(Basic)
	return ok && (b.K == kindF32 || b.K == kindF64)
}

func isUntypedFloat(t Type) bool {
	b, ok := t.(Basic)
	return ok && b.K == kindUntypedFloat
}

func isRaw(t Type) bool { b, ok := t.(Basic); return ok && b.K == kindRaw }

func fits(v int64, t Type) bool {
	b, ok := t.(Basic)
	if !ok {
		return false
	}
	switch b.K {
	case kindInt:
		return true
	case kindI8:
		return v >= -128 && v <= 127
	case kindI16:
		return v >= -32768 && v <= 32767
	case kindI32:
		return v >= -2147483648 && v <= 2147483647
	case kindU8:
		return v >= 0 && v <= 255
	case kindU16:
		return v >= 0 && v <= 65535
	case kindU32:
		return v >= 0 && v <= 4294967295
	case kindU64:
		return v >= 0
	default:
		return false
	}
}

func canCast(from, to Type) bool {
	if same(from, to) {
		return true
	}
	if (isIntegral(from) || isUntyped(from)) && isIntegral(to) {
		return true
	}
	if (isFloat(from) || isUntypedFloat(from)) && (isFloat(to) || isIntegral(to)) {
		return true
	}
	if isIntegral(from) && isFloat(to) {
		return true
	}
	if isTrit(from) || isPosit(from) || isQ16(from) || isTrit(to) || isPosit(to) || isQ16(to) {
		if isGenome(from) || isGenome(to) {
			return false
		}
		return isNumericLike(from) && isNumericLike(to) || isUntyped(from) || isUntypedFloat(from)
	}
	if (isIntegral(from) || isRaw(from)) && (isIntegral(to) || isRaw(to)) {
		return true
	}
	return false
}

var builtins = map[string]bool{
	"len": true, "clock_ns": true, "args": true, "read_file": true,
	"split_lines": true, "parse_int": true, "keep": true, "println": true,
	"print": true, "report": true, "free": true, "fail": true,
	"popcount": true, "clz": true, "ctz": true, "rotl": true, "rotr": true,
	"sat_add": true, "env": true, "str_concat": true, "cstr": true,
	"vec4i32": true, "lane": true,
	"map_new": true, "map_set": true, "map_get": true, "map_has": true,
	"thread_spawn": true, "thread_join": true,
	"chan_new": true, "chan_send": true, "chan_recv": true,
	"alloc_raw": true, "free_raw": true, "store_u8": true, "load_u8": true,
	"region_left": true, "region_fit": true,
	"cap_open": true, "cap_narrow": true, "cap_spend": true, "cap_left": true, "cap_ceiling": true,
	"checkpoint": true,
	"dot_i8":     true, "dot_i8_threads": true, "dot_i8_isa": true, "cpu_count": true,
	"genome": true, "mutate": true, "crossover": true, "genome_bit": true,
	"philox": true, "entropy": true, "energy_limit": true, "energy_left": true,
	"energy_scalar": true, "ledger_pool": true, "ledger_ok": true,
	"world_init": true, "world_ticks": true, "world_hash": true, "milestone": true,
	"swap": true, "substrate": true,
}

func (c *checker) checkMatch(s *ast.MatchStmt) {
	tv := c.expr(s.Scrut)
	en, ok := tv.T.(BasicEnum)
	if !ok {
		c.err(s.Scrut.At(), "match expects an enum")
	}
	info := c.enums[en.Name]
	seen := map[string]bool{}
	wildcard := false
	for _, arm := range s.Arms {
		if arm.Variant == "_" {
			wildcard = true
		} else {
			var found *variantInfo
			for i := range info.variants {
				if info.variants[i].name == arm.Variant {
					found = &info.variants[i]
					break
				}
			}
			if found == nil {
				c.err(s.P, fmt.Sprintf("enum %s has no variant %s", en.Name, arm.Variant))
			}
			if seen[arm.Variant] {
				c.err(s.P, "duplicate match arm "+arm.Variant)
			}
			seen[arm.Variant] = true
			c.push()
			if arm.Bind != "" {
				if found.unit {
					c.err(s.P, arm.Variant+" carries no value")
				}
				c.define(s.P, arm.Bind, found.payload, false)
			}
			c.checkBlock(arm.Body)
			c.pop()
			continue
		}
		c.checkBlock(arm.Body)
	}
	if !wildcard {
		for _, v := range info.variants {
			if !seen[v.name] {
				c.err(s.P, fmt.Sprintf("match on %s missing variant %s", en.Name, v.name))
			}
		}
	}
}

func (c *checker) construct(e *ast.Call, v *variantInfo) Typed {
	if v.unit {
		if len(e.Args) != 0 {
			c.err(e.P, v.name+" takes no value")
		}
	} else {
		if len(e.Args) != 1 {
			c.err(e.P, v.name+" takes one value")
		}
		got := c.expr(e.Args[0])
		c.adapt(e.Args[0].At(), got, v.payload)
	}
	return c.put(e, BasicEnum{Name: v.enum}, nil)
}

func (c *checker) instantiate(e *ast.Call) Typed {
	tmpl, ok := c.generic[e.Func]
	if !ok {
		c.err(e.P, fmt.Sprintf("%s is not a generic function", e.Func))
	}
	if len(e.TypeArgs) != len(tmpl.TypeParams) {
		c.err(e.P, "wrong number of type arguments")
	}
	var types []Type
	var parts []string
	for _, ta := range e.TypeArgs {
		t := c.resolve(ta)
		types = append(types, t)
		parts = append(parts, strings.ReplaceAll(t.String(), " ", ""))
	}
	for i, b := range tmpl.Bounds {
		if b == "" {
			continue
		}
		if _, ok := c.traits[b]; !ok {
			c.err(e.P, "unknown trait "+b)
		}
		tn := typeKey(types[i])
		if c.impls[tn] == nil || !c.impls[tn][b] {
			c.err(e.P, fmt.Sprintf("%s does not implement %s", tn, b))
		}
	}
	name := e.Func + "__" + strings.Join(parts, "_")
	if _, exists := c.funcs[name]; !exists {
		clone := cloneFunc(tmpl)
		clone.Name = name
		clone.TypeParams = nil
		clone.Bounds = nil
		sub := map[string]ast.TypeExpr{}
		for i, p := range tmpl.TypeParams {
			sub[p] = e.TypeArgs[i]
		}
		substFunc(clone, sub)
		c.file.Funcs = append(c.file.Funcs, clone)
		c.collectFunc(clone)
		c.checkFuncScope(clone, true)
		c.escape(clone)
	}
	sg := c.funcs[name]
	// The call's function name must be the instance for codegen.
	e.Func = name
	e.TypeArgs = nil
	if len(e.Args) != len(sg.params) {
		c.err(e.P, fmt.Sprintf("%s expects %d arguments", name, len(sg.params)))
	}
	for i, arg := range e.Args {
		got := c.expr(arg)
		c.adapt(arg.At(), got, sg.params[i])
	}
	return c.put(e, sg.result, nil)
}

func (c *checker) checkLambda(e *ast.Lambda) Typed {
	var params []Type
	for _, p := range e.Params {
		params = append(params, c.resolve(p.Type))
	}
	var res Type = tVoid
	if e.Result != nil {
		res = c.resolve(e.Result)
	}
	fn := &ast.FuncDecl{
		P: e.P, Name: fmt.Sprintf("lambda_%d_%d", e.P.Line, e.P.Col),
		Params: e.Params, Result: e.Result, Body: e.Body,
	}
	c.file.Funcs = append(c.file.Funcs, fn)
	c.collectFunc(fn)
	c.caps = nil
	c.checkFunc(fn)
	if len(c.caps) > 0 {
		c.info.Captures[fn.Name] = append([]Capture(nil), c.caps...)
		return c.put(e, Closure{Fn: FuncT{Params: params, Result: res}}, nil)
	}
	return c.put(e, FuncT{Params: params, Result: res}, nil)
}

func (c *checker) noteCapture(name string, t Type) {
	for _, cap := range c.caps {
		if cap.Name == name {
			return
		}
	}
	c.caps = append(c.caps, Capture{Name: name, Type: t})
}

func typeKey(t Type) string {
	switch t := t.(type) {
	case Struct:
		return t.Name
	case BasicEnum:
		return t.Name
	default:
		return t.String()
	}
}

func (c *checker) checkMethod(e *ast.MethodCall) Typed {
	recv := c.expr(e.Recv)
	var typeName string
	switch t := recv.T.(type) {
	case Struct:
		typeName = t.Name
	case BasicEnum:
		typeName = t.Name
	default:
		c.err(e.P, "methods are on named structs and enums")
	}
	ms := c.methods[typeName]
	sg := ms[e.Name]
	if sg == nil {
		c.err(e.P, fmt.Sprintf("%s has no method %s", typeName, e.Name))
	}
	if len(e.Args) != len(sg.params)-1 {
		c.err(e.P, "wrong number of arguments")
	}
	for i, arg := range e.Args {
		got := c.expr(arg)
		c.adapt(arg.At(), got, sg.params[i+1])
	}
	// Remember the mangled name for codegen via the method call's Name field: Type_method.
	e.Name = typeName + "_" + e.Name
	return c.put(e, sg.result, nil)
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
