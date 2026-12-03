//go:build amd64

#include "textflag.h"

// func hasAVX2() bool
TEXT ·hasAVX2(SB), NOSPLIT, $0-1
	// CPUID leaf 0: highest basic leaf; AVX2 detection needs leaf 7.
	MOVL $0, AX
	CPUID
	CMPL AX, $7
	JB no
	// CPUID leaf 1: OSXSAVE (ECX bit 27) and AVX (ECX bit 28).
	MOVL $1, AX
	CPUID
	MOVL CX, DX
	ANDL $0x18000000, DX
	CMPL DX, $0x18000000
	JNE no
	// XCR0 must have SSE (bit 1) and AVX (bit 2) state enabled.
	XORL CX, CX
	XGETBV
	ANDL $6, AX
	CMPL AX, $6
	JNE no
	// CPUID leaf 7 subleaf 0: AVX2 is EBX bit 5.
	MOVL $7, AX
	XORL CX, CX
	CPUID
	MOVL BX, AX
	ANDL $0x20, AX
	JZ no
	MOVB $1, ret+0(FP)
	RET
no:
	MOVB $0, ret+0(FP)
	RET
