//go:build arm64 && !purego

#include "textflag.h"

DATA ·asciiLoNEON+0(SB)/8, $0x2020202020202020
DATA ·asciiLoNEON+8(SB)/8, $0x2020202020202020
GLOBL ·asciiLoNEON(SB), RODATA, $16

DATA ·asciiHiNEON+0(SB)/8, $0x7e7e7e7e7e7e7e7e
DATA ·asciiHiNEON+8(SB)/8, $0x7e7e7e7e7e7e7e7e
GLOBL ·asciiHiNEON(SB), RODATA, $16

// func scanASCIINEON(p *byte, n int) int
TEXT ·scanASCIINEON(SB), NOSPLIT, $16-24
	MOVD p+0(FP), R0
	MOVD n+8(FP), R1
	MOVD $0, R2
	CMP $16, R1
	BLT neon_tail
	MOVD $·asciiLoNEON(SB), R5
	VLD1 (R5), [V1.B16]
	MOVD $·asciiHiNEON(SB), R6
	VLD1 (R6), [V3.B16]
neon_loop:
	VLD1 (R0), [V0.B16]
	VCMHI V1.B16, V0.B16, V2.B16
	VCMHI V0.B16, V3.B16, V4.B16
	VAND V4.B16, V2.B16, V2.B16
	VST1 [V2.B16], (RSP)
	MOVD (RSP), R4
	MOVD $-1, R7
	CMP R7, R4
	BNE neon_low
	MOVD 8(RSP), R4
	CMP R7, R4
	BNE neon_high
	ADD $16, R0
	ADD $16, R2
	SUB $16, R1
	CMP $16, R1
	BGE neon_loop
	B neon_tail
neon_low:
	MVN R4, R4
	RBIT R4, R4
	CLZ R4, R4
	LSR $3, R4, R4
	ADD R4, R2, R2
	B neon_done
neon_high:
	MVN R4, R4
	RBIT R4, R4
	CLZ R4, R4
	LSR $3, R4, R4
	ADD $8, R4, R4
	ADD R4, R2, R2
	B neon_done
neon_tail:
	CMP $0, R1
	BEQ neon_done
neon_tail_loop:
	MOVBU (R0), R4
	CMP $0x20, R4
	BLT neon_done
	CMP $0x7e, R4
	BGT neon_done
	ADD $1, R0
	ADD $1, R2
	SUB $1, R1
	CBNZ R1, neon_tail_loop
neon_done:
	MOVD R2, ret+16(FP)
	RET
