//go:build amd64 && !purego

#include "textflag.h"

TEXT ·fillCellsAVX2(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVQ tmpl+16(FP), SI
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), X1
	MOVQ 48(SI), R8
fill_loop:
	VMOVDQU Y0, (DI)
	VMOVDQU X1, 32(DI)
	MOVQ R8, 48(DI)
	ADDQ $56, DI
	DECQ CX
	JNZ fill_loop
	RET

TEXT ·fillASCIIAVX2(SB), NOSPLIT, $0-32
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVQ tmpl+16(FP), SI
	MOVQ src+24(FP), DX
	VMOVDQU (SI), Y0
	VMOVDQU 32(SI), X1
	MOVQ 48(SI), R8
fill_ascii_loop:
	VMOVDQU Y0, (DI)
	VMOVDQU X1, 32(DI)
	MOVQ R8, 48(DI)
	MOVBLZX (DX), R9
	MOVL R9, (DI)
	INCQ DX
	ADDQ $56, DI
	DECQ CX
	JNZ fill_ascii_loop
	RET

TEXT ·zeroCellsAVX2(SB), NOSPLIT, $0-16
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	VPXOR Y0, Y0, Y0
	VPXOR X1, X1, X1
	XORQ R8, R8
zero_loop:
	VMOVDQU Y0, (DI)
	VMOVDQU X1, 32(DI)
	MOVQ R8, 48(DI)
	ADDQ $56, DI
	DECQ CX
	JNZ zero_loop
	RET
