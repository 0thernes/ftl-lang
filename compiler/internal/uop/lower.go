package uop

import (
	"fmt"

	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/check"
)

// Lower turns a checked program of integer functions into micro-ops.
// Slices, floats, structs, and generics are rejected by name.
func Lower(f *ast.File, info *check.Info) (*Prog, error) {
	l := &lower{f: f, info: info, idx: map[string]int{}}
	p := &Prog{}
	for _, fn := range f.Funcs {
		if fn.Body == nil || fn.Extern || len(fn.TypeParams) > 0 {
			continue
		}
		l.idx[fn.Name] = len(p.Funcs)
		p.Funcs = append(p.Funcs, Func{Name: fn.Name})
	}
	for i, fn := range f.Funcs {
		if fn.Body == nil || fn.Extern || len(fn.TypeParams) > 0 {
			continue
		}
		// i is not the prog index when externs were skipped. Use the map.
		at := l.idx[fn.Name]
		body, nreg, nparam, err := l.funcBody(fn)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fn.Name, err)
		}
		if FoldOn {
			body = Fold(body)
		}
		p.Funcs[at] = Func{Name: fn.Name, NParam: nparam, NReg: nreg, Code: body}
		if fn.Name == "main" {
			p.Main = at
		}
		_ = i
	}
	if len(p.Funcs) == 0 {
		return nil, fmt.Errorf("uop: no functions")
	}
	return p, nil
}

type lower struct {
	f      *ast.File
	info   *check.Info
	idx    map[string]int
	regs   map[string]int
	nreg   int
	code   []Inst
	fnName string
}

func (l *lower) funcBody(fn *ast.FuncDecl) ([]Inst, int, int, error) {
	l.regs = map[string]int{}
	l.nreg = 0
	l.code = nil
	l.fnName = fn.Name
	if fn.Receiver != nil {
		return nil, 0, 0, fmt.Errorf("methods are not in the uop subset")
	}
	for _, p := range fn.Params {
		l.regs[p.Name] = l.alloc()
	}
	nparam := l.nreg
	if err := l.block(fn.Body); err != nil {
		return nil, 0, 0, err
	}
	// Implicit return 0 so a fallen-through main is well-defined.
	z := l.alloc()
	l.emit(Inst{Op: MovK, A: z, Imm: 0})
	l.emit(Inst{Op: Ret, A: z})
	return l.code, l.nreg, nparam, nil
}

func (l *lower) alloc() int {
	r := l.nreg
	l.nreg++
	return r
}

func (l *lower) emit(in Inst) int {
	l.code = append(l.code, in)
	return len(l.code) - 1
}

func (l *lower) block(b *ast.Block) error {
	for _, s := range b.Stmts {
		if err := l.stmt(s); err != nil {
			return err
		}
	}
	return nil
}

func (l *lower) stmt(s ast.Stmt) error {
	switch s := s.(type) {
	case *ast.Block:
		return l.block(s)
	case *ast.LetStmt:
		r, err := l.expr(s.Value)
		if err != nil {
			return err
		}
		l.regs[s.Name] = r
		return nil
	case *ast.AssignStmt:
		id, ok := s.Target.(*ast.Ident)
		if !ok {
			return fmt.Errorf("uop subset assigns only names")
		}
		r, err := l.expr(s.Value)
		if err != nil {
			return err
		}
		dst, ok := l.regs[id.Name]
		if !ok {
			return fmt.Errorf("assign to %s", id.Name)
		}
		l.emit(Inst{Op: Mov, A: dst, B: r})
		return nil
	case *ast.ReturnStmt:
		var r int
		if s.Value == nil {
			r = l.alloc()
			l.emit(Inst{Op: MovK, A: r, Imm: 0})
		} else {
			var err error
			r, err = l.expr(s.Value)
			if err != nil {
				return err
			}
		}
		l.emit(Inst{Op: Ret, A: r})
		return nil
	case *ast.ExprStmt:
		_, err := l.expr(s.X)
		return err
	case *ast.IfStmt:
		c, err := l.expr(s.Cond)
		if err != nil {
			return err
		}
		jz := l.emit(Inst{Op: Jz, A: c, Imm: -1})
		if err := l.block(s.Then); err != nil {
			return err
		}
		jmp := l.emit(Inst{Op: Jmp, Imm: -1})
		l.code[jz].Imm = int64(len(l.code))
		if s.Else != nil {
			if err := l.stmt(s.Else); err != nil {
				return err
			}
		}
		l.code[jmp].Imm = int64(len(l.code))
		return nil
	case *ast.WhileStmt:
		top := len(l.code)
		c, err := l.expr(s.Cond)
		if err != nil {
			return err
		}
		jz := l.emit(Inst{Op: Jz, A: c, Imm: -1})
		if err := l.block(s.Body); err != nil {
			return err
		}
		l.emit(Inst{Op: Jmp, Imm: int64(top)})
		l.code[jz].Imm = int64(len(l.code))
		return nil
	default:
		return fmt.Errorf("uop subset does not lower %T", s)
	}
}

func (l *lower) expr(e ast.Expr) (int, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		r := l.alloc()
		l.emit(Inst{Op: MovK, A: r, Imm: e.Val})
		return r, nil
	case *ast.Ident:
		r, ok := l.regs[e.Name]
		if !ok {
			return 0, fmt.Errorf("unknown %s", e.Name)
		}
		return r, nil
	case *ast.Unary:
		x, err := l.expr(e.X)
		if err != nil {
			return 0, err
		}
		if e.Op != "-" {
			return 0, fmt.Errorf("unary %s", e.Op)
		}
		r := l.alloc()
		l.emit(Inst{Op: Neg, A: r, B: x})
		return r, nil
	case *ast.Binary:
		a, err := l.expr(e.L)
		if err != nil {
			return 0, err
		}
		b, err := l.expr(e.R)
		if err != nil {
			return 0, err
		}
		op, ok := binOp(e.Op)
		if !ok {
			return 0, fmt.Errorf("op %s", e.Op)
		}
		r := l.alloc()
		l.emit(Inst{Op: op, A: r, B: a, C: b})
		return r, nil
	case *ast.Call:
		if e.Func == "println" || e.Func == "print" {
			if len(e.Args) != 1 {
				return 0, fmt.Errorf("println")
			}
			a, err := l.expr(e.Args[0])
			if err != nil {
				return 0, err
			}
			l.emit(Inst{Op: Print, A: a})
			z := l.alloc()
			l.emit(Inst{Op: MovK, A: z, Imm: 0})
			return z, nil
		}
		fi, ok := l.idx[e.Func]
		if !ok {
			return 0, fmt.Errorf("call %s is outside the uop subset", e.Func)
		}
		args := make([]int, len(e.Args))
		for i, a := range e.Args {
			r, err := l.expr(a)
			if err != nil {
				return 0, err
			}
			args[i] = r
		}
		base := l.nreg
		for _, r := range args {
			dst := l.alloc()
			l.emit(Inst{Op: Mov, A: dst, B: r})
		}
		dst := l.alloc()
		l.emit(Inst{Op: Call, A: dst, B: base, C: len(args), Imm: int64(fi)})
		return dst, nil
	default:
		return 0, fmt.Errorf("uop subset does not lower %T", e)
	}
}

func binOp(s string) (Op, bool) {
	switch s {
	case "+":
		return Add, true
	case "-":
		return Sub, true
	case "*":
		return Mul, true
	case "/":
		return Div, true
	case "%":
		return Mod, true
	case "==":
		return CmpEQ, true
	case "!=":
		return CmpNE, true
	case "<":
		return CmpLT, true
	case "<=":
		return CmpLE, true
	case ">":
		return CmpGT, true
	case ">=":
		return CmpGE, true
	default:
		return 0, false
	}
}
