//go:build arm64 && !purego && goexperiment.simd

#include "textflag.h"

// func scanASCIISVE(p *byte, n int) int
TEXT ·scanASCIISVE(SB), NOSPLIT, $0-24
	MOVD p+0(FP), R0
	MOVD n+8(FP), R10
	MOVD $0, R2
sve_loop:
	PWHILELT R10, R2, P4.B
	PCNTP P4.B, P4, R6
	CBZ R6, sve_done
	ZLD1B (R0)(R2), P4.Z, [Z1.B]
	ZCMPLO $0x20, Z1.B, P4.Z, P5.B
	ZCMPHI $0x7e, Z1.B, P4.Z, P6.B
	PORR P6.B, P5.B, P4.Z, P5.B
	PPTEST P5.B, P4
	BEQ sve_advance

	// A non-printable byte is somewhere in this chunk. Scan it scalar; this
	// path is rare (escape sequences) and bounded by the SVE vector length.
	MOVD R2, R3
sve_scalar:
	CMP R10, R3
	BGE sve_scalar_done
	MOVBU (R0)(R3), R4
	CMP $0x20, R4
	BLT sve_scalar_done
	CMP $0x7e, R4
	BGT sve_scalar_done
	ADD $1, R3
	B sve_scalar
sve_scalar_done:
	MOVD R3, ret+16(FP)
	RET

sve_advance:
	ADD R6, R2, R2
	B sve_loop
sve_done:
	MOVD R2, ret+16(FP)
	RET
