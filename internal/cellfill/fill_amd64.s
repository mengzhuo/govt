//go:build amd64 && !purego

#include "textflag.h"

TEXT ·fillCellsAVX2(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVQ tmpl+16(FP), SI
	VMOVDQU (SI), Y0
	MOVQ 32(SI), R8
fill_loop:
	VMOVDQU Y0, (DI)
	MOVQ R8, 32(DI)
	ADDQ $40, DI
	DECQ CX
	JNZ fill_loop
	RET

TEXT ·fillASCIIAVX2(SB), NOSPLIT, $0-32
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVQ tmpl+16(FP), SI
	MOVQ src+24(FP), DX
	VMOVDQU (SI), Y0
	MOVQ 32(SI), R8
fill_ascii_loop:
	VMOVDQU Y0, (DI)
	MOVQ R8, 32(DI)
	MOVBLZX (DX), R9
	MOVL R9, 24(DI)
	INCQ DX
	ADDQ $40, DI
	DECQ CX
	JNZ fill_ascii_loop
	RET

TEXT ·zeroCellsAVX2(SB), NOSPLIT, $0-16
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	VPXOR Y0, Y0, Y0
	XORQ R8, R8
zero_loop:
	VMOVDQU Y0, (DI)
	MOVQ R8, 32(DI)
	ADDQ $40, DI
	DECQ CX
	JNZ zero_loop
	RET
