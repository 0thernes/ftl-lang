//go:build linux && amd64

#include "textflag.h"

// func call0(pc uintptr) int64
TEXT ·call0(SB),NOSPLIT,$0-16
	MOVQ	pc+0(FP), AX
	CALL	AX
	MOVQ	AX, ret+8(FP)
	RET
