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

TEXT ·fillASCIIRunesAVX2(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVQ src+16(FP), DX
	CMPQ CX, $4
	JB fill_runes_tail
fill_runes_loop:
	MOVBLZX 0(DX), R8
	MOVL R8, 24(DI)
	MOVBLZX 1(DX), R9
	MOVL R9, 64(DI)
	MOVBLZX 2(DX), R10
	MOVL R10, 104(DI)
	MOVBLZX 3(DX), R11
	MOVL R11, 144(DI)
	ADDQ $4, DX
	ADDQ $160, DI
	SUBQ $4, CX
	CMPQ CX, $4
	JAE fill_runes_loop
fill_runes_tail:
	TESTQ CX, CX
	JZ fill_runes_done
fill_runes_tail_loop:
	MOVBLZX (DX), R8
	MOVL R8, 24(DI)
	INCQ DX
	ADDQ $40, DI
	DECQ CX
	JNZ fill_runes_tail_loop
fill_runes_done:
	RET

TEXT ·zeroCellsAVX2(SB), NOSPLIT, $0-16
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	// The cells are contiguous, so zero them as one 40*n byte region.
	// This needs 1.25 stores per cell instead of two (32B + 8B).
	IMULQ $40, CX
	VPXOR Y0, Y0, Y0
	TESTQ CX, CX
	JZ zero_done
	CMPQ CX, $40
	JNE zero_wide
	// One cell is common for small erase paths; two overlapping stores
	// avoid the loop setup in that case.
	VMOVDQU Y0, (DI)
	VMOVDQU Y0, 8(DI)
	RET
zero_wide:
	CMPQ CX, $128
	JB zero_32
	VMOVDQU Y0, (DI)
	VMOVDQU Y0, 32(DI)
	VMOVDQU Y0, 64(DI)
	VMOVDQU Y0, 96(DI)
	ADDQ $128, DI
	SUBQ $128, CX
	JMP zero_wide
zero_32:
	CMPQ CX, $32
	JBE zero_tail
	VMOVDQU Y0, (DI)
	ADDQ $32, DI
	SUBQ $32, CX
	JMP zero_32
zero_tail:
	TESTQ CX, CX
	JZ zero_done
	// Overlap the last full-width store with the bytes already zeroed.
	ADDQ CX, DI
	VMOVDQU Y0, -32(DI)
zero_done:
	RET
