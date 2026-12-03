//go:build amd64 && !purego

#include "textflag.h"

// func fillCellsAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer)
// Each cell is 56 bytes: 32 + 16 + 8.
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
