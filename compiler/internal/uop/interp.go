package uop

import "fmt"

// Eval runs p on the interpreter. prints collects println arguments in order.
// The result is main's return value.
func Eval(p *Prog) (int64, []int64, error) {
	var prints []int64
	var ret int64
	var call func(fi int, args []int64) (int64, error)
	call = func(fi int, args []int64) (int64, error) {
		fn := p.Funcs[fi]
		if len(args) != fn.NParam {
			return 0, fmt.Errorf("%s expects %d args", fn.Name, fn.NParam)
		}
		reg := make([]int64, fn.NReg)
		copy(reg, args)
		pc := 0
		for pc < len(fn.Code) {
			in := fn.Code[pc]
			switch in.Op {
			case MovK:
				reg[in.A] = in.Imm
			case Mov:
				reg[in.A] = reg[in.B]
			case Neg:
				reg[in.A] = -reg[in.B]
			case Add:
				reg[in.A] = reg[in.B] + reg[in.C]
			case Sub:
				reg[in.A] = reg[in.B] - reg[in.C]
			case Mul:
				reg[in.A] = reg[in.B] * reg[in.C]
			case Div:
				if reg[in.C] == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				reg[in.A] = reg[in.B] / reg[in.C]
			case Mod:
				if reg[in.C] == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				reg[in.A] = reg[in.B] % reg[in.C]
			case CmpEQ:
				reg[in.A] = b2i(reg[in.B] == reg[in.C])
			case CmpNE:
				reg[in.A] = b2i(reg[in.B] != reg[in.C])
			case CmpLT:
				reg[in.A] = b2i(reg[in.B] < reg[in.C])
			case CmpLE:
				reg[in.A] = b2i(reg[in.B] <= reg[in.C])
			case CmpGT:
				reg[in.A] = b2i(reg[in.B] > reg[in.C])
			case CmpGE:
				reg[in.A] = b2i(reg[in.B] >= reg[in.C])
			case Jmp:
				pc = int(in.Imm)
				continue
			case Jz:
				if reg[in.A] == 0 {
					pc = int(in.Imm)
					continue
				}
			case Call:
				args := make([]int64, in.C)
				for i := 0; i < in.C; i++ {
					args[i] = reg[in.B+i]
				}
				v, err := call(int(in.Imm), args)
				if err != nil {
					return 0, err
				}
				reg[in.A] = v
			case Ret:
				return reg[in.A], nil
			case Print:
				prints = append(prints, reg[in.A])
			default:
				return 0, fmt.Errorf("bad op %d", in.Op)
			}
			pc++
		}
		return 0, fmt.Errorf("%s fell off the end", fn.Name)
	}
	v, err := call(p.Main, nil)
	ret = v
	return ret, prints, err
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
