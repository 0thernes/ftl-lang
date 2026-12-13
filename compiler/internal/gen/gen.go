// Package gen emits C from a type-checked FTL program.
package gen

import (
	"fmt"
	"strings"

	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/check"
)

// Generate returns a C translation unit for f.
func Generate(f *ast.File, info *check.Info) string {
	g := &gen{info: info, f: f}
	g.emitPrelude()
	g.emitStructs()
	g.emitProtos()
	for _, fn := range f.Funcs {
		g.emitFunc(fn)
	}
	g.emitMain()
	return g.b.String()
}

type gen struct {
	info *check.Info
	f    *ast.File
	b    strings.Builder
	ind  int
	tmp  int

	fn      *ast.FuncDecl
	nonneg  map[string]bool
	collLen map[string]sym
	lens    map[string]sym
	ranges  []loopRange
	extras  map[string]string
}

type symKind int

const (
	symUnknown symKind = iota
	symConst
	symNamed
)

type sym struct {
	kind symKind
	name string
	add  int64
}

type loopRange struct {
	name   string
	lo, hi sym
}

func (g *gen) emitPrelude() {
	g.b.WriteString(prelude)
	g.b.WriteByte('\n')
}

func (g *gen) emitStructs() {
	g.extras = map[string]string{}
	for _, s := range g.f.Structs {
		fmt.Fprintf(&g.b, "typedef struct {\n")
		st := g.info.Structs[s.Name]
		for _, field := range st.Fields {
			fmt.Fprintf(&g.b, "    %s %s;\n", g.ctype(field.Type), field.Name)
		}
		fmt.Fprintf(&g.b, "} FtlS_%s;\n\n", s.Name)
	}
	for _, typ := range g.info.Lets {
		g.ctype(typ)
	}
	for _, tv := range g.info.Exprs {
		g.ctype(tv.T)
	}
	g.flushExtras()
}

func (g *gen) flushExtras() {
	// Stable enough: map iteration order does not matter; typedefs don't depend on each other in v0.
	for _, def := range g.extras {
		g.b.WriteString(def)
		g.b.WriteByte('\n')
	}
	g.extras = map[string]string{}
}

func (g *gen) emitProtos() {
	for _, fn := range g.f.Funcs {
		fmt.Fprintf(&g.b, "%s;\n", g.signature(fn))
	}
	g.b.WriteByte('\n')
}

func (g *gen) signature(fn *ast.FuncDecl) string {
	ret := g.ctype(g.info.Results[fn])
	var params []string
	for i, p := range fn.Params {
		params = append(params, fmt.Sprintf("%s v_%s", g.ctype(g.info.Params[fn][i]), p.Name))
	}
	if len(params) == 0 {
		params = append(params, "void")
	}
	return fmt.Sprintf("static %s ftlu_%s(%s)", ret, fn.Name, strings.Join(params, ", "))
}

func (g *gen) emitFunc(fn *ast.FuncDecl) {
	g.fn = fn
	g.nonneg = map[string]bool{}
	g.collLen = map[string]sym{}
	g.lens = map[string]sym{}
	g.ranges = nil
	g.analyze(fn)
	fmt.Fprintf(&g.b, "%s {\n", g.signature(fn))
	g.ind = 1
	g.block(fn.Body)
	switch g.info.Results[fn].String() {
	case "int", "i32", "bool":
		// Reachable only when the programmer omitted a return.
		g.line("return 0;")
	}
	g.ind = 0
	g.b.WriteString("}\n\n")
}

func (g *gen) emitMain() {
	main := g.info.Main
	g.b.WriteString("int main(int argc, char **argv) {\n")
	g.b.WriteString("    FtlStr *__argv = (FtlStr *)ftl_alloc(argc, sizeof(FtlStr));\n")
	g.b.WriteString("    for (int __i = 0; __i < argc; __i++) {\n")
	g.b.WriteString("        __argv[__i].ptr = argv[__i];\n")
	g.b.WriteString("        __argv[__i].len = (int64_t)strlen(argv[__i]);\n")
	g.b.WriteString("    }\n")
	g.b.WriteString("    ftl_argv_slice.ptr = __argv;\n")
	g.b.WriteString("    ftl_argv_slice.len = argc;\n")
	if g.info.Results[main].String() != "void" {
		g.b.WriteString("    return (int)ftlu_main();\n")
	} else {
		g.b.WriteString("    ftlu_main();\n")
		g.b.WriteString("    return 0;\n")
	}
	g.b.WriteString("}\n")
}

func (g *gen) line(format string, args ...any) {
	for i := 0; i < g.ind; i++ {
		g.b.WriteString("    ")
	}
	fmt.Fprintf(&g.b, format, args...)
	g.b.WriteByte('\n')
}

func (g *gen) block(b *ast.Block) {
	for _, s := range b.Stmts {
		g.stmt(s)
	}
}

func (g *gen) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.Block:
		g.line("{")
		g.ind++
		g.block(s)
		g.ind--
		g.line("}")
	case *ast.LetStmt:
		g.let(s)
	case *ast.AssignStmt:
		g.assign(s)
	case *ast.IfStmt:
		g.ifStmt(s, "if")
	case *ast.WhileStmt:
		g.line("while (%s) {", g.expr(s.Cond))
		g.ind++
		g.block(s.Body)
		g.ind--
		g.line("}")
	case *ast.ForStmt:
		g.ranges = append(g.ranges, loopRange{name: s.Name, lo: g.symOf(s.Lo), hi: g.symOf(s.Hi)})
		g.line("for (int64_t v_%s = %s; v_%s < %s; v_%s++) {", s.Name, g.expr(s.Lo), s.Name, g.expr(s.Hi), s.Name)
		g.ind++
		g.block(s.Body)
		g.ind--
		g.line("}")
		g.ranges = g.ranges[:len(g.ranges)-1]
	case *ast.ReturnStmt:
		if s.Value == nil {
			g.line("return;")
		} else {
			g.line("return %s;", g.expr(s.Value))
		}
	case *ast.ExprStmt:
		g.line("%s;", g.expr(s.X))
	}
}

func (g *gen) ifStmt(s *ast.IfStmt, kw string) {
	g.line("%s (%s) {", kw, g.expr(s.Cond))
	g.ind++
	g.block(s.Then)
	g.ind--
	if s.Else == nil {
		g.line("}")
		return
	}
	if iff, ok := s.Else.(*ast.IfStmt); ok {
		g.ifStmt(iff, "} else if")
		return
	}
	g.line("} else {")
	g.ind++
	if blk, ok := s.Else.(*ast.Block); ok {
		g.block(blk)
	}
	g.ind--
	g.line("}")
}

func (g *gen) let(s *ast.LetStmt) {
	typ := g.info.Lets[s]
	name := "v_" + s.Name
	if m, ok := s.Value.(*ast.MakeExpr); ok {
		g.make(name, typ, m, g.info.Stack[m])
		return
	}
	g.line("%s %s = %s;", g.ctype(typ), name, g.expr(s.Value))
}

func (g *gen) make(name string, typ check.Type, m *ast.MakeExpr, stack bool) {
	sl := typ.(check.Slice)
	n := g.fresh()
	g.line("int64_t %s = ftl_len(%s);", n, g.expr(m.Len))
	elem := g.ctype(sl.Elem)
	if stack {
		mem := g.fresh()
		g.line("%s %s[%s > 0 ? %s : 1];", elem, mem, n, n)
		g.line("memset(%s, 0, (size_t)(%s > 0 ? %s : 1) * sizeof(%s));", mem, n, n, elem)
		g.line("%s %s = { %s, %s };", g.ctype(typ), name, mem, n)
		return
	}
	mem := g.fresh()
	g.line("%s *%s = (%s *)ftl_alloc(%s, sizeof(%s));", elem, mem, elem, n, elem)
	g.line("%s %s = { %s, %s };", g.ctype(typ), name, mem, n)
}

func (g *gen) assign(s *ast.AssignStmt) {
	switch t := s.Target.(type) {
	case *ast.Ident:
		g.line("v_%s = %s;", t.Name, g.expr(s.Value))
	case *ast.Index:
		base := g.expr(t.X)
		idx := g.expr(t.I)
		if g.proven(t) {
			g.line("(%s).ptr[%s] = %s;", base, idx, g.expr(s.Value))
		} else {
			g.line("(%s).ptr[ftl_check((%s).len, %s)] = %s;", base, base, idx, g.expr(s.Value))
		}
	case *ast.FieldExpr:
		g.line("%s = %s;", g.field(t), g.expr(s.Value))
	}
}

func (g *gen) fresh() string {
	g.tmp++
	return fmt.Sprintf("__t%d", g.tmp)
}

func (g *gen) expr(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return "v_" + e.Name
	case *ast.IntLit:
		if e.Val > 2147483647 || e.Val < -2147483648 {
			return fmt.Sprintf("%dLL", e.Val)
		}
		return fmt.Sprintf("%d", e.Val)
	case *ast.StrLit:
		return fmt.Sprintf("((FtlStr){%s, %d})", quote(e.Val), len(e.Val))
	case *ast.BoolLit:
		if e.Val {
			return "true"
		}
		return "false"
	case *ast.Unary:
		return fmt.Sprintf("(%s%s)", e.Op, g.expr(e.X))
	case *ast.Binary:
		return fmt.Sprintf("(%s %s %s)", g.expr(e.L), e.Op, g.expr(e.R))
	case *ast.Cast:
		return fmt.Sprintf("((%s)(%s))", g.ctype(g.typ(e)), g.expr(e.X))
	case *ast.Call:
		return g.call(e)
	case *ast.Index:
		return g.index(e)
	case *ast.FieldExpr:
		return g.field(e)
	case *ast.StructLit:
		return g.structLit(e)
	default:
		return "0"
	}
}

func (g *gen) field(e *ast.FieldExpr) string {
	return fmt.Sprintf("(%s).%s", g.expr(e.X), e.Name)
}

func (g *gen) structLit(e *ast.StructLit) string {
	var b strings.Builder
	fmt.Fprintf(&b, "(FtlS_%s){", e.Name)
	for i, f := range e.Fields {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, ".%s = %s", f.Name, g.expr(f.Value))
	}
	b.WriteByte('}')
	return b.String()
}

func (g *gen) index(e *ast.Index) string {
	base := g.expr(e.X)
	idx := g.expr(e.I)
	_, isStr := g.typ(e.X).(check.Basic)
	if isStr && g.typ(e.X).String() == "str" {
		if g.proven(e) {
			return fmt.Sprintf("((int32_t)(unsigned char)(%s).ptr[%s])", base, idx)
		}
		return fmt.Sprintf("((int32_t)(unsigned char)(%s).ptr[ftl_check((%s).len, %s)])", base, base, idx)
	}
	if g.proven(e) {
		return fmt.Sprintf("(%s).ptr[%s]", base, idx)
	}
	return fmt.Sprintf("(%s).ptr[ftl_check((%s).len, %s)]", base, base, idx)
}

func (g *gen) call(e *ast.Call) string {
	switch e.Func {
	case "len":
		return fmt.Sprintf("(%s).len", g.expr(e.Args[0]))
	case "clock_ns":
		return "ftl_clock_ns()"
	case "args":
		return "ftl_args()"
	case "read_file":
		return fmt.Sprintf("ftl_read_file(%s)", g.expr(e.Args[0]))
	case "split_lines":
		return fmt.Sprintf("ftl_split_lines(%s)", g.expr(e.Args[0]))
	case "parse_int":
		return fmt.Sprintf("ftl_parse_int(%s)", g.expr(e.Args[0]))
	case "keep":
		return fmt.Sprintf("ftl_keep(%s)", g.expr(e.Args[0]))
	case "println", "print":
		return g.printCall(e)
	case "report":
		return fmt.Sprintf("ftl_report(%s, %s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]))
	default:
		var args []string
		for _, a := range e.Args {
			args = append(args, g.expr(a))
		}
		return fmt.Sprintf("ftlu_%s(%s)", e.Func, strings.Join(args, ", "))
	}
}

func (g *gen) printCall(e *ast.Call) string {
	arg := g.expr(e.Args[0])
	kind := "int"
	switch g.typ(e.Args[0]).String() {
	case "i32":
		kind = "i32"
	case "bool":
		kind = "bool"
	case "str":
		kind = "str"
	}
	if e.Func == "print" {
		return fmt.Sprintf("ftl_print_%s(%s)", kind, arg)
	}
	return fmt.Sprintf("ftl_println_%s(%s)", kind, arg)
}

func (g *gen) typ(e ast.Expr) check.Type {
	return g.info.Exprs[e].T
}

func (g *gen) ctype(t check.Type) string {
	switch t := t.(type) {
	case check.Basic:
		switch t.String() {
		case "int", "untyped int":
			return "int64_t"
		case "i32":
			return "int32_t"
		case "bool":
			return "bool"
		case "str":
			return "FtlStr"
		case "void":
			return "void"
		}
	case check.Slice:
		return g.sliceName(t.Elem)
	case check.Struct:
		return "FtlS_" + t.Name
	}
	return "int64_t"
}

func (g *gen) sliceName(elem check.Type) string {
	switch elem.String() {
	case "int":
		return "FtlSlice_int"
	case "i32":
		return "FtlSlice_i32"
	case "bool":
		return "FtlSlice_bool"
	case "str":
		return "FtlSlice_str"
	}
	name := "FtlSlice_" + strings.ReplaceAll(elem.String(), " ", "_")
	if _, ok := g.extras[name]; !ok && g.extras != nil {
		g.extras[name] = fmt.Sprintf("typedef struct { %s *ptr; int64_t len; } %s;\n", g.ctype(elem), name)
	}
	return name
}

func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if c < 32 || c > 126 {
				fmt.Fprintf(&b, "\\%03o", c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func (g *gen) analyze(fn *ast.FuncDecl) {
	g.mark(fn.Body)
	for i := 0; i < 32; i++ {
		g.bind(fn.Body)
	}
}

func (g *gen) mark(b *ast.Block) {
	for _, s := range b.Stmts {
		switch s := s.(type) {
		case *ast.Block:
			g.mark(s)
		case *ast.LetStmt:
			if !s.Mut {
				if call, ok := s.Value.(*ast.Call); ok && call.Func == "len" && len(call.Args) == 1 {
					g.nonneg[s.Name] = true
					if id, ok := call.Args[0].(*ast.Ident); ok && !assignedAfter(g.fn.Body, s, id.Name) {
						g.collLen[id.Name] = sym{kind: symNamed, name: s.Name}
					}
				}
			}
		case *ast.ForStmt:
			lo := g.symOf(s.Lo)
			if lo.kind == symConst && lo.add >= 0 || g.provableLE(sym{kind: symConst, add: 0}, lo) {
				g.nonneg[s.Name] = true
			}
			g.mark(s.Body)
		case *ast.IfStmt:
			g.mark(s.Then)
			if blk, ok := s.Else.(*ast.Block); ok {
				g.mark(blk)
			} else if iff, ok := s.Else.(*ast.IfStmt); ok {
				g.mark(&ast.Block{Stmts: []ast.Stmt{iff}})
			}
		case *ast.WhileStmt:
			g.mark(s.Body)
		}
	}
}

func (g *gen) bind(b *ast.Block) {
	for _, s := range b.Stmts {
		switch s := s.(type) {
		case *ast.Block:
			g.bind(s)
		case *ast.LetStmt:
			if m, ok := s.Value.(*ast.MakeExpr); ok {
				g.mergeLens(s.Name, g.symOf(m.Len))
			} else if id, ok := s.Value.(*ast.Ident); ok {
				if src, ok := g.lens[id.Name]; ok {
					g.mergeLens(s.Name, src)
				}
			}
		case *ast.AssignStmt:
			id, ok := s.Target.(*ast.Ident)
			if !ok {
				break
			}
			if src, ok := s.Value.(*ast.Ident); ok {
				if l, ok := g.lens[src.Name]; ok {
					g.mergeLens(id.Name, l)
				}
			} else if m, ok := s.Value.(*ast.MakeExpr); ok {
				g.mergeLens(id.Name, g.symOf(m.Len))
			}
		case *ast.IfStmt:
			g.bind(s.Then)
			if blk, ok := s.Else.(*ast.Block); ok {
				g.bind(blk)
			} else if iff, ok := s.Else.(*ast.IfStmt); ok {
				g.bind(&ast.Block{Stmts: []ast.Stmt{iff}})
			}
		case *ast.WhileStmt:
			g.bind(s.Body)
		case *ast.ForStmt:
			g.bind(s.Body)
		}
	}
}

func (g *gen) mergeLens(name string, s sym) {
	old, ok := g.lens[name]
	if !ok {
		g.lens[name] = s
		return
	}
	if old.kind == symUnknown {
		return
	}
	if old != s {
		g.lens[name] = sym{}
	}
}

func (g *gen) symOf(e ast.Expr) sym {
	switch e := e.(type) {
	case *ast.IntLit:
		return sym{kind: symConst, add: e.Val}
	case *ast.Ident:
		return sym{kind: symNamed, name: e.Name}
	case *ast.Binary:
		if e.Op == "+" || e.Op == "-" {
			id, iok := e.L.(*ast.Ident)
			lit, lok := e.R.(*ast.IntLit)
			if iok && lok {
				add := lit.Val
				if e.Op == "-" {
					add = -add
				}
				return sym{kind: symNamed, name: id.Name, add: add}
			}
			if e.Op == "+" {
				id, iok = e.R.(*ast.Ident)
				lit, lok = e.L.(*ast.IntLit)
				if iok && lok {
					return sym{kind: symNamed, name: id.Name, add: lit.Val}
				}
			}
		}
	}
	return sym{}
}

func (g *gen) proven(ix *ast.Index) bool {
	return g.prove(ix.I, g.lengthSym(ix.X))
}

func (g *gen) lengthSym(e ast.Expr) sym {
	id, ok := e.(*ast.Ident)
	if !ok {
		return sym{}
	}
	if s, ok := g.lens[id.Name]; ok && s.kind != symUnknown {
		return s
	}
	if s, ok := g.collLen[id.Name]; ok {
		return s
	}
	return sym{}
}

func (g *gen) prove(idx ast.Expr, length sym) bool {
	if length.kind == symUnknown {
		return false
	}
	if lit, ok := idx.(*ast.IntLit); ok {
		return lit.Val >= 0 && g.provableLT(sym{kind: symConst, add: lit.Val}, length)
	}
	base, delta, ok := indexForm(idx)
	if !ok {
		return false
	}
	if rg, ok := g.rangeOf(base); ok {
		lo := shift(rg.lo, delta)
		hi := shift(rg.hi, delta)
		return g.provableLE(sym{kind: symConst, add: 0}, lo) && g.provableLE(hi, length)
	}
	if delta == 0 && g.nonneg[base] && length.kind == symNamed && length.name == base && length.add >= 1 {
		return true
	}
	return false
}

func (g *gen) rangeOf(name string) (loopRange, bool) {
	for i := len(g.ranges) - 1; i >= 0; i-- {
		if g.ranges[i].name == name {
			return g.ranges[i], true
		}
	}
	return loopRange{}, false
}

func shift(s sym, delta int64) sym {
	switch s.kind {
	case symConst:
		return sym{kind: symConst, add: s.add + delta}
	case symNamed:
		return sym{kind: symNamed, name: s.name, add: s.add + delta}
	default:
		return sym{}
	}
}

func indexForm(e ast.Expr) (string, int64, bool) {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name, 0, true
	case *ast.Binary:
		if e.Op != "+" && e.Op != "-" {
			return "", 0, false
		}
		if id, ok := e.L.(*ast.Ident); ok {
			if lit, ok := e.R.(*ast.IntLit); ok {
				d := lit.Val
				if e.Op == "-" {
					d = -d
				}
				return id.Name, d, true
			}
		}
		if e.Op == "+" {
			if id, ok := e.R.(*ast.Ident); ok {
				if lit, ok := e.L.(*ast.IntLit); ok {
					return id.Name, lit.Val, true
				}
			}
		}
	}
	return "", 0, false
}

func (g *gen) provableLE(a, b sym) bool {
	if a.kind == symUnknown || b.kind == symUnknown {
		return false
	}
	if a.kind == symConst && b.kind == symConst {
		return a.add <= b.add
	}
	if a.kind == symNamed && b.kind == symNamed && a.name == b.name {
		return a.add <= b.add
	}
	if a.kind == symConst && b.kind == symNamed && g.nonneg[b.name] && a.add <= b.add {
		return true
	}
	return false
}

func (g *gen) provableLT(a, b sym) bool {
	if a.kind == symConst && b.kind == symConst {
		return a.add < b.add
	}
	if a.kind == symConst && b.kind == symNamed && g.nonneg[b.name] && a.add < b.add {
		return true
	}
	if a.kind == symNamed && b.kind == symNamed && a.name == b.name && a.add < b.add {
		return true
	}
	return false
}

func assignedAfter(root *ast.Block, let *ast.LetStmt, name string) bool {
	seen := false
	bad := false
	var walk func(stmts []ast.Stmt)
	walk = func(stmts []ast.Stmt) {
		for _, s := range stmts {
			if ls, ok := s.(*ast.LetStmt); ok && ls == let {
				seen = true
			}
			if seen && writes(s, name) {
				bad = true
			}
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
			}
		}
	}
	walk(root.Stmts)
	return bad
}

func writes(s ast.Stmt, name string) bool {
	switch s := s.(type) {
	case *ast.AssignStmt:
		id, ok := s.Target.(*ast.Ident)
		return ok && id.Name == name
	case *ast.ForStmt:
		return s.Name == name
	case *ast.LetStmt:
		return s.Name == name
	default:
		return false
	}
}
