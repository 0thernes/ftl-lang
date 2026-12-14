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
	return GenerateDebug(f, info, false)
}

func GenerateDebug(f *ast.File, info *check.Info, debug bool) string {
	g := &gen{info: info, f: f, debug: debug}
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

	fn       *ast.FuncDecl
	region   int
	nonneg   map[string]bool
	collLen  map[string]sym
	lens     map[string]sym
	ranges   []loopRange
	extras   map[string]string
	defers   [][]ast.Stmt
	debug    bool
	captured map[string]bool
	capFn    string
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
	g.b.WriteString(regionPrelude)
	g.b.WriteString(positPrelude)
	g.b.WriteString(lifePrelude)
	g.b.WriteString(simdPrelude)
	g.b.WriteByte('\n')
}

func (g *gen) emitStructs() {
	g.extras = map[string]string{}
	for _, s := range g.f.Structs {
		attr := ""
		if s.Packed {
			attr += " __attribute__((packed))"
		}
		if s.Align > 0 {
			attr += fmt.Sprintf(" __attribute__((aligned(%d)))", s.Align)
		}
		fmt.Fprintf(&g.b, "typedef struct%s {\n", attr)
		st := g.info.Structs[s.Name]
		for i, field := range st.Fields {
			bits := ""
			if i < len(s.Fields) && s.Fields[i].Bits > 0 {
				bits = fmt.Sprintf(" : %d", s.Fields[i].Bits)
			}
			fmt.Fprintf(&g.b, "    %s %s%s;\n", g.ctype(field.Type), field.Name, bits)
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
	for _, cn := range g.f.Consts {
		fmt.Fprintf(&g.b, "static const %s v_%s = %s;\n", g.ctype(g.typ(cn.Value)), cn.Name, g.expr(cn.Value))
	}
	if len(g.f.Consts) > 0 {
		g.b.WriteByte('\n')
	}
	g.emitCaptures()
	g.emitEnums()
	for _, fn := range g.f.Funcs {
		if len(fn.TypeParams) > 0 {
			continue
		}
		fmt.Fprintf(&g.b, "%s;\n", g.signature(fn))
		if fn.Swap && fn.Body != nil {
			fmt.Fprintf(&g.b, "%s;\n", g.slotDecl(fn))
		}
	}
	g.b.WriteByte('\n')
}

func (g *gen) emitCaptures() {
	for name, caps := range g.info.Captures {
		if len(caps) == 0 {
			continue
		}
		fmt.Fprintf(&g.b, "typedef struct {\n")
		for _, c := range caps {
			fmt.Fprintf(&g.b, "    %s %s;\n", g.ctype(c.Type), c.Name)
		}
		fmt.Fprintf(&g.b, "} FtlEnv_%s;\n\n", name)
	}
}

func (g *gen) emitEnums() {
	for _, e := range g.f.Enums {
		fmt.Fprintf(&g.b, "typedef struct {\n    int tag;\n    union {\n")
		any := false
		for _, v := range e.Variants {
			pt, ok := g.info.EnumPayload[e.Name+"."+v.Name]
			if !ok {
				continue
			}
			any = true
			fmt.Fprintf(&g.b, "        %s %s;\n", g.ctype(pt), v.Name)
		}
		if !any {
			g.b.WriteString("        char _unused;\n")
		}
		fmt.Fprintf(&g.b, "    } u;\n} FtlE_%s;\n\n", e.Name)
	}
}

func fname(fn *ast.FuncDecl) string {
	if fn.Receiver != nil {
		if nt, ok := fn.Receiver.Type.(*ast.NamedType); ok {
			return nt.Name + "_" + fn.Name
		}
	}
	return fn.Name
}

func (g *gen) signature(fn *ast.FuncDecl) string {
	ret := g.ctype(g.info.Results[fn])
	var params []string
	if len(g.info.Captures[fn.Name]) > 0 {
		params = append(params, "void *ftl_env")
	}
	idx := 0
	if fn.Receiver != nil {
		params = append(params, g.paramDecl(g.info.Params[fn][0], "v_"+fn.Receiver.Name))
		idx = 1
	}
	for _, p := range fn.Params {
		params = append(params, g.paramDecl(g.info.Params[fn][idx], "v_"+p.Name))
		idx++
	}
	if len(params) == 0 {
		params = append(params, "void")
	}
	kw := "static"
	name := "ftlu_" + fname(fn)
	if fn.Extern {
		kw = "extern"
		name = fn.Name
	}
	if fn.Swap && !fn.Extern {
		name = "ftlu_" + fname(fn) + "_impl"
	}
	return fmt.Sprintf("%s %s %s(%s)", kw, ret, name, strings.Join(params, ", "))
}

func (g *gen) slotDecl(fn *ast.FuncDecl) string {
	ret := g.ctype(g.info.Results[fn])
	var params []string
	idx := 0
	if fn.Receiver != nil {
		params = append(params, g.ctype(g.info.Params[fn][0]))
		idx = 1
	}
	for range fn.Params {
		params = append(params, g.ctype(g.info.Params[fn][idx]))
		idx++
	}
	if len(params) == 0 {
		params = []string{"void"}
	}
	return fmt.Sprintf("static %s (*ftl_slot_%s)(%s)", ret, fname(fn), strings.Join(params, ", "))
}

func (g *gen) emitFunc(fn *ast.FuncDecl) {
	if len(fn.TypeParams) > 0 || fn.Extern || fn.Body == nil {
		return
	}
	g.fn = fn
	g.region = 0
	g.captured = nil
	g.capFn = ""
	if caps := g.info.Captures[fn.Name]; len(caps) > 0 {
		g.captured = map[string]bool{}
		g.capFn = fn.Name
		for _, c := range caps {
			g.captured[c.Name] = true
		}
	}
	g.nonneg = map[string]bool{}
	g.collLen = map[string]sym{}
	g.lens = map[string]sym{}
	g.ranges = nil
	g.analyze(fn)
	fmt.Fprintf(&g.b, "%s {\n", g.signature(fn))
	g.ind = 1
	if fn.HasEnergy {
		g.line("ftl_energy_charge(%d);", fn.Energy)
	}
	g.block(fn.Body)
	switch g.info.Results[fn].String() {
	case "int", "i32", "i8", "i16", "u8", "u16", "u32", "u64", "bool", "f32", "f64":
		g.line("return 0;")
	}
	g.ind = 0
	g.b.WriteString("}\n\n")
}

func (g *gen) emitMain() {
	main := g.info.Main
	g.b.WriteString("int main(int argc, char **argv) {\n")
	g.b.WriteString("    FtlStr *ftl_argv_buf = (FtlStr *)ftl_alloc(argc, sizeof(FtlStr));\n")
	g.b.WriteString("    for (int ftl_i = 0; ftl_i < argc; ftl_i++) {\n")
	g.b.WriteString("        ftl_argv_buf[ftl_i].ptr = argv[ftl_i];\n")
	g.b.WriteString("        ftl_argv_buf[ftl_i].len = (int64_t)strlen(argv[ftl_i]);\n")
	g.b.WriteString("    }\n")
	g.b.WriteString("    ftl_argv_slice.ptr = ftl_argv_buf;\n")
	g.b.WriteString("    ftl_argv_slice.len = argc;\n")
	for _, fn := range g.f.Funcs {
		if fn.Swap && fn.Body != nil {
			fmt.Fprintf(&g.b, "    ftl_slot_%s = ftlu_%s_impl;\n", fname(fn), fname(fn))
		}
	}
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
	g.defers = append(g.defers, nil)
	for _, s := range b.Stmts {
		if d, ok := s.(*ast.DeferStmt); ok {
			g.defers[len(g.defers)-1] = append(g.defers[len(g.defers)-1], d.Body)
			continue
		}
		g.stmt(s)
	}
	g.flushDefers()
}

func (g *gen) flushDefers() {
	if len(g.defers) == 0 {
		return
	}
	top := g.defers[len(g.defers)-1]
	g.defers = g.defers[:len(g.defers)-1]
	for i := len(top) - 1; i >= 0; i-- {
		g.stmt(top[i])
	}
}

func (g *gen) runAllDefers() {
	for i := len(g.defers) - 1; i >= 0; i-- {
		ds := g.defers[i]
		for j := len(ds) - 1; j >= 0; j-- {
			g.stmt(ds[j])
		}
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
		g.emitReturn(s.Value)
	case *ast.ExprStmt:
		g.line("%s;", g.expr(s.X))
	case *ast.MatchStmt:
		g.matchStmt(s)
	case *ast.DeferStmt:
		g.defers[len(g.defers)-1] = append(g.defers[len(g.defers)-1], s.Body)
	case *ast.RegionStmt:
		budget := "0"
		if s.Budget != nil {
			budget = g.expr(s.Budget)
		}
		g.line("ftl_region_enter(%s);", budget)
		g.region++
		g.block(s.Body)
		g.region--
		g.line("ftl_region_leave();")
	}
}

func (g *gen) leaveRegions() {
	for i := 0; i < g.region; i++ {
		g.line("ftl_region_leave();")
	}
}

func (g *gen) emitReturn(v ast.Expr) {
	if v == nil {
		g.runAllDefers()
		g.leaveRegions()
		g.line("return;")
		return
	}
	tmp := g.fresh()
	g.line("%s %s = %s;", g.ctype(g.typ(v)), tmp, g.expr(v))
	g.runAllDefers()
	g.leaveRegions()
	g.line("return %s;", tmp)
}

func (g *gen) matchStmt(s *ast.MatchStmt) {
	scrut := g.expr(s.Scrut)
	tmp := g.fresh()
	g.line("%s %s = %s;", g.ctype(g.typ(s.Scrut)), tmp, scrut)
	en := g.typ(s.Scrut).(check.BasicEnum)
	g.line("switch (%s.tag) {", tmp)
	for _, arm := range s.Arms {
		if arm.Variant == "_" {
			g.line("default: {")
		} else {
			idx := g.variantIndex(en.Name, arm.Variant)
			g.line("case %d: {", idx)
		}
		g.ind++
		if arm.Bind != "" {
			pt := g.info.EnumPayload[en.Name+"."+arm.Variant]
			g.line("%s v_%s = %s.u.%s;", g.ctype(pt), arm.Bind, tmp, arm.Variant)
		}
		g.block(arm.Body)
		g.line("break;")
		g.ind--
		g.line("}")
	}
	g.line("}")
}

func (g *gen) variantIndex(enum, name string) int {
	for _, e := range g.f.Enums {
		if e.Name != enum {
			continue
		}
		for i, v := range e.Variants {
			if v.Name == name {
				return i
			}
		}
	}
	return 0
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
	if ft, ok := typ.(check.FuncT); ok {
		g.line("%s;", g.funcVar(ft, name, g.expr(s.Value)))
		return
	}
	g.line("%s %s = %s;", g.ctype(typ), name, g.expr(s.Value))
}

func (g *gen) paramDecl(t check.Type, name string) string {
	if ft, ok := t.(check.FuncT); ok {
		return g.funcVar(ft, name, "")
	}
	return g.ctype(t) + " " + name
}

func (g *gen) funcVar(t check.FuncT, name, init string) string {
	ret := "void"
	if t.Result != nil && t.Result.String() != "void" {
		ret = g.ctype(t.Result)
	}
	var ps []string
	for _, p := range t.Params {
		ps = append(ps, g.ctype(p))
	}
	if len(ps) == 0 {
		ps = []string{"void"}
	}
	if init == "" {
		return fmt.Sprintf("%s (*%s)(%s)", ret, name, strings.Join(ps, ", "))
	}
	return fmt.Sprintf("%s (*%s)(%s) = %s", ret, name, strings.Join(ps, ", "), init)
}

func (g *gen) make(name string, typ check.Type, m *ast.MakeExpr, stack bool) {
	sl := typ.(check.Slice)
	n := g.fresh()
	g.line("int64_t %s = ftl_len(%s);", n, g.expr(m.Len))
	elem := g.ctype(sl.Elem)
	if g.region > 0 {
		mem := g.fresh()
		g.line("%s *%s = (%s *)ftl_region_alloc(%s, sizeof(%s));", elem, mem, elem, n, elem)
		g.line("%s %s = { %s, %s };", g.ctype(typ), name, mem, n)
		return
	}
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
		if g.captured != nil && g.captured[e.Name] {
			return fmt.Sprintf("((FtlEnv_%s *)ftl_env)->%s", g.capFn, e.Name)
		}
		return "v_" + e.Name
	case *ast.IntLit:
		s := fmt.Sprintf("%d", e.Val)
		if e.Val > 2147483647 || e.Val < -2147483648 {
			s = fmt.Sprintf("%dLL", e.Val)
		}
		switch g.typeName(e) {
		case "trit":
			return fmt.Sprintf("ftl_trit_clamp(%s)", s)
		case "posit16":
			return fmt.Sprintf("ftl_posit16_from_i32((int32_t)(%s))", s)
		case "q16":
			return fmt.Sprintf("ftl_q16_from_i64(%s)", s)
		}
		return s
	case *ast.StrLit:
		return fmt.Sprintf("((FtlStr){%s, %d})", quote(e.Val), len(e.Val))
	case *ast.BoolLit:
		if e.Val {
			return "true"
		}
		return "false"
	case *ast.FloatLit:
		s := fmt.Sprintf("%.17g", e.Val)
		switch g.typeName(e) {
		case "posit16":
			return fmt.Sprintf("ftl_posit16_from_f64(%s)", s)
		case "q16":
			return fmt.Sprintf("ftl_q16_from_f64(%s)", s)
		}
		return s
	case *ast.CharLit:
		return fmt.Sprintf("((uint8_t)%d)", e.Val)
	case *ast.Unary:
		if e.Op == "-" {
			switch g.typeName(e.X) {
			case "trit":
				return fmt.Sprintf("ftl_trit_neg(%s)", g.expr(e.X))
			case "posit16":
				return fmt.Sprintf("ftl_posit16_neg(%s)", g.expr(e.X))
			case "q16":
				return fmt.Sprintf("ftl_qneg(%s)", g.expr(e.X))
			}
		}
		return fmt.Sprintf("(%s%s)", e.Op, g.expr(e.X))
	case *ast.Binary:
		return g.binary(e)
	case *ast.BitSlice:
		return g.bitSlice(e)
	case *ast.TupleLit:
		return g.tupleLit(e)
	case *ast.Lambda:
		name := fmt.Sprintf("lambda_%d_%d", e.P.Line, e.P.Col)
		caps := g.info.Captures[name]
		if len(caps) == 0 {
			return fmt.Sprintf("(&ftlu_%s)", name)
		}
		tmp := g.fresh()
		g.line("FtlEnv_%s *%s = (FtlEnv_%s *)malloc(sizeof(FtlEnv_%s));", name, tmp, name, name)
		for _, c := range caps {
			g.line("%s->%s = v_%s;", tmp, c.Name, c.Name)
		}
		return fmt.Sprintf("((FtlClo){.fn=(void *)&ftlu_%s, .env=%s})", name, tmp)
	case *ast.MethodCall:
		args := []string{g.expr(e.Recv)}
		for _, a := range e.Args {
			args = append(args, g.expr(a))
		}
		return fmt.Sprintf("ftlu_%s(%s)", e.Name, strings.Join(args, ", "))
	case *ast.Cast:
		return g.cast(e)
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
	if _, ok := g.typ(e.X).(check.Tuple); ok {
		return fmt.Sprintf("(%s).f%s", g.expr(e.X), e.Name)
	}
	return fmt.Sprintf("(%s).%s", g.expr(e.X), e.Name)
}

func (g *gen) binary(e *ast.Binary) string {
	l := g.expr(e.L)
	r := g.expr(e.R)
	if s := g.lifeBinary(e, l, r); s != "" {
		return s
	}
	ts := g.typ(e).String()
	if !g.debug && (e.Op == "+" || e.Op == "-" || e.Op == "*") && integralName(ts) {
		return fmt.Sprintf("((%s)((%s)(%s) %s (%s)(%s)))", cSigned(ts), cUnsigned(ts), l, e.Op, cUnsigned(ts), r)
	}
	if e.Op == "<<" || e.Op == ">>" {
		bits := widthBits(ts)
		return fmt.Sprintf("((%s)((%s)(%s) %s (%s & %d)))", cSigned(ts), cUnsigned(ts), l, e.Op, r, bits-1)
	}
	return fmt.Sprintf("(%s %s %s)", l, e.Op, r)
}

func (g *gen) bitSlice(e *ast.BitSlice) string {
	return fmt.Sprintf("((%s)(((uint64_t)(%s) >> (%s)) & ((%s) == 63 ? ~(uint64_t)0 : (((uint64_t)1 << ((%s) - (%s) + 1)) - 1))))",
		g.ctype(g.typ(e)), g.expr(e.X), g.expr(e.Lo), g.expr(e.Hi), g.expr(e.Hi), g.expr(e.Lo))
}

func (g *gen) tupleLit(e *ast.TupleLit) string {
	name := g.ctype(g.typ(e))
	var b strings.Builder
	fmt.Fprintf(&b, "(%s){", name)
	for i, el := range e.Elems {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, ".f%d = %s", i, g.expr(el))
	}
	b.WriteByte('}')
	return b.String()
}

func integralName(s string) bool {
	switch s {
	case "int", "i64", "i32", "i16", "i8", "u64", "u32", "u16", "u8":
		return true
	default:
		return false
	}
}

func cSigned(s string) string {
	switch s {
	case "i8", "u8":
		return "int8_t"
	case "i16", "u16":
		return "int16_t"
	case "i32", "u32":
		return "int32_t"
	default:
		return "int64_t"
	}
}

func cUnsigned(s string) string {
	switch s {
	case "i8", "u8":
		return "uint8_t"
	case "i16", "u16":
		return "uint16_t"
	case "i32", "u32":
		return "uint32_t"
	default:
		return "uint64_t"
	}
}

func satLimits(s string) (string, string) {
	switch s {
	case "i8":
		return "-128", "127"
	case "i16":
		return "-32768", "32767"
	case "i32":
		return "(-2147483647-1)", "2147483647"
	case "u8":
		return "0", "255"
	case "u16":
		return "0", "65535"
	case "u32":
		return "0", "4294967295LL"
	default:
		return "((-9223372036854775807LL)-1)", "9223372036854775807LL"
	}
}

func widthBits(s string) int {
	switch s {
	case "i8", "u8":
		return 8
	case "i16", "u16":
		return 16
	case "i32", "u32":
		return 32
	default:
		return 64
	}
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

func (g *gen) closureCall(e *ast.Call, cl check.Closure) string {
	cal := g.expr(e.Callee)
	ret := "void"
	if cl.Fn.Result != nil && cl.Fn.Result.String() != "void" {
		ret = g.ctype(cl.Fn.Result)
	}
	ps := []string{"void *"}
	for _, p := range cl.Fn.Params {
		ps = append(ps, g.ctype(p))
	}
	args := []string{cal + ".env"}
	for _, a := range e.Args {
		args = append(args, g.expr(a))
	}
	return fmt.Sprintf("((%s (*)(%s))(%s.fn))(%s)", ret, strings.Join(ps, ", "), cal, strings.Join(args, ", "))
}

func (g *gen) call(e *ast.Call) string {
	if e.Callee != nil {
		if cl, ok := g.typ(e.Callee).(check.Closure); ok {
			return g.closureCall(e, cl)
		}
		var args []string
		for _, a := range e.Args {
			args = append(args, g.expr(a))
		}
		return fmt.Sprintf("((%s)(%s))", g.expr(e.Callee), strings.Join(args, ", "))
	}
	if en, idx, payload := g.variantOf(e.Func); en != "" {
		if !payload {
			return fmt.Sprintf("(FtlE_%s){%d}", en, idx)
		}
		return fmt.Sprintf("(FtlE_%s){%d, .u.%s = %s}", en, idx, e.Func, g.expr(e.Args[0]))
	}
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
	case "free":
		if _, ok := g.typ(e.Args[0]).(check.Slice); ok {
			return fmt.Sprintf("free((%s).ptr)", g.expr(e.Args[0]))
		}
		return fmt.Sprintf("free(%s)", g.expr(e.Args[0]))
	case "region_left":
		return "ftl_region_left()"
	case "region_fit":
		return fmt.Sprintf("ftl_region_fit(%s)", g.expr(e.Args[0]))
	case "cap_open":
		return fmt.Sprintf("ftl_cap_open(%s)", g.expr(e.Args[0]))
	case "cap_narrow":
		return fmt.Sprintf("ftl_cap_narrow(%s)", g.expr(e.Args[0]))
	case "cap_spend":
		return fmt.Sprintf("ftl_cap_spend(%s)", g.expr(e.Args[0]))
	case "cap_left":
		return "ftl_cap_left()"
	case "cap_ceiling":
		return "ftl_cap_ceiling()"
	case "checkpoint":
		return fmt.Sprintf("ftl_checkpoint(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "dot_i8":
		return fmt.Sprintf("ftl_dot_i8(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "dot_i8_isa":
		return fmt.Sprintf("ftl_dot_i8_isa(%s, %s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]))
	case "dot_i8_threads":
		return fmt.Sprintf("ftl_dot_i8_threads(%s, %s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]))
	case "cpu_count":
		return "ftl_cpu_count()"
	case "genome":
		return fmt.Sprintf("ftl_genome_from_str(%s)", g.expr(e.Args[0]))
	case "mutate":
		return fmt.Sprintf("ftl_mutate(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "crossover":
		return fmt.Sprintf("ftl_crossover(%s, %s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]))
	case "genome_bit":
		return fmt.Sprintf("ftl_genome_bit(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "philox":
		args := make([]string, len(e.Args))
		for i, a := range e.Args {
			args[i] = "(uint32_t)(" + g.expr(a) + ")"
		}
		return "((int64_t)ftl_philox_u32(" + strings.Join(args, ", ") + "))"
	case "entropy":
		return "ftl_entropy()"
	case "energy_limit":
		return fmt.Sprintf("ftl_energy_limit(%s)", g.expr(e.Args[0]))
	case "energy_left":
		return "ftl_energy_read()"
	case "ledger_pool":
		return fmt.Sprintf("ftl_ledger_pool(%s)", g.expr(e.Args[0]))
	case "ledger_ok":
		return "ftl_ledger_ok()"
	case "world_init":
		return fmt.Sprintf("ftl_world_init(%s)", g.expr(e.Args[0]))
	case "world_ticks":
		return fmt.Sprintf("ftl_world_ticks(%s)", g.expr(e.Args[0]))
	case "world_hash":
		return "ftl_world_hash()"
	case "milestone":
		return fmt.Sprintf("ftl_milestone(%s)", g.expr(e.Args[0]))
	case "swap":
		a := e.Args[0].(*ast.Ident).Name
		b := e.Args[1].(*ast.Ident).Name
		return fmt.Sprintf("(__atomic_store_n(&ftl_slot_%s, ftlu_%s_impl, __ATOMIC_SEQ_CST), 0)", a, b)
	case "substrate":
		return fmt.Sprintf("({ FtlSubResult _sr = ftl_substrate_call(%s, %s, %s, %s, %s); (FtlTup_int_int){_sr.status, _sr.result}; })",
			g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]), g.expr(e.Args[3]), g.expr(e.Args[4]))
	case "fail":
		return fmt.Sprintf("ftl_fail(%s)", g.expr(e.Args[0]))
	case "popcount":
		return fmt.Sprintf("(int64_t)__builtin_popcountll((uint64_t)(%s))", g.expr(e.Args[0]))
	case "clz":
		return fmt.Sprintf("(int64_t)__builtin_clzll((uint64_t)(%s))", g.expr(e.Args[0]))
	case "ctz":
		return fmt.Sprintf("(int64_t)__builtin_ctzll((uint64_t)(%s))", g.expr(e.Args[0]))
	case "rotl":
		return fmt.Sprintf("((%s)ftl_rotl((uint64_t)(%s), (uint64_t)(%s), %d))", g.ctype(g.typ(e)), g.expr(e.Args[0]), g.expr(e.Args[1]), widthBits(g.typ(e).String()))
	case "rotr":
		return fmt.Sprintf("((%s)ftl_rotr((uint64_t)(%s), (uint64_t)(%s), %d))", g.ctype(g.typ(e)), g.expr(e.Args[0]), g.expr(e.Args[1]), widthBits(g.typ(e).String()))
	case "sat_add":
		lo, hi := satLimits(g.typ(e).String())
		return fmt.Sprintf("((%s)ftl_sat_add((int64_t)(%s), (int64_t)(%s), %s, %s))", g.ctype(g.typ(e)), g.expr(e.Args[0]), g.expr(e.Args[1]), lo, hi)
	case "env":
		return fmt.Sprintf("ftl_env(%s)", g.expr(e.Args[0]))
	case "str_concat":
		return fmt.Sprintf("ftl_str_concat(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "cstr":
		return fmt.Sprintf("ftl_cstr(%s)", g.expr(e.Args[0]))
	case "vec4i32":
		return fmt.Sprintf("((FtlV4){%s, %s, %s, %s})", g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]), g.expr(e.Args[3]))
	case "lane":
		return fmt.Sprintf("ftl_lane4(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "map_new":
		return "ftl_map_new()"
	case "map_set":
		return fmt.Sprintf("ftl_map_set(%s, %s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]), g.expr(e.Args[2]))
	case "map_get":
		return fmt.Sprintf("ftl_map_get(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "map_has":
		return fmt.Sprintf("ftl_map_has(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "thread_spawn":
		return fmt.Sprintf("ftl_thread_spawn(%s)", g.expr(e.Args[0]))
	case "thread_join":
		return fmt.Sprintf("ftl_thread_join(%s)", g.expr(e.Args[0]))
	case "chan_new":
		return "ftl_chan_new()"
	case "chan_send":
		return fmt.Sprintf("ftl_chan_send(%s, %s)", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "chan_recv":
		return fmt.Sprintf("ftl_chan_recv(%s)", g.expr(e.Args[0]))
	case "alloc_raw":
		return fmt.Sprintf("ftl_alloc(%s, 1)", g.expr(e.Args[0]))
	case "free_raw":
		return fmt.Sprintf("free(%s)", g.expr(e.Args[0]))
	case "store_u8":
		return fmt.Sprintf("((uint8_t*)(%s))[0] = %s", g.expr(e.Args[0]), g.expr(e.Args[1]))
	case "load_u8":
		return fmt.Sprintf("((uint8_t*)(%s))[0]", g.expr(e.Args[0]))
	default:
		var args []string
		for _, a := range e.Args {
			args = append(args, g.expr(a))
		}
		return fmt.Sprintf("%s(%s)", g.callName(e.Func), strings.Join(args, ", "))
	}
}

func (g *gen) callName(name string) string {
	for _, fn := range g.f.Funcs {
		if fn.Name == name && fn.Extern {
			return name
		}
		if fn.Name == name && fn.Swap {
			slot := "ftl_slot_" + fname(fn)
			return "((__typeof__(" + slot + "))__atomic_load_n(&" + slot + ", __ATOMIC_ACQUIRE))"
		}
	}
	return "ftlu_" + name
}

func (g *gen) variantOf(name string) (string, int, bool) {
	for _, e := range g.f.Enums {
		for i, v := range e.Variants {
			if v.Name == name {
				return e.Name, i, v.Type != nil
			}
		}
	}
	return "", 0, false
}

func (g *gen) printCall(e *ast.Call) string {
	arg := g.expr(e.Args[0])
	s := g.typ(e.Args[0]).String()
	name := "int"
	expr := arg
	switch s {
	case "bool":
		name = "bool"
	case "str":
		name = "str"
	case "f32", "f64":
		name = "f64"
		expr = "(double)(" + arg + ")"
	case "u8", "u16", "u32", "u64":
		name = "u64"
		expr = "(uint64_t)(" + arg + ")"
	case "i8", "i16", "i32", "int", "i64", "trit":
		name = "int"
		expr = "(int64_t)(" + arg + ")"
	case "posit16":
		return fmt.Sprintf("ftl_println_posit(%s)", arg)
	case "q16":
		return fmt.Sprintf("ftl_println_q16(%s)", arg)
	case "genome":
		return fmt.Sprintf("ftl_println_genome(%s)", arg)
	}
	if e.Func == "print" {
		return fmt.Sprintf("ftl_print_%s(%s)", name, expr)
	}
	return fmt.Sprintf("ftl_println_%s(%s)", name, expr)
}

func (g *gen) typ(e ast.Expr) check.Type {
	return g.info.Exprs[e].T
}

func (g *gen) ctype(t check.Type) string {
	switch t := t.(type) {
	case check.Basic:
		switch t.String() {
		case "int", "untyped int", "i64":
			return "int64_t"
		case "i8":
			return "int8_t"
		case "i16":
			return "int16_t"
		case "i32":
			return "int32_t"
		case "u8":
			return "uint8_t"
		case "u16":
			return "uint16_t"
		case "u32":
			return "uint32_t"
		case "u64":
			return "uint64_t"
		case "f32":
			return "float"
		case "f64", "untyped float":
			return "double"
		case "bool":
			return "bool"
		case "str":
			return "FtlStr"
		case "rawptr":
			return "void*"
		case "vec4i32":
			return "FtlV4"
		case "trit":
			return "int8_t"
		case "posit16":
			return "uint16_t"
		case "q16":
			return "int32_t"
		case "genome":
			return "FtlGenome"
		case "void":
			return "void"
		}
	case check.Slice:
		return g.sliceName(t.Elem)
	case check.Struct:
		return "FtlS_" + t.Name
	case check.Tuple:
		return g.tupleName(t)
	case check.FuncT:
		return g.funcPtr(t)
	case check.BasicEnum:
		return "FtlE_" + t.Name
	case check.Closure:
		return "FtlClo"
	}
	return "int64_t"
}

func (g *gen) tupleName(t check.Tuple) string {
	name := "FtlTup"
	for _, e := range t.Elems {
		name += "_" + strings.ReplaceAll(e.String(), " ", "")
	}
	if _, ok := g.extras[name]; !ok && g.extras != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "typedef struct {\n")
		for i, e := range t.Elems {
			fmt.Fprintf(&b, "    %s f%d;\n", g.ctype(e), i)
		}
		fmt.Fprintf(&b, "} %s;\n", name)
		g.extras[name] = b.String()
	}
	return name
}

func (g *gen) funcPtr(t check.FuncT) string {
	ret := "void"
	if t.Result != nil && t.Result.String() != "void" {
		ret = g.ctype(t.Result)
	}
	var ps []string
	for _, p := range t.Params {
		ps = append(ps, g.ctype(p))
	}
	if len(ps) == 0 {
		ps = []string{"void"}
	}
	return fmt.Sprintf("%s (*)(%s)", ret, strings.Join(ps, ", "))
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
	case "i8":
		return "FtlSlice_i8"
	case "i16", "u8", "u16", "u32", "u64", "f32", "f64":
		// fall through to the generated typedef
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
	if g.debug {
		return false
	}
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
