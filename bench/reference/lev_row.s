# One Wagner-Fischer row. Same recurrence as the C reference, scheduled by hand.
# void lev_row(int *prev, int *curr, const char *s, int m, int ch, int row);
# rdi prev, rsi curr, rdx s, ecx m, r8d ch, r9d row
.globl lev_row
.type lev_row, @function
lev_row:
	pushq %rbx
	movl %r9d, (%rsi)
	movl $1, %eax
	cmpl %ecx, %eax
	jg .Ldone
.Lloop:
	movzbl -1(%rdx, %rax), %r10d
	xorl %r11d, %r11d
	cmpl %r8d, %r10d
	setne %r11b
	movl -4(%rdi, %rax, 4), %r10d
	addl %r11d, %r10d
	movl (%rdi, %rax, 4), %r11d
	incl %r11d
	movl -4(%rsi, %rax, 4), %ebx
	incl %ebx
	cmpl %r11d, %r10d
	cmovg %r11d, %r10d
	cmpl %ebx, %r10d
	cmovg %ebx, %r10d
	movl %r10d, (%rsi, %rax, 4)
	incl %eax
	cmpl %ecx, %eax
	jle .Lloop
.Ldone:
	popq %rbx
	ret
.size lev_row, .-lev_row
.section .note.GNU-stack,"",@progbits
