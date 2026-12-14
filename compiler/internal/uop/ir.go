// Package uop is the machine FTL owns, under the C compiler and beside x86.
// One program is interpreted, written as an ELF, or copied into an executable page.
package uop

// Op is one micro-op. Registers are virtual. Control targets are instruction indexes.
type Op uint8

const (
	MovK Op = iota // dst = imm
	Mov            // dst = a
	Neg            // dst = -a
	Add
	Sub
	Mul
	Div
	Mod
	CmpEQ
	CmpNE
	CmpLT
	CmpLE
	CmpGT
	CmpGE
	Jmp // imm = target
	Jz  // if a == 0 goto imm
	Call
	Ret
	Print
)

// Inst is one operation. A is the destination register except for Jmp, Jz, Ret, and Print.
// Binary ops use B and C as sources. Call uses B as the first argument register and C as the
// argument count; Imm is the callee index.
type Inst struct {
	Op      Op
	A, B, C int
	Imm     int64
}

// Func is one lowered function. Params occupy registers 0..NParam-1.
type Func struct {
	Name   string
	NParam int
	NReg   int
	Code   []Inst
}

// Prog is a whole program. Main is the index of fn main.
type Prog struct {
	Funcs []Func
	Main  int
}
