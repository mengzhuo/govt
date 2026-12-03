//go:build amd64 && !purego

#include "textflag.h"

// func fillRGBA(dst *RGBA, n int, c uint32)
// n must be a multiple of 4.
TEXT ·fillRGBA(SB), NOSPLIT, $0-20
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVL c+16(FP), AX
	MOVD AX, X0
	PSHUFD $0, X0, X0
	MOVQ CX, DX
	SHRQ $2, DX
	JZ fill_tail
fill_loop:
	MOVOU X0, 0(DI)
	ADDQ $16, DI
	DECQ DX
	JNZ fill_loop
fill_tail:
	ANDQ $3, CX
	JZ fill_done
fill_tail_loop:
	MOVL AX, 0(DI)
	ADDQ $4, DI
	DECQ CX
	JNZ fill_tail_loop
fill_done:
	RET

// func blendOverRGBA(dst *RGBA, n int, src uint32, alpha uint32)
// n must be a multiple of 4. src has 0xff in its alpha byte.
TEXT ·blendOverRGBA(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVL src+16(FP), AX
	MOVL alpha+20(FP), BX

	// X0 = src dword broadcast, then expanded to 16-bit lanes and
	// multiplied by alpha.
	MOVD AX, X0
	PSHUFD $0, X0, X0
	PXOR X6, X6
	PUNPCKLBW X6, X0
	MOVD BX, X1
	PSHUFLW $0, X1, X1
	PSHUFD $0, X1, X1
	PMULLW X1, X0

	// X2 = (255 - alpha) broadcast to 16-bit lanes.
	MOVL $255, DX
	SUBL BX, DX
	MOVD DX, X2
	PSHUFLW $0, X2, X2
	PSHUFD $0, X2, X2

	// X7 = 1 broadcast.
	MOVL $1, DX
	MOVD DX, X7
	PSHUFLW $0, X7, X7
	PSHUFD $0, X7, X7

	MOVQ CX, DX
	SHRQ $2, DX
	JZ blend_done
blend_loop:
	MOVOU 0(DI), X4
	MOVO X4, X5
	PUNPCKLBW X6, X4
	PUNPCKHBW X6, X5

	// dst*(255-a) + src*a, then divide by 255:
	// (x + 1 + (x>>8)) >> 8.
	PMULLW X2, X4
	PADDW X0, X4
	MOVO X4, X8
	PSRLW $8, X8
	PADDW X8, X4
	PADDW X7, X4
	PSRLW $8, X4

	PMULLW X2, X5
	PADDW X0, X5
	MOVO X5, X8
	PSRLW $8, X8
	PADDW X8, X5
	PADDW X7, X5
	PSRLW $8, X5

	PACKUSWB X5, X4
	MOVOU X4, 0(DI)
	ADDQ $16, DI
	DECQ DX
	JNZ blend_loop
blend_done:
	RET

// func fillRGBA_AVX2(dst *RGBA, n int, c uint32)
// n must be a multiple of 8.
TEXT ·fillRGBA_AVX2(SB), NOSPLIT, $0-20
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVL c+16(FP), AX
	VMOVD AX, X0
	VPBROADCASTD X0, Y0
	MOVQ CX, DX
	SHRQ $3, DX
	JZ fill_avx_done
fill_avx_loop:
	VMOVDQU Y0, (DI)
	ADDQ $32, DI
	DECQ DX
	JNZ fill_avx_loop
fill_avx_done:
	RET

// func blendOverRGBA_AVX2(dst *RGBA, n int, src uint32, alpha uint32)
// n must be a multiple of 8. src has 0xff in its alpha byte.
TEXT ·blendOverRGBA_AVX2(SB), NOSPLIT, $0-24
	MOVQ dst+0(FP), DI
	MOVQ n+8(FP), CX
	MOVL src+16(FP), AX
	MOVL alpha+20(FP), BX

	// Y0 = src bytes expanded to 16-bit lanes, multiplied by alpha.
	VMOVD AX, X0
	VPBROADCASTD X0, Y0
	VPXOR Y6, Y6, Y6
	VPUNPCKLBW Y6, Y0, Y0
	VMOVD BX, X1
	VPBROADCASTW X1, Y1
	VPMULLW Y1, Y0, Y0

	// Y2 = 255-alpha broadcast, Y7 = 1 broadcast.
	MOVL $255, DX
	SUBL BX, DX
	VMOVD DX, X2
	VPBROADCASTW X2, Y2
	MOVL $1, DX
	VMOVD DX, X7
	VPBROADCASTW X7, Y7

	MOVQ CX, DX
	SHRQ $3, DX
	JZ blend_avx_done
blend_avx_loop:
	VMOVDQU (DI), Y3
	VPUNPCKLBW Y6, Y3, Y4
	VPUNPCKHBW Y6, Y3, Y5

	VPMULLW Y2, Y4, Y4
	VPADDW Y0, Y4, Y4
	VPSRLW $8, Y4, Y8
	VPADDW Y8, Y4, Y4
	VPADDW Y7, Y4, Y4
	VPSRLW $8, Y4, Y4

	VPMULLW Y2, Y5, Y5
	VPADDW Y0, Y5, Y5
	VPSRLW $8, Y5, Y8
	VPADDW Y8, Y5, Y5
	VPADDW Y7, Y5, Y5
	VPSRLW $8, Y5, Y5

	VPACKUSWB Y5, Y4, Y4
	VMOVDQU Y4, (DI)
	ADDQ $32, DI
	DECQ DX
	JNZ blend_avx_loop
blend_avx_done:
	RET
