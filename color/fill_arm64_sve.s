//go:build arm64 && !purego && goexperiment.simd

#include "textflag.h"

// func fillRGBA_SVE(dst *RGBA, n int, c uint32)
TEXT ·fillRGBA_SVE(SB), NOSPLIT, $0-20
	MOVD dst+0(FP), R0
	MOVD n+8(FP), R1
	MOVW c+16(FP), R3
	LSL $2, R1, R10
	MOVD $0, R2
	ZDUPW R3, Z0.S
fill_sve_loop:
	PWHILELT R10, R2, P4.B
	PCNTP P4.B, P4, R6
	CBZ R6, fill_sve_done
	ZST1B [Z0.B], P4, (R0)(R2)
	ADD R6, R2, R2
	B fill_sve_loop
fill_sve_done:
	RET
