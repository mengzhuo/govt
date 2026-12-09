//go:build arm64 && !purego

#include "textflag.h"

TEXT ·fillCellsNEON(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD n+8(FP), R1
	MOVD tmpl+16(FP), R2
	VLD1 (R2), [V0.B16]
	ADD $16, R2, R6
	VLD1 (R6), [V1.B16]
	MOVD 32(R2), R3
fill_neon_loop:
	VST1 [V0.B16], (R0)
	ADD $16, R0, R7
	VST1 [V1.B16], (R7)
	MOVD R3, 32(R0)
	ADD $40, R0
	SUB $1, R1
	CBNZ R1, fill_neon_loop
	RET

TEXT ·fillASCIINEON(SB), NOSPLIT, $0-32
	MOVD dst+0(FP), R0
	MOVD n+8(FP), R1
	MOVD tmpl+16(FP), R2
	MOVD src+24(FP), R4
	VLD1 (R2), [V0.B16]
	ADD $16, R2, R6
	VLD1 (R6), [V1.B16]
	MOVD 32(R2), R3
fill_ascii_neon_loop:
	VST1 [V0.B16], (R0)
	ADD $16, R0, R7
	VST1 [V1.B16], (R7)
	MOVD R3, 32(R0)
	MOVBU (R4), R5
	MOVW R5, 24(R0)
	ADD $1, R4
	ADD $40, R0
	SUB $1, R1
	CBNZ R1, fill_ascii_neon_loop
	RET

TEXT ·zeroCellsNEON(SB), NOSPLIT, $0-16
	MOVD dst+0(FP), R0
	MOVD n+8(FP), R1
	VEOR V0.B16, V0.B16, V0.B16
	MOVD $0, R3
zero_neon_loop:
	VST1 [V0.B16], (R0)
	ADD $16, R0, R7
	VST1 [V0.B16], (R7)
	MOVD R3, 32(R0)
	ADD $40, R0
	SUB $1, R1
	CBNZ R1, zero_neon_loop
	RET
