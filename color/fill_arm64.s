//go:build arm64 && !purego

#include "textflag.h"

// func fillRGBA_NEON(dst *RGBA, n int, c uint32)
// n must be a multiple of 4.
TEXT ·fillRGBA_NEON(SB), NOSPLIT, $0-20
	MOVD dst+0(FP), R0
	MOVD n+8(FP), R1
	MOVW c+16(FP), R2
	VMOV R2, V0.S[0]
	VDUP V0.S[0], V0.S4
	LSR $2, R1, R3
	CBZ R3, fill_neon_done
fill_neon_loop:
	VST1 [V0.S4], (R0)
	ADD $16, R0
	SUB $1, R3
	CBNZ R3, fill_neon_loop
fill_neon_done:
	RET

// func blendOverRGBA_NEON(dst *RGBA, n int, src uint32, alpha uint32)
// n must be a multiple of 4. src has 0xff in its alpha byte.
TEXT ·blendOverRGBA_NEON(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD n+8(FP), R1
	MOVW src+16(FP), R2
	MOVW alpha+20(FP), R3

	// V5/V6 = src RGB bytes expanded to 16-bit lanes, multiplied by alpha.
	VMOV R2, V4.S[0]
	VDUP V4.S[0], V4.S4
	VUSHLL $0, V4.B8, V5.H8
	VUSHLL2 $0, V4.B16, V6.H8
	VMOV R3, V7.H[0]
	VDUP V7.H[0], V7.H8
	VMUL V7.H8, V5.H8, V5.H8
	VMUL V7.H8, V6.H8, V6.H8

	// V8 = 255-alpha, V9 = 1.
	MOVD $255, R4
	SUB R3, R4, R4
	VMOV R4, V8.H[0]
	VDUP V8.H[0], V8.H8
	MOVD $1, R5
	VMOV R5, V9.H[0]
	VDUP V9.H[0], V9.H8

	LSR $2, R1, R7
	CBZ R7, blend_neon_done
blend_neon_loop:
	VLD1 (R0), [V0.B16]
	VUSHLL $0, V0.B8, V1.H8
	VUSHLL2 $0, V0.B16, V2.H8

	VMUL V8.H8, V1.H8, V1.H8
	VADD V5.H8, V1.H8, V1.H8
	VUSHR $8, V1.H8, V3.H8
	VADD V3.H8, V1.H8, V1.H8
	VADD V9.H8, V1.H8, V1.H8

	VMUL V8.H8, V2.H8, V2.H8
	VADD V6.H8, V2.H8, V2.H8
	VUSHR $8, V2.H8, V3.H8
	VADD V3.H8, V2.H8, V2.H8
	VADD V9.H8, V2.H8, V2.H8

	VSHRN $8, V1.H8, V0.B8
	VSHRN2 $8, V2.H8, V0.B16

	VST1 [V0.B16], (R0)
	ADD $16, R0
	SUB $1, R7
	CBNZ R7, blend_neon_loop
blend_neon_done:
	RET
