package native

// The Levenshtein harness needs args, files, line splits, decimal
// parsing, and the CSV report. Those are Linux syscalls. The same
// integer program still lowers through the C backend for the scoreboard.

func (c *comp) emitHarness() {
	c.emitWrite()
	c.emitArgs()
	c.emitReadFile()
	c.emitSplitLines()
	c.emitParseInt()
	c.emitReport()
}

func (c *comp) emitWrite() {
	// rt_write(rdi=ptr, rsi=len)
	c.p.label("rt_write")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.movRegReg(r8, rdi)
	c.p.movRegReg(r9, rsi)
	c.p.xorRR(r10, r10)
	loop := c.fresh()
	done := c.fresh()
	c.p.label(loop)
	c.p.cmpRR(r10, r9)
	c.p.jcc(0x8d, done) // jge
	c.p.movRegImm(rax, 1)
	c.p.movRegImm(rdi, 1)
	c.p.movRegReg(rsi, r8)
	c.p.addRR(rsi, r10)
	c.p.movRegReg(rdx, r9)
	c.p.subRR(rdx, r10)
	c.p.syscall()
	c.p.cmpRaxImm(0)
	c.p.jcc(0x8e, done) // jle
	c.p.addRR(r10, rax)
	c.p.jmp(loop)
	c.p.label(done)
	c.p.popRbp()
	c.p.ret()

	c.p.label("rt_nl")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.subRsp(16)
	c.p.movByteRbp(-1, '\n')
	c.p.leaRsiRbp(-1)
	c.p.movRegImm(rdx, 1)
	c.p.movRegImm(rax, 1)
	c.p.movRegImm(rdi, 1)
	c.p.syscall()
	c.p.addRsp(16)
	c.p.popRbp()
	c.p.ret()
}

func (c *comp) fail(msg string) {
	lab := c.intern(msg)
	c.p.movRegLabel(rdi, lab)
	c.p.movRegImm(rsi, int64(len(msg)))
	c.p.call("rt_write")
	c.p.movRegImm(rdi, 1)
	c.p.movRegImm(rax, 60)
	c.p.syscall()
}

func (c *comp) emitArgs() {
	// rt_args -> rax ptr of {ptr,len} pairs, rdx argc.
	c.p.label("rt_args")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.subRsp(48)
	c.p.movRegLabel(rcx, "g_argc")
	c.p.movRaxAtRcx()
	c.p.movRbpReg(-8, rax) // argc
	c.p.movRegReg(rdi, rax)
	c.p.movRegImm(rsi, 16)
	c.p.call("rt_alloc")
	c.p.movRbpReg(-16, rax) // buf
	c.p.xorRR(r8, r8)
	loop := c.fresh()
	done := c.fresh()
	slen := c.fresh()
	sld := c.fresh()
	c.p.label(loop)
	c.p.movRegRbp(rax, -8)
	c.p.cmpRR(r8, rax)
	c.p.jcc(0x8d, done)
	c.p.movRegLabel(rcx, "g_argv")
	c.p.movRaxAtRcx()
	c.p.movRegReg(rcx, rax)
	c.p.movRdiAtRcxR8()
	c.p.xorRR(rax, rax)
	c.p.label(slen)
	c.p.cmpByteRdiRaxImm(0)
	c.p.jcc(0x84, sld) // je
	c.p.inc(rax)
	c.p.jmp(slen)
	c.p.label(sld)
	c.p.movRegRbp(r10, -16)
	c.p.movRegReg(rcx, r8)
	c.p.shlRegImm(rcx, 4)
	c.p.addRR(r10, rcx)
	c.p.movAtR10Reg(rdi)
	c.p.movAtR10DispReg(8, rax)
	c.p.inc(r8)
	c.p.jmp(loop)
	c.p.label(done)
	c.p.movRegRbp(rax, -16)
	c.p.movRegRbp(rdx, -8)
	c.p.addRsp(48)
	c.p.popRbp()
	c.p.ret()
}

func (c *comp) emitReadFile() {
	// rt_read_file(rdi=ptr, rsi=len) -> rax ptr, rdx len. Missing file exits 1.
	c.p.label("rt_read_file")
	c.p.pushRbp()
	c.p.movRbpRsp()
	c.p.subRsp(4160)
	c.p.movRbpReg(-4104, rsi) // path len
	c.p.leaR10Rbp(-4096)
	c.p.xorRR(rax, rax)
	copyL := c.fresh()
	copyD := c.fresh()
	c.p.label(copyL)
	c.p.movRegRbp(rcx, -4104)
	c.p.cmpRR(rax, rcx)
	c.p.jcc(0x8d, copyD)
	c.p.cmpRaxImm(4095)
	c.p.jcc(0x8d, copyD)
	c.p.movDlAtRdiRax()
	c.p.movAtR10RaxDl()
	c.p.inc(rax)
	c.p.jmp(copyL)
	c.p.label(copyD)
	c.p.movByteAtR10Rax(0)
	// open(path, O_RDONLY, 0)
	c.p.movRegReg(rdi, r10)
	c.p.xorRR(rsi, rsi)
	c.p.xorRR(rdx, rdx)
	c.p.movRegImm(rax, 2)
	c.p.syscall()
	fail := c.fresh()
	c.p.cmpRaxImm(0)
	c.p.jcc(0x8c, fail)    // jl
	c.p.movRbpReg(-8, rax) // fd
	// lseek end
	c.p.movRegReg(rdi, rax)
	c.p.xorRR(rsi, rsi)
	c.p.movRegImm(rdx, 2)
	c.p.movRegImm(rax, 8)
	c.p.syscall()
	c.p.movRbpReg(-16, rax) // size
	c.p.movRegRbp(rdi, -8)
	c.p.xorRR(rsi, rsi)
	c.p.xorRR(rdx, rdx)
	c.p.movRegImm(rax, 8)
	c.p.syscall()
	// mmap anonymous size+1
	c.p.movRegRbp(rsi, -16)
	c.p.inc(rsi)
	c.p.xorRR(rdi, rdi)
	c.p.movRegImm(rdx, 3)
	c.p.movRegImm(r10, 0x22)
	c.p.movRegImm(r8, -1)
	c.p.xorRR(r9, r9)
	c.p.movRegImm(rax, 9)
	c.p.syscall()
	c.p.movRbpReg(-24, rax)
	c.p.xorRR(r8, r8) // offset
	rd := c.fresh()
	rdD := c.fresh()
	c.p.label(rd)
	c.p.movRegRbp(rcx, -16)
	c.p.cmpRR(r8, rcx)
	c.p.jcc(0x8d, rdD)
	c.p.movRegRbp(rdi, -8)
	c.p.movRegRbp(rsi, -24)
	c.p.addRR(rsi, r8)
	c.p.movRegReg(rdx, rcx)
	c.p.subRR(rdx, r8)
	c.p.xorRR(rax, rax)
	c.p.syscall()
	c.p.cmpRaxImm(0)
	c.p.jcc(0x8e, rdD) // jle
	c.p.addRR(r8, rax)
	c.p.jmp(rd)
	c.p.label(rdD)
	c.p.movRegRbp(rdi, -8)
	c.p.movRegImm(rax, 3)
	c.p.syscall()
	c.p.movRegRbp(rax, -24)
	c.p.movRegRbp(rdx, -16)
	c.p.movRegReg(rcx, rax)
	c.p.addRR(rcx, rdx)
	c.p.movByteAtRcx(0)
	c.p.addRsp(4160)
	c.p.popRbp()
	c.p.ret()
	c.p.label(fail)
	c.fail("ftl: could not open file\n")
	c.p.addRsp(4160)
	c.p.popRbp()
	c.p.ret()
}

func (p *buf) leaR10Rbp(disp int) {
	p.u8(0x4c)
	p.u8(0x8d)
	p.u8(0x95)
	p.u32(uint32(int32(disp)))
}

func (p *buf) movByteAtR10Rax(v byte) { // mov byte [r10+rax], imm
	p.u8(0x41)
	p.u8(0xc6)
	p.u8(0x04)
	p.u8(0x02)
	p.u8(v)
}

func (c *comp) emitSplitLines() {
	c.p.label("rt_split_lines")
	c.fail("ftl: native split_lines is not implemented\n")
	c.p.xorRR(rax, rax)
	c.p.xorRR(rdx, rdx)
	c.p.ret()
}

func (c *comp) emitParseInt() {
	c.p.label("rt_parse_int")
	c.fail("ftl: native parse_int is not implemented\n")
	c.p.xorRR(rax, rax)
	c.p.ret()
}

func (c *comp) emitReport() {
	c.p.label("rt_report")
	c.fail("ftl: native report is not implemented\n")
	c.p.ret()
}
