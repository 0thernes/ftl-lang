package uop

// FoldOn applies the equality-graph identities while lowering.
// The identities are x+0=x, x*1=x, and x*0=0, the same three the
// egraph package saturates. Turning this off is how the test measures
// the difference.
var FoldOn = true

// Fold rewrites a straight integer block. It returns the shorter program.
// Control-flow targets are instruction indexes, so this pass only replaces
// an instruction in place and does not delete slots. A replaced add or mul
// becomes a move, which the interpreter executes as a register copy.
func Fold(code []Inst) []Inst {
	known := map[int]int64{}
	out := make([]Inst, len(code))
	copy(out, code)
	for i, in := range out {
		switch in.Op {
		case MovK:
			known[in.A] = in.Imm
		case Mov:
			if v, ok := known[in.B]; ok {
				known[in.A] = v
			} else {
				delete(known, in.A)
			}
		case Add:
			if v, ok := known[in.C]; ok && v == 0 {
				out[i] = Inst{Op: Mov, A: in.A, B: in.B}
				if w, ok := known[in.B]; ok {
					known[in.A] = w
				}
				continue
			}
			if v, ok := known[in.B]; ok && v == 0 {
				out[i] = Inst{Op: Mov, A: in.A, B: in.C}
				if w, ok := known[in.C]; ok {
					known[in.A] = w
				}
				continue
			}
			delete(known, in.A)
		case Mul:
			if v, ok := known[in.C]; ok && v == 1 {
				out[i] = Inst{Op: Mov, A: in.A, B: in.B}
				continue
			}
			if v, ok := known[in.B]; ok && v == 1 {
				out[i] = Inst{Op: Mov, A: in.A, B: in.C}
				continue
			}
			if (knownVal(known, in.B) == 0 && has(known, in.B)) || (knownVal(known, in.C) == 0 && has(known, in.C)) {
				out[i] = Inst{Op: MovK, A: in.A, Imm: 0}
				known[in.A] = 0
				continue
			}
			delete(known, in.A)
		default:
			if in.A != 0 || in.Op == MovK {
				delete(known, in.A)
			}
		}
	}
	return out
}

func has(m map[int]int64, k int) bool {
	_, ok := m[k]
	return ok
}

func knownVal(m map[int]int64, k int) int64 { return m[k] }

// Heavy counts add and mul instructions, the ones Fold removes.
func Heavy(code []Inst) int {
	n := 0
	for _, in := range code {
		if in.Op == Add || in.Op == Mul {
			n++
		}
	}
	return n
}
