// Package native emits a Linux x86-64 ELF executable directly.
// It does not call a C compiler or an assembler. The supported
// subset is documented in docs/NATIVE.md.
package native

import (
	"encoding/binary"
	"fmt"
)

const (
	rax = 0
	rcx = 1
	rdx = 2
	rbx = 3
	rsp = 4
	rbp = 5
	rsi = 6
	rdi = 7
	r8  = 8
	r9  = 9
	r10 = 10
	r11 = 11
	r12 = 12
	r13 = 13
	r14 = 14
	r15 = 15
)

type reloc struct {
	at    int
	label string
	kind  int // 0 = rel32 from the next instruction, 1 = absolute imm64
}

type buf struct {
	b      []byte
	labels map[string]int
	rel    []reloc
}

func newBuf() *buf { return &buf{labels: map[string]int{}} }

func (p *buf) label(name string) { p.labels[name] = len(p.b) }

func (p *buf) u8(v byte) { p.b = append(p.b, v) }

func (p *buf) u32(v uint32) {
	var d [4]byte
	binary.LittleEndian.PutUint32(d[:], v)
	p.b = append(p.b, d[:]...)
}

func (p *buf) u64(v uint64) {
	var d [8]byte
	binary.LittleEndian.PutUint64(d[:], v)
	p.b = append(p.b, d[:]...)
}

func (p *buf) rel32(label string) {
	p.rel = append(p.rel, reloc{at: len(p.b), label: label})
	p.u32(0)
}

func (p *buf) abs64(label string) {
	p.rel = append(p.rel, reloc{at: len(p.b), label: label, kind: 1})
	p.u64(0)
}

func (p *buf) patch(base int) error {
	for _, r := range p.rel {
		dst, ok := p.labels[r.label]
		if !ok {
			return fmt.Errorf("native: undefined label %s", r.label)
		}
		if r.kind == 1 {
			binary.LittleEndian.PutUint64(p.b[r.at:], uint64(base+dst))
			continue
		}
		rel := int32((base + dst) - (base + r.at + 4))
		binary.LittleEndian.PutUint32(p.b[r.at:], uint32(rel))
	}
	return nil
}

func (p *buf) movRegLabel(reg int, label string) {
	p.u8(rex(true, 0, reg))
	p.u8(0xb8 + byte(reg&7))
	p.abs64(label)
}

func rex(w bool, reg, rm int) byte {
	b := byte(0x40)
	if w {
		b |= 0x08
	}
	if reg >= 8 {
		b |= 0x04
	}
	if rm >= 8 {
		b |= 0x01
	}
	return b
}

func (p *buf) ret() { p.u8(0xc3) }
func (p *buf) syscall() {
	p.u8(0x0f)
	p.u8(0x05)
}
func (p *buf) pushRbp() { p.u8(0x55) }
func (p *buf) popRbp()  { p.u8(0x5d) }

func (p *buf) movRbpRsp() { // mov rbp, rsp
	p.u8(0x48)
	p.u8(0x89)
	p.u8(0xe5)
}

func (p *buf) subRsp(n int) {
	p.u8(0x48)
	p.u8(0x81)
	p.u8(0xec)
	p.u32(uint32(n))
}

func (p *buf) addRsp(n int) {
	p.u8(0x48)
	p.u8(0x81)
	p.u8(0xc4)
	p.u32(uint32(n))
}

func (p *buf) movRegImm(reg int, v int64) {
	p.u8(rex(true, 0, reg))
	p.u8(0xb8 + byte(reg&7))
	p.u64(uint64(v))
}

func (p *buf) movRegReg(dst, src int) {
	p.u8(rex(true, src, dst))
	p.u8(0x89)
	p.u8(0xc0 | byte((src&7)<<3) | byte(dst&7))
}

func (p *buf) movRaxSlot(disp int) { // mov rax, [rbp+disp]
	p.u8(0x48)
	p.u8(0x8b)
	p.u8(0x85)
	p.u32(uint32(int32(disp)))
}

func (p *buf) movSlotRax(disp int) { // mov [rbp+disp], rax
	p.u8(0x48)
	p.u8(0x89)
	p.u8(0x85)
	p.u32(uint32(int32(disp)))
}

func (p *buf) alu(op byte, dst, src int) { // op dst, src  (dst = dst ? src) encoding 01 /r means r/m, reg so src is reg, dst is r/m
	p.u8(rex(true, src, dst))
	p.u8(op)
	p.u8(0xc0 | byte((src&7)<<3) | byte(dst&7))
}

func (p *buf) addRR(dst, src int) { p.alu(0x01, dst, src) }
func (p *buf) subRR(dst, src int) { p.alu(0x29, dst, src) }
func (p *buf) cmpRR(dst, src int) { p.alu(0x39, dst, src) }
func (p *buf) xorRR(dst, src int) { p.alu(0x31, dst, src) }
func (p *buf) andRR(dst, src int) { p.alu(0x21, dst, src) }
func (p *buf) orRR(dst, src int)  { p.alu(0x09, dst, src) }

func (p *buf) imulRR(dst, src int) {
	p.u8(rex(true, dst, src))
	p.u8(0x0f)
	p.u8(0xaf)
	p.u8(0xc0 | byte((dst&7)<<3) | byte(src&7))
}

func (p *buf) cqo() { // sign-extend rax into rdx:rax
	p.u8(0x48)
	p.u8(0x99)
}

func (p *buf) idivR(reg int) { // idiv reg
	p.u8(rex(true, 0, reg))
	p.u8(0xf7)
	p.u8(0xf8 | byte(reg&7))
}

func (p *buf) pushR(reg int) {
	if reg >= 8 {
		p.u8(0x41)
	}
	p.u8(0x50 | byte(reg&7))
}

func (p *buf) popR(reg int) {
	if reg >= 8 {
		p.u8(0x41)
	}
	p.u8(0x58 | byte(reg&7))
}

func (p *buf) addRegImm8(reg, v int) {
	p.u8(rex(true, 0, reg))
	p.u8(0x83)
	p.u8(0xc0 | byte(reg&7))
	p.u8(byte(int8(v)))
}

func (p *buf) movsxRaxAl() {
	p.u8(0x48)
	p.u8(0x0f)
	p.u8(0xbe)
	p.u8(0xc0)
}

func (p *buf) addRaxImm8(v int) {
	p.u8(0x48)
	p.u8(0x83)
	p.u8(0xc0)
	p.u8(byte(int8(v)))
}

func (p *buf) subRaxImm8(v int) {
	p.u8(0x48)
	p.u8(0x83)
	p.u8(0xe8)
	p.u8(byte(int8(v)))
}

func (p *buf) cmpRaxImm(v int32) {
	p.u8(0x48)
	p.u8(0x3d)
	p.u32(uint32(v))
}

func (p *buf) jcc(cc byte, label string) {
	p.u8(0x0f)
	p.u8(cc)
	p.rel32(label)
}

func (p *buf) jmp(label string) {
	p.u8(0xe9)
	p.rel32(label)
}

func (p *buf) call(label string) {
	p.u8(0xe8)
	p.rel32(label)
}

func (p *buf) callReg(reg int) {
	p.u8(rex(false, 0, reg))
	p.u8(0xff)
	p.u8(0xd0 | byte(reg&7))
}

// load rax from [rax + rcx*8]
func (p *buf) movRaxIdx() {
	p.movRaxIdxScale(8)
}

func (p *buf) movRaxIdxScale(scale int) {
	switch scale {
	case 4:
		// movsxd rax, dword [rax+rcx*4]
		p.u8(0x48)
		p.u8(0x63)
		p.u8(0x04)
		p.u8(0x88)
	default:
		p.u8(0x48)
		p.u8(0x8b)
		p.u8(0x04)
		p.u8(0xc8) // rax + rcx*8
	}
}

func (p *buf) movIdxRax() { // mov [rax + rcx*8], rdx
	p.movIdxScale(8)
}

func (p *buf) movIdxScale(scale int) {
	switch scale {
	case 4:
		// mov dword [rax+rcx*4], edx
		p.u8(0x89)
		p.u8(0x14)
		p.u8(0x88)
	default:
		p.u8(0x48)
		p.u8(0x89)
		p.u8(0x14)
		p.u8(0xc8)
	}
}

func (p *buf) movzxRaxByte() { // movzx rax, byte [rax+rcx]
	p.u8(0x48)
	p.u8(0x0f)
	p.u8(0xb6)
	p.u8(0x04)
	p.u8(0x08)
}

func (p *buf) negRax() {
	p.u8(0x48)
	p.u8(0xf7)
	p.u8(0xd8)
}

func (p *buf) testRax() { // test rax, rax
	p.u8(0x48)
	p.u8(0x85)
	p.u8(0xc0)
}

func (p *buf) divRcx() { // unsigned div rcx
	p.u8(0x48)
	p.u8(0xf7)
	p.u8(0xf1)
}

func (p *buf) idivRcx() {
	p.u8(0x48)
	p.u8(0xf7)
	p.u8(0xf9)
}

func (p *buf) inc(reg int) {
	p.u8(rex(true, 0, reg))
	p.u8(0xff)
	p.u8(0xc0 | byte(reg&7))
}

func (p *buf) dec(reg int) {
	p.u8(rex(true, 0, reg))
	p.u8(0xff)
	p.u8(0xc8 | byte(reg&7))
}

func (p *buf) leaRsiRbp(disp int) {
	p.u8(0x48)
	p.u8(0x8d)
	p.u8(0xb5)
	p.u32(uint32(int32(disp)))
}

func (p *buf) movByteR10Imm(v byte) { // mov byte [r10], imm
	p.u8(0x41)
	p.u8(0xc6)
	p.u8(0x02)
	p.u8(v)
}

func (p *buf) movByteRbp(disp int, v byte) {
	p.u8(0xc6)
	p.u8(0x85)
	p.u32(uint32(int32(disp)))
	p.u8(v)
}

func (p *buf) shlRaxImm(n byte) {
	p.u8(0x48)
	p.u8(0xc1)
	p.u8(0xe0)
	p.u8(n)
}

func (p *buf) shrRaxImm(n byte) {
	p.u8(0x48)
	p.u8(0xc1)
	p.u8(0xe8)
	p.u8(n)
}

func (p *buf) shlRegImm(reg int, n byte) {
	p.u8(rex(true, 0, reg))
	p.u8(0xc1)
	p.u8(0xe0 | byte(reg&7))
	p.u8(n)
}

func (p *buf) movRaxAtRsp() { // mov rax, [rsp]
	p.u8(0x48)
	p.u8(0x8b)
	p.u8(0x04)
	p.u8(0x24)
}

func (p *buf) leaRdxRsp8() { // lea rdx, [rsp+8]
	p.u8(0x48)
	p.u8(0x8d)
	p.u8(0x54)
	p.u8(0x24)
	p.u8(0x08)
}

func (p *buf) movAtRcxRax() { // mov [rcx], rax
	p.u8(0x48)
	p.u8(0x89)
	p.u8(0x01)
}

func (p *buf) movRaxAtRcx() { // mov rax, [rcx]
	p.u8(0x48)
	p.u8(0x8b)
	p.u8(0x01)
}

func (p *buf) movRaxAtR10() { // mov rax, [r10]
	p.u8(0x49)
	p.u8(0x8b)
	p.u8(0x02)
}

func (p *buf) movRdxAtR10Disp(d byte) { // mov rdx, [r10+d]
	p.u8(0x49)
	p.u8(0x8b)
	p.u8(0x52)
	p.u8(d)
}

func (p *buf) movAtR10Reg(reg int) { // mov [r10], reg
	p.u8(rex(true, reg, r10))
	p.u8(0x89)
	p.u8(0x02 | byte((reg&7)<<3))
}

func (p *buf) movAtR10DispReg(d byte, reg int) { // mov [r10+d], reg
	p.u8(rex(true, reg, r10))
	p.u8(0x89)
	p.u8(0x42 | byte((reg&7)<<3))
	p.u8(d)
}

func (p *buf) movRdiAtRcxR8() { // mov rdi, [rcx+r8*8]
	p.u8(0x4a) // REX.W + REX.X so the SIB index is r8
	p.u8(0x8b)
	p.u8(0x3c)
	p.u8(0xc1)
}

func (p *buf) cmpByteRdiRaxImm(v byte) { // cmp byte [rdi+rax], imm
	p.u8(0x80)
	p.u8(0x3c)
	p.u8(0x07)
	p.u8(v)
}

func (p *buf) movDlAtRdiRax() { // mov dl, [rdi+rax]
	p.u8(0x8a)
	p.u8(0x14)
	p.u8(0x07)
}

func (p *buf) movAtR10RaxDl() { // mov [r10+rax], dl
	p.u8(0x41)
	p.u8(0x88)
	p.u8(0x14)
	p.u8(0x02)
}

func (p *buf) cmpAlImm(v byte) { p.u8(0x3c); p.u8(v) }

func (p *buf) subAlImm(v byte) { p.u8(0x2c); p.u8(v) }

func (p *buf) movzxEaxAtRdiRax() { // movzx eax, byte [rdi+rax]
	p.u8(0x0f)
	p.u8(0xb6)
	p.u8(0x04)
	p.u8(0x07)
}

func (p *buf) movByteAtRcx(v byte) { // mov byte [rcx], imm
	p.u8(0xc6)
	p.u8(0x01)
	p.u8(v)
}

func (p *buf) movByteAtRdiRax(v byte) { // mov byte [rdi+rax], imm
	p.u8(0xc6)
	p.u8(0x04)
	p.u8(0x07)
	p.u8(v)
}

func (p *buf) shlRaxCl() {
	p.u8(0x48)
	p.u8(0xd3)
	p.u8(0xe0)
}

func (p *buf) shrRaxCl() {
	p.u8(0x48)
	p.u8(0xd3)
	p.u8(0xe8)
}

func (p *buf) pushReg(reg int) {
	if reg >= 8 {
		p.u8(0x41)
	}
	p.u8(0x50 + byte(reg&7))
}

func (p *buf) popReg(reg int) {
	if reg >= 8 {
		p.u8(0x41)
	}
	p.u8(0x58 + byte(reg&7))
}
