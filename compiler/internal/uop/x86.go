package uop

import (
	"encoding/binary"
	"fmt"
)

// Image is the machine code for p. MainOff is the byte offset of fn main.
// Entry is _start, which calls main and exits with its return value.
type Image struct {
	Code    []byte
	MainOff int
	Entry   int
}

// Assemble encodes p as x86-64 SysV machine code. It does not call an assembler.
func Assemble(p *Prog) (*Image, error) {
	a := &asm{fnAt: map[int]int{}}
	a.start(p.Main)
	for i := range p.Funcs {
		a.fnAt[i] = len(a.b)
		if err := a.function(&p.Funcs[i]); err != nil {
			return nil, err
		}
	}
	if err := a.patchCalls(); err != nil {
		return nil, err
	}
	return &Image{Code: a.b, MainOff: a.fnAt[p.Main], Entry: 0}, nil
}

// ELF wraps image.Code in a single RX LOAD segment. The entry point is _start.
func ELF(img *Image) []byte {
	const head = 128
	const vaddr = 0x400000
	total := head + len(img.Code)
	out := make([]byte, total)
	copy(out, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0})
	out[16] = 2
	out[18] = 62
	binary.LittleEndian.PutUint32(out[20:], 1)
	binary.LittleEndian.PutUint64(out[24:], uint64(vaddr+head))
	binary.LittleEndian.PutUint64(out[32:], 64)
	binary.LittleEndian.PutUint16(out[52:], 64)
	binary.LittleEndian.PutUint16(out[54:], 56)
	binary.LittleEndian.PutUint16(out[56:], 1)
	ph := out[64:]
	binary.LittleEndian.PutUint32(ph[0:], 1)
	binary.LittleEndian.PutUint32(ph[4:], 5)
	binary.LittleEndian.PutUint64(ph[16:], vaddr)
	binary.LittleEndian.PutUint64(ph[24:], vaddr)
	binary.LittleEndian.PutUint64(ph[32:], uint64(total))
	binary.LittleEndian.PutUint64(ph[40:], uint64(total))
	binary.LittleEndian.PutUint64(ph[48:], 0x1000)
	copy(out[head:], img.Code)
	return out
}

type callFix struct {
	at int
	fn int
}

type asm struct {
	b     []byte
	fnAt  map[int]int
	calls []callFix
}

func (a *asm) start(main int) {
	a.u8(0xe8)
	a.calls = append(a.calls, callFix{at: len(a.b), fn: main})
	a.u32(0)
	// mov rdi, rax; mov rax, 60; syscall
	a.u8s(0x48, 0x89, 0xc7)
	a.u8s(0x48, 0xb8)
	a.u64(60)
	a.u8s(0x0f, 0x05)
}

func (a *asm) function(fn *Func) error {
	if fn.NParam > 6 {
		return fmt.Errorf("%s has %d parameters; uop x86 passes 6", fn.Name, fn.NParam)
	}
	frame := (fn.NReg*8 + 15) &^ 15
	if frame < 16 {
		frame = 16
	}
	starts := make([]int, len(fn.Code))
	type jfix struct{ at, target int }
	var jumps []jfix
	// prologue
	a.u8(0x55)              // push rbp
	a.u8s(0x48, 0x89, 0xe5) // mov rbp, rsp
	a.u8s(0x48, 0x81, 0xec)
	a.u32(uint32(frame))
	argReg := []int{7, 6, 2, 1, 8, 9} // rdi rsi rdx rcx r8 r9
	for i := 0; i < fn.NParam; i++ {
		a.movRAXFrom(argReg[i])
		a.storeRAX(slot(i))
	}
	for i, in := range fn.Code {
		starts[i] = len(a.b)
		switch in.Op {
		case MovK:
			a.movRAXImm(in.Imm)
			a.storeRAX(slot(in.A))
		case Mov:
			a.loadRAX(slot(in.B))
			a.storeRAX(slot(in.A))
		case Neg:
			a.loadRAX(slot(in.B))
			a.u8s(0x48, 0xf7, 0xd8)
			a.storeRAX(slot(in.A))
		case Add, Sub, Mul:
			a.loadRAX(slot(in.B))
			a.loadRCX(slot(in.C))
			switch in.Op {
			case Add:
				a.u8s(0x48, 0x01, 0xc8)
			case Sub:
				a.u8s(0x48, 0x29, 0xc8)
			case Mul:
				a.u8s(0x48, 0x0f, 0xaf, 0xc1)
			}
			a.storeRAX(slot(in.A))
		case Div, Mod:
			a.loadRAX(slot(in.B))
			a.loadRCX(slot(in.C))
			a.u8s(0x48, 0x99)       // cqo
			a.u8s(0x48, 0xf7, 0xf9) // idiv rcx
			if in.Op == Mod {
				a.u8s(0x48, 0x89, 0xd0) // mov rax, rdx
			}
			a.storeRAX(slot(in.A))
		case CmpEQ, CmpNE, CmpLT, CmpLE, CmpGT, CmpGE:
			a.loadRAX(slot(in.B))
			a.loadRCX(slot(in.C))
			a.u8s(0x48, 0x39, 0xc8) // cmp rax, rcx
			yes := len(a.b)
			a.u8(0x0f)
			a.u8(jcc(in.Op))
			jumps = append(jumps, jfix{at: len(a.b), target: -2}) // patched to the mov-1 below, special
			a.u32(0)
			// false
			a.movRAXImm(0)
			jmp := len(a.b)
			a.u8(0xe9)
			jumps = append(jumps, jfix{at: len(a.b), target: -3})
			a.u32(0)
			// true at this pc
			trueAt := len(a.b)
			a.movRAXImm(1)
			endAt := len(a.b)
			a.storeRAX(slot(in.A))
			_ = yes
			_ = trueAt
			_ = jmp
			_ = endAt
			// The jcc and jmp targets are instruction-relative inside this expansion, not inst indexes.
			// Patch them immediately: jcc -> trueAt, jmp -> endAt.
			// Undo the queued specials and patch now.
			jumps = jumps[:len(jumps)-2]
			relJcc := int32(trueAt - (yes + 6))
			binary.LittleEndian.PutUint32(a.b[yes+2:], uint32(relJcc))
			relJmp := int32(endAt - (jmp + 5))
			binary.LittleEndian.PutUint32(a.b[jmp+1:], uint32(relJmp))
		case Jmp:
			a.u8(0xe9)
			jumps = append(jumps, jfix{at: len(a.b), target: int(in.Imm)})
			a.u32(0)
		case Jz:
			a.loadRAX(slot(in.A))
			a.u8s(0x48, 0x85, 0xc0)
			a.u8s(0x0f, 0x84)
			jumps = append(jumps, jfix{at: len(a.b), target: int(in.Imm)})
			a.u32(0)
		case Call:
			for i := 0; i < in.C; i++ {
				a.loadRAX(slot(in.B + i))
				a.movToArg(argReg[i])
			}
			a.u8(0xe8)
			a.calls = append(a.calls, callFix{at: len(a.b), fn: int(in.Imm)})
			a.u32(0)
			a.storeRAX(slot(in.A))
		case Ret:
			a.loadRAX(slot(in.A))
			a.u8s(0x48, 0x81, 0xc4)
			a.u32(uint32(frame))
			a.u8(0x5d)
			a.u8(0xc3)
		case Print:
			return fmt.Errorf("x86: println stays on the interpreter; return the value instead")
		default:
			return fmt.Errorf("x86: op %d", in.Op)
		}
	}
	end := len(a.b)
	for _, j := range jumps {
		dst := end
		if j.target >= 0 && j.target < len(starts) {
			dst = starts[j.target]
		}
		rel := int32(dst - (j.at + 4))
		binary.LittleEndian.PutUint32(a.b[j.at:], uint32(rel))
	}
	return nil
}

func (a *asm) patchCalls() error {
	for _, c := range a.calls {
		dst, ok := a.fnAt[c.fn]
		if !ok {
			return fmt.Errorf("x86: missing function %d", c.fn)
		}
		rel := int32(dst - (c.at + 4))
		binary.LittleEndian.PutUint32(a.b[c.at:], uint32(rel))
	}
	return nil
}

func jcc(op Op) byte {
	switch op {
	case CmpEQ:
		return 0x84
	case CmpNE:
		return 0x85
	case CmpLT:
		return 0x8c
	case CmpLE:
		return 0x8e
	case CmpGT:
		return 0x8f
	default:
		return 0x8d
	}
}

func slot(r int) int { return -8 * (r + 1) }

func (a *asm) u8(b byte)     { a.b = append(a.b, b) }
func (a *asm) u8s(b ...byte) { a.b = append(a.b, b...) }
func (a *asm) u32(v uint32) {
	var d [4]byte
	binary.LittleEndian.PutUint32(d[:], v)
	a.b = append(a.b, d[:]...)
}
func (a *asm) u64(v uint64) {
	var d [8]byte
	binary.LittleEndian.PutUint64(d[:], v)
	a.b = append(a.b, d[:]...)
}

func (a *asm) movRAXImm(v int64) {
	a.u8s(0x48, 0xb8)
	a.u64(uint64(v))
}
func (a *asm) storeRAX(disp int) {
	a.u8s(0x48, 0x89, 0x85)
	a.u32(uint32(int32(disp)))
}
func (a *asm) loadRAX(disp int) {
	a.u8s(0x48, 0x8b, 0x85)
	a.u32(uint32(int32(disp)))
}
func (a *asm) loadRCX(disp int) {
	a.u8s(0x48, 0x8b, 0x8d)
	a.u32(uint32(int32(disp)))
}
func (a *asm) movRAXFrom(reg int) {
	// mov rax, reg
	rex := byte(0x48)
	if reg >= 8 {
		rex |= 0x04
	}
	a.u8(rex)
	a.u8(0x89)
	a.u8(0xc0 | byte((reg&7)<<3))
}
func (a *asm) movToArg(reg int) {
	// mov reg, rax
	rex := byte(0x48)
	if reg >= 8 {
		rex |= 0x01
	}
	a.u8(rex)
	a.u8(0x89)
	a.u8(0xc0 | byte(reg&7))
}
