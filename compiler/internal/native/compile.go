package native

import (
	"encoding/binary"
	"fmt"

	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/check"
)

// Compile lowers a checked program to a Linux x86-64 ELF executable.
// The native backend widens integer array elements to 8 bytes and
// supports the straight-line, loop, call, slice, and string subset
// used by the Levenshtein, Fibonacci, and loops programs. Other
// constructs return an error naming what is missing.
func Compile(f *ast.File, info *check.Info) ([]byte, error) {
	if err := supported(f); err != nil {
		return nil, err
	}
	p := newBuf()
	c := &comp{f: f, info: info, p: p, slot: map[string]int{}, dataLab: map[string]int{}}
	c.emitGlobals()
	c.emitStart()
	c.emitRuntime()
	c.emitHarness()
	for _, fn := range f.Funcs {
		if fn.Body == nil || fn.Extern || len(fn.TypeParams) > 0 {
			continue
		}
		if err := c.emitFunc(fn); err != nil {
			return nil, err
		}
	}
	dataAt := len(p.b)
	p.b = append(p.b, c.data...)
	for name, off := range c.dataLab {
		p.labels[name] = dataAt + off
	}
	if err := p.patch(0x400080); err != nil {
		return nil, err
	}
	return elfImage(p.b), nil
}

// CompilePE writes a Windows x86-64 PE that runs the same integer subset.
// The process exit status is main's return value. println, files, and the
// Levenshtein harness stay on the C backend (MinGW on Windows).
func CompilePE(f *ast.File, info *check.Info) ([]byte, error) {
	if err := supported(f); err != nil {
		return nil, err
	}
	p := newBuf()
	c := &comp{f: f, info: info, p: p, slot: map[string]int{}, dataLab: map[string]int{}, win: true}
	c.emitGlobals()
	c.emitStart()
	c.emitRuntime()
	for _, fn := range f.Funcs {
		if fn.Body == nil || fn.Extern || len(fn.TypeParams) > 0 {
			continue
		}
		if err := c.emitFunc(fn); err != nil {
			return nil, err
		}
	}
	imp, iatOff, idtOff := kernel32Exit(0) // RVAs filled after we know the offset
	impAt := len(p.b) + len(c.data)
	imp, iatOff, idtOff = kernel32Exit(0x1000 + impAt)
	c.dataLab["iat_ExitProcess"] = len(c.data) + iatOff
	c.data = append(c.data, imp...)
	dataAt := len(p.b)
	p.b = append(p.b, c.data...)
	for name, off := range c.dataLab {
		p.labels[name] = dataAt + off
	}
	const imageBase = 0x140000000
	if err := p.patch(imageBase + 0x1000); err != nil {
		return nil, err
	}
	entry := p.labels["_start"]
	return peImage(p.b, entry, 0x1000+impAt+idtOff), nil
}

type comp struct {
	f        *ast.File
	info     *check.Info
	p        *buf
	fn       *ast.FuncDecl
	slot     map[string]int
	nslot    int
	tempBase int
	temp     int
	frame    int
	lab      int
	data     []byte
	dataLab  map[string]int
	win      bool
}

func (c *comp) fresh() string {
	c.lab++
	return fmt.Sprintf("L%d", c.lab)
}

func (c *comp) intern(s string) string {
	name := fmt.Sprintf("S%d", len(c.dataLab))
	c.dataLab[name] = len(c.data)
	c.data = append(c.data, []byte(s)...)
	c.data = append(c.data, 0)
	return name
}

func (c *comp) disp(name string) int { return -16 * (c.slot[name] + 1) }

func (c *comp) isPairType(t check.Type) bool {
	if t == nil {
		return false
	}
	if t.String() == "str" {
		return true
	}
	_, ok := t.(check.Slice)
	return ok
}

func (c *comp) isPairExpr(e ast.Expr) bool {
	if e == nil || c.info == nil {
		return false
	}
	tv, ok := c.info.Exprs[e]
	if !ok {
		return false
	}
	return c.isPairType(tv.T)
}

func (c *comp) emitGlobals() {
	// Process argc/argv captured in _start. Two qwords, little-endian.
	c.dataLab["g_argc"] = len(c.data)
	c.data = append(c.data, make([]byte, 16)...)
	c.dataLab["g_argv"] = c.dataLab["g_argc"] + 8
}

func (c *comp) emitStart() {
	c.p.label("_start")
	if c.win {
		// Windows entry: align the stack, call main with the System V
		// convention used by the rest of this image, then ExitProcess.
		c.p.u8(0x48)
		c.p.u8(0x83)
		c.p.u8(0xec)
		c.p.u8(0x28)
		c.p.call("fn_main")
		c.p.u8(0x48)
		c.p.u8(0x89)
		c.p.u8(0xc1) // mov rcx, rax
		c.p.u8(0xff)
		c.p.u8(0x15)
		c.p.rel32("iat_ExitProcess")
		return
	}
	// Linux entry: [rsp] = argc, [rsp+8] = argv[0].
	c.p.movRaxAtRsp()
	c.p.leaRdxRsp8()
	c.p.movRegLabel(rcx, "g_argc")
	c.p.movAtRcxRax()
	c.p.movRegLabel(rcx, "g_argv")
	c.p.movRegReg(rax, rdx)
	c.p.movAtRcxRax()
	c.p.call("fn_main")
	// main's value is the process status, so the parity manifest can
	// compare C, the interpreter, the JIT, and this ELF.
	c.p.movRegReg(rdi, rax)
	c.p.movRegImm(rax, 60)
	c.p.syscall()
}

func (c *comp) emitRuntime() {
	// rt_alloc(rdi=count, rsi=elem) -> rax ptr, rdx count. Anonymous mmap.
	c.p.label("rt_alloc")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.movRegReg(rax, rdi)
	c.p.imulRR(rax, rsi)
	c.p.movRegReg(rsi, rax)
	c.p.pushReg(rdi)
	c.p.movRegImm(rax, 9)
	c.p.xorRR(rdi, rdi)
	c.p.movRegImm(rdx, 3)
	c.p.movRegImm(r10, 0x22)
	c.p.movRegImm(r8, -1)
	c.p.xorRR(r9, r9)
	c.p.syscall()
	c.p.popReg(rdx)
	c.p.popRbp()
	c.p.ret()

	c.p.label("rt_println")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.subRsp(64)
	c.p.movRegReg(rax, rdi)
	c.p.movRegImm(r9, 0)
	c.p.movRegImm(r8, 0)
	c.p.testRax()
	pos := c.fresh()
	c.p.jcc(0x8d, pos) // jge
	c.p.movRegImm(r8, 1)
	c.p.negRax()
	c.p.label(pos)
	c.p.movRegReg(r10, rbp)
	c.p.dec(r10)
	loop := c.fresh()
	done := c.fresh()
	c.p.label(loop)
	c.p.xorRR(rdx, rdx)
	c.p.movRegImm(rcx, 10)
	c.p.divRcx()
	c.p.u8(0x48) // add rdx, '0' : 48 83 c2 30
	c.p.u8(0x83)
	c.p.u8(0xc2)
	c.p.u8('0')
	c.p.movByteRdxToR10()
	c.p.dec(r10)
	c.p.inc(r9)
	c.p.testRax()
	c.p.jcc(0x85, loop) // jnz
	c.p.testReg(r8)
	c.p.jcc(0x84, done) // jz
	c.p.movByteR10Imm('-')
	c.p.dec(r10)
	c.p.inc(r9)
	c.p.label(done)
	c.p.inc(r10)
	c.p.movRegReg(rsi, r10)
	c.p.movRegReg(rdx, r9)
	c.p.movRegImm(rax, 1)
	c.p.movRegImm(rdi, 1)
	c.p.syscall()
	c.p.movByteRbp(-48, '\n')
	c.p.leaRsiRbp(-48)
	c.p.movRegImm(rdx, 1)
	c.p.movRegImm(rax, 1)
	c.p.movRegImm(rdi, 1)
	c.p.syscall()
	c.p.addRsp(64)
	c.p.popRbp()
	c.p.ret()

	// rt_clock -> rax nanoseconds, CLOCK_MONOTONIC
	c.p.label("rt_clock")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.subRsp(32)
	c.p.movRegImm(rax, 228)
	c.p.movRegImm(rdi, 1)
	c.p.leaRsiRbp(-16)
	c.p.syscall()
	c.p.movRegRbp(rax, -16) // seconds
	c.p.movRegImm(rcx, 1000000000)
	c.p.imulRR(rax, rcx)
	c.p.movRegRbp(rdx, -8) // nsec
	c.p.addRR(rax, rdx)
	c.p.addRsp(32)
	c.p.popRbp()
	c.p.ret()

	// rt_exit
	c.p.label("rt_exit")
	c.p.movRegImm(rax, 60)
	c.p.syscall()
	c.p.ret()
}

func (c *comp) emitFunc(fn *ast.FuncDecl) error {
	c.fn = fn
	c.slot = map[string]int{}
	c.nslot = 0
	if fn.Receiver != nil {
		c.alloc(fn.Receiver.Name)
	}
	for _, p := range fn.Params {
		c.alloc(p.Name)
	}
	c.collectSlots(fn.Body)
	c.tempBase = c.nslot
	c.nslot += 64
	c.temp = 0
	frame := align16(c.nslot*16 + 64)
	c.frame = frame
	c.p.label("fn_" + fn.Name)
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.subRsp(frame)
	// Spill incoming registers.
	regs := []int{rdi, rsi, rdx, rcx, r8, r9}
	ri := 0
	spill := func(name string, pair bool) {
		if ri >= len(regs) {
			return
		}
		c.p.movRegReg(rax, regs[ri])
		c.p.movRbpReg(c.disp(name), rax)
		ri++
		if pair && ri < len(regs) {
			c.p.movRegReg(rax, regs[ri])
			c.p.movRbpReg(c.disp(name)+8, rax)
			ri++
		}
	}
	pi := 0
	if fn.Receiver != nil {
		spill(fn.Receiver.Name, c.isPairType(c.info.Params[fn][0]))
		pi = 1
	}
	for i, p := range fn.Params {
		spill(p.Name, c.isPairType(c.info.Params[fn][pi+i]))
	}
	c.emitBlock(fn.Body)
	c.p.xorRR(rax, rax)
	c.p.addRsp(c.frame)
	c.p.popRbp()
	c.p.ret()
	return nil
}

func (c *comp) alloc(name string) {
	if _, ok := c.slot[name]; ok {
		return
	}
	c.slot[name] = c.nslot
	c.nslot++
}

func (c *comp) collectSlots(b *ast.Block) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		switch s := s.(type) {
		case *ast.Block:
			c.collectSlots(s)
		case *ast.LetStmt:
			c.alloc(s.Name)
		case *ast.ForStmt:
			c.alloc(s.Name)
			c.collectSlots(s.Body)
		case *ast.IfStmt:
			c.collectSlots(s.Then)
			if blk, ok := s.Else.(*ast.Block); ok {
				c.collectSlots(blk)
			} else if iff, ok := s.Else.(*ast.IfStmt); ok {
				c.collectSlots(&ast.Block{Stmts: []ast.Stmt{iff}})
			}
		case *ast.WhileStmt:
			c.collectSlots(s.Body)
		case *ast.DeferStmt:
			if blk, ok := s.Body.(*ast.Block); ok {
				c.collectSlots(blk)
			}
		}
	}
}

func align16(n int) int { return (n + 15) &^ 15 }

func (c *comp) emitBlock(b *ast.Block) {
	for _, s := range b.Stmts {
		c.emitStmt(s)
	}
}

func (c *comp) emitStmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.Block:
		c.emitBlock(s)
	case *ast.LetStmt:
		c.eval(s.Value)
		c.store(s.Name, c.isPairExpr(s.Value))
	case *ast.AssignStmt:
		if id, ok := s.Target.(*ast.Ident); ok {
			c.eval(s.Value)
			c.store(id.Name, c.isPairExpr(s.Value))
			return
		}
		if ix, ok := s.Target.(*ast.Index); ok {
			c.eval(s.Value)
			val := c.allocTemp()
			c.p.movRbpReg(c.disp(val), rax)
			c.eval(ix.I)
			idx := c.allocTemp()
			c.p.movRbpReg(c.disp(idx), rax)
			c.eval(ix.X)
			c.p.movRegReg(r10, rax)
			c.p.movRegRbp(rcx, c.disp(idx))
			c.p.movRegRbp(rdx, c.disp(val))
			c.p.movRegReg(rax, r10)
			c.p.movIdxRax()
			return
		}
	case *ast.ExprStmt:
		c.eval(s.X)
	case *ast.ReturnStmt:
		if s.Value != nil {
			c.eval(s.Value)
		} else {
			c.p.xorRR(rax, rax)
		}
		c.p.addRsp(c.frame)
		c.p.popRbp()
		c.p.ret()
	case *ast.IfStmt:
		c.eval(s.Cond)
		c.p.testRax()
		elseL := c.fresh()
		end := c.fresh()
		c.p.jcc(0x84, elseL) // jz
		c.emitBlock(s.Then)
		c.p.jmp(end)
		c.p.label(elseL)
		if s.Else != nil {
			c.emitStmt(s.Else)
		}
		c.p.label(end)
	case *ast.WhileStmt:
		top := c.fresh()
		end := c.fresh()
		c.p.label(top)
		c.eval(s.Cond)
		c.p.testRax()
		c.p.jcc(0x84, end)
		c.emitBlock(s.Body)
		c.p.jmp(top)
		c.p.label(end)
	case *ast.ForStmt:
		c.eval(s.Lo)
		c.store(s.Name, false)
		top := c.fresh()
		end := c.fresh()
		c.p.label(top)
		c.eval(s.Hi)
		c.p.movRegReg(rcx, rax)
		c.load(s.Name, false)
		c.p.cmpRR(rax, rcx)
		c.p.jcc(0x8d, end) // jge if i >= hi
		c.emitBlock(s.Body)
		c.load(s.Name, false)
		c.p.movRegImm(rcx, 1)
		c.p.addRR(rax, rcx)
		c.store(s.Name, false)
		c.p.jmp(top)
		c.p.label(end)
	}
}

func (c *comp) allocTemp() string {
	name := fmt.Sprintf("__ntmp%d_%d", c.tempBase, c.temp)
	c.slot[name] = c.tempBase + c.temp
	c.temp++
	if c.temp > 64 {
		panic("native: too many temporaries")
	}
	return name
}

func (c *comp) store(name string, pair bool) {
	c.p.movRbpReg(c.disp(name), rax)
	if pair {
		c.p.movRbpReg(c.disp(name)+8, rdx)
	}
}

func (c *comp) load(name string, pair bool) {
	c.p.movRegRbp(rax, c.disp(name))
	if pair {
		c.p.movRegRbp(rdx, c.disp(name)+8)
	}
}

func (c *comp) eval(e ast.Expr) {
	switch e := e.(type) {
	case *ast.IntLit:
		c.p.movRegImm(rax, e.Val)
	case *ast.BoolLit:
		if e.Val {
			c.p.movRegImm(rax, 1)
		} else {
			c.p.xorRR(rax, rax)
		}
	case *ast.CharLit:
		c.p.movRegImm(rax, int64(e.Val))
	case *ast.StrLit:
		lab := c.intern(e.Val)
		c.p.movRegLabel(rax, lab)
		c.p.movRegImm(rdx, int64(len(e.Val)))
	case *ast.Ident:
		c.load(e.Name, c.isPairExpr(e))
	case *ast.Unary:
		c.eval(e.X)
		if e.Op == "-" {
			c.p.negRax()
		} else if e.Op == "!" {
			c.p.testRax()
			yes := c.fresh()
			no := c.fresh()
			c.p.jcc(0x85, yes) // jnz -> false
			c.p.movRegImm(rax, 1)
			c.p.jmp(no)
			c.p.label(yes)
			c.p.xorRR(rax, rax)
			c.p.label(no)
		}
	case *ast.Binary:
		c.evalBinary(e)
	case *ast.Call:
		c.evalCall(e)
	case *ast.Cast:
		c.eval(e.X)
	case *ast.Index:
		c.evalIndex(e)
	case *ast.MakeExpr:
		c.eval(e.Len)
		c.p.movRegReg(rdi, rax)
		elem := 8
		if tv, ok := c.info.Exprs[e]; ok {
			if sl, ok := tv.T.(check.Slice); ok && sl.Elem.String() == "str" {
				elem = 16
			}
		}
		c.p.movRegImm(rsi, int64(elem))
		c.p.call("rt_alloc")
		// rax = ptr, rdi still holds count? rt_alloc returns ptr in rax and we need len.
		// Pass len back in rdx. rt_alloc preserves rdi as count into rdx.
	default:
		c.p.xorRR(rax, rax)
	}
}

func (c *comp) evalIndex(e *ast.Index) {
	c.eval(e.X)
	c.p.movRegReg(r10, rax)
	c.p.movRegReg(r11, rdx) // len, unused except strings
	c.eval(e.I)
	c.p.movRegReg(rcx, rax)
	baseIsStr := false
	if tv, ok := c.info.Exprs[e.X]; ok && tv.T.String() == "str" {
		baseIsStr = true
	}
	c.p.movRegReg(rax, r10)
	if baseIsStr {
		c.p.movzxRaxByte()
		return
	}
	elem := 8
	if tv, ok := c.info.Exprs[e.X]; ok {
		if sl, ok := tv.T.(check.Slice); ok && sl.Elem.String() == "str" {
			elem = 16
		}
	}
	if elem == 16 {
		// {ptr, len} pairs are 16 bytes. Index is in rcx, base was in r10.
		c.p.shlRegImm(rcx, 4)
		c.p.addRR(r10, rcx)
		c.p.movRaxAtR10()
		c.p.movRdxAtR10Disp(8)
		return
	}
	_ = r11
	c.p.movRaxIdx()
}

func (c *comp) evalBinary(e *ast.Binary) {
	c.eval(e.L)
	tmp := c.allocTemp()
	c.p.movRbpReg(c.disp(tmp), rax)
	c.eval(e.R)
	c.p.movRegReg(rcx, rax)
	c.p.movRegRbp(rax, c.disp(tmp))
	switch e.Op {
	case "+":
		c.p.addRR(rax, rcx)
	case "-":
		c.p.subRR(rax, rcx)
	case "*":
		c.p.imulRR(rax, rcx)
	case "/":
		c.p.cqo()
		c.p.idivRcx()
	case "%":
		c.p.cqo()
		c.p.idivRcx()
		c.p.movRegReg(rax, rdx)
	case "==", "!=", "<", "<=", ">", ">=":
		c.p.cmpRR(rax, rcx)
		c.setcc(e.Op)
	case "&&":
		// already evaluated both (not short-circuit). Fine for the subset.
		z := c.fresh()
		o := c.fresh()
		c.p.testRax()
		c.p.jcc(0x84, z)
		c.p.testReg(rcx)
		c.p.jcc(0x84, z)
		c.p.movRegImm(rax, 1)
		c.p.jmp(o)
		c.p.label(z)
		c.p.xorRR(rax, rax)
		c.p.label(o)
	case "||":
		z := c.fresh()
		o := c.fresh()
		c.p.testRax()
		c.p.jcc(0x85, o)
		c.p.testReg(rcx)
		c.p.jcc(0x85, o)
		c.p.xorRR(rax, rax)
		c.p.jmp(z)
		c.p.label(o)
		c.p.movRegImm(rax, 1)
		c.p.label(z)
	default:
		c.p.xorRR(rax, rax)
	}
}

func (c *comp) setcc(op string) {
	// setcc al then movzx. Use a jump instead to avoid more encodings.
	yes := c.fresh()
	end := c.fresh()
	cc := byte(0x84) // je
	switch op {
	case "==":
		cc = 0x84
	case "!=":
		cc = 0x85
	case "<":
		cc = 0x8c // jl
	case "<=":
		cc = 0x8e
	case ">":
		cc = 0x8f
	case ">=":
		cc = 0x8d
	}
	c.p.jcc(cc, yes)
	c.p.xorRR(rax, rax)
	c.p.jmp(end)
	c.p.label(yes)
	c.p.movRegImm(rax, 1)
	c.p.label(end)
}

func (c *comp) evalCall(e *ast.Call) {
	if e.Callee != nil {
		c.eval(e.Callee)
		c.p.callReg(rax)
		return
	}
	switch e.Func {
	case "println", "print":
		if tv, ok := c.info.Exprs[e.Args[0]]; ok && tv.T.String() == "str" {
			c.eval(e.Args[0])
			c.p.movRegReg(rdi, rax)
			c.p.movRegReg(rsi, rdx)
			c.p.call("rt_write")
			if e.Func == "println" {
				c.p.call("rt_nl")
			}
			return
		}
		c.eval(e.Args[0])
		c.p.movRegReg(rdi, rax)
		c.p.call("rt_println")
		return
	case "args":
		c.p.call("rt_args")
		return
	case "read_file":
		c.eval(e.Args[0])
		c.p.movRegReg(rdi, rax)
		c.p.movRegReg(rsi, rdx)
		c.p.call("rt_read_file")
		return
	case "split_lines":
		c.eval(e.Args[0])
		c.p.movRegReg(rdi, rax)
		c.p.movRegReg(rsi, rdx)
		c.p.call("rt_split_lines")
		return
	case "parse_int":
		c.eval(e.Args[0])
		c.p.movRegReg(rdi, rax)
		c.p.movRegReg(rsi, rdx)
		c.p.call("rt_parse_int")
		return
	case "report":
		// samples ptr, count, checksum. Pairs and ints are evaluated right to left into temps.
		type passed struct {
			pair bool
			slot string
		}
		var ps []passed
		for _, a := range e.Args {
			c.eval(a)
			s := c.allocTemp()
			c.store(s, c.isPairExpr(a))
			ps = append(ps, passed{c.isPairExpr(a), s})
		}
		c.load(ps[0].slot, true)
		c.p.movRegReg(rdi, rax)
		c.load(ps[1].slot, false)
		c.p.movRegReg(rsi, rax)
		c.load(ps[2].slot, false)
		c.p.movRegReg(rdx, rax)
		c.p.call("rt_report")
		return
	case "clock_ns":
		c.p.call("rt_clock")
		return
	case "keep":
		c.eval(e.Args[0])
		return
	case "len":
		c.eval(e.Args[0])
		c.p.movRegReg(rax, rdx)
		return
	default:
		// User call. Evaluate args right to left into temps, then load regs.
		type passed struct {
			pair bool
			slot string
		}
		var ps []passed
		for _, a := range e.Args {
			c.eval(a)
			s := c.allocTemp()
			pair := c.isPairExpr(a)
			c.store(s, pair)
			ps = append(ps, passed{pair, s})
		}
		regs := []int{rdi, rsi, rdx, rcx, r8, r9}
		ri := 0
		for _, p := range ps {
			c.load(p.slot, p.pair)
			// A pair lives in rax/rdx. The destination may be rdx itself,
			// so park the length before the pointer move.
			if p.pair {
				c.p.movRegReg(r11, rdx)
			}
			c.p.movRegReg(regs[ri], rax)
			ri++
			if p.pair {
				c.p.movRegReg(regs[ri], r11)
				ri++
			}
		}
		c.p.call("fn_" + e.Func)
	}
}

func supported(f *ast.File) error {
	var bad string
	var walkE func(e ast.Expr)
	var walkS func(s ast.Stmt)
	walkE = func(e ast.Expr) {
		if e == nil || bad != "" {
			return
		}
		switch e := e.(type) {
		case *ast.Ident, *ast.IntLit, *ast.BoolLit, *ast.StrLit, *ast.CharLit:
		case *ast.Unary:
			walkE(e.X)
		case *ast.Binary:
			walkE(e.L)
			walkE(e.R)
		case *ast.Call:
			for _, a := range e.Args {
				walkE(a)
			}
			walkE(e.Callee)
		case *ast.Index:
			walkE(e.X)
			walkE(e.I)
		case *ast.Cast:
			walkE(e.X)
		case *ast.MakeExpr:
			walkE(e.Len)
		default:
			bad = fmt.Sprintf("%T", e)
		}
	}
	walkS = func(s ast.Stmt) {
		if s == nil || bad != "" {
			return
		}
		switch s := s.(type) {
		case *ast.Block:
			for _, st := range s.Stmts {
				walkS(st)
			}
		case *ast.LetStmt:
			walkE(s.Value)
		case *ast.AssignStmt:
			walkE(s.Target)
			walkE(s.Value)
		case *ast.IfStmt:
			walkE(s.Cond)
			walkS(s.Then)
			walkS(s.Else)
		case *ast.WhileStmt:
			walkE(s.Cond)
			walkS(s.Body)
		case *ast.ForStmt:
			walkE(s.Lo)
			walkE(s.Hi)
			walkS(s.Body)
		case *ast.ReturnStmt:
			walkE(s.Value)
		case *ast.ExprStmt:
			walkE(s.X)
		default:
			bad = fmt.Sprintf("%T", s)
		}
	}
	if len(f.Enums) > 0 || len(f.Imports) > 0 {
		return fmt.Errorf("native backend: enums and imports are roadmap")
	}
	for _, fn := range f.Funcs {
		if len(fn.TypeParams) > 0 {
			return fmt.Errorf("native backend: generics are roadmap")
		}
		walkS(fn.Body)
		if bad != "" {
			return fmt.Errorf("native backend does not support %s yet", bad)
		}
	}
	return nil
}

func elfImage(blob []byte) []byte {
	const (
		ehSize = 64
		phSize = 56
		head   = 128
		vaddr  = 0x400000
	)
	total := head + len(blob)
	img := make([]byte, total)
	// ELF header
	copy(img, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0})
	img[16] = 2 // ET_EXEC
	img[18] = 62
	binary.LittleEndian.PutUint32(img[20:], 1)                  // e_version
	binary.LittleEndian.PutUint64(img[24:], uint64(vaddr+head)) // entry = _start at start of blob
	binary.LittleEndian.PutUint64(img[32:], 64)                 // phoff
	binary.LittleEndian.PutUint16(img[52:], ehSize)
	binary.LittleEndian.PutUint16(img[54:], phSize)
	binary.LittleEndian.PutUint16(img[56:], 1) // one LOAD
	// program header
	ph := img[64:]
	binary.LittleEndian.PutUint32(ph[0:], 1) // PT_LOAD
	// R|W|X. One LOAD holds code and the small data the runtime writes
	// (argc/argv). This is not a W^X split; the writer does not emit two segments.
	binary.LittleEndian.PutUint32(ph[4:], 7)
	binary.LittleEndian.PutUint64(ph[8:], 0)
	binary.LittleEndian.PutUint64(ph[16:], vaddr)
	binary.LittleEndian.PutUint64(ph[24:], vaddr)
	binary.LittleEndian.PutUint64(ph[32:], uint64(total))
	binary.LittleEndian.PutUint64(ph[40:], uint64(total))
	binary.LittleEndian.PutUint64(ph[48:], 0x1000)
	copy(img[head:], blob)
	return img
}

func (p *buf) movRegRbp(reg, disp int) {
	p.u8(rex(true, reg, rbp))
	p.u8(0x8b)
	p.u8(0x80 | byte((reg&7)<<3) | byte(rbp&7))
	p.u32(uint32(int32(disp)))
}

func (p *buf) movRbpReg(disp, reg int) {
	p.u8(rex(true, reg, rbp))
	p.u8(0x89)
	p.u8(0x80 | byte((reg&7)<<3) | byte(rbp&7))
	p.u32(uint32(int32(disp)))
}

func (p *buf) movByteRdxToR10() { // mov [r10], dl
	p.u8(0x41)
	p.u8(0x88)
	p.u8(0x12)
}

func (p *buf) testReg(reg int) {
	p.u8(rex(true, reg, reg))
	p.u8(0x85)
	p.u8(0xc0 | byte((reg&7)<<3) | byte(reg&7))
}
