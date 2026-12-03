//go:build amd64 && !purego

#include "textflag.h"

// func scanASCIISSE2(p *byte, n int) int
TEXT ·scanASCIISSE2(SB), NOSPLIT, $0-24
	MOVQ p+0(FP), SI
	MOVQ n+8(FP), CX
	XORQ AX, AX
	CMPQ CX, $16
	JB sse_tail
	MOVL $0x1f1f1f1f, DX
	MOVD DX, X0
	PSHUFD $0, X0, X0
	MOVL $0x7f7f7f7f, DX
	MOVD DX, X1
	PSHUFD $0, X1, X1
sse_loop:
	MOVOU (SI), X2
	MOVO X2, X3
	PCMPGTB X0, X3
	MOVO X1, X4
	PCMPGTB X2, X4
	PAND X4, X3
	PMOVMSKB X3, BX
	CMPL BX, $0xffff
	JNE sse_found
	ADDQ $16, SI
	ADDQ $16, AX
	SUBQ $16, CX
	CMPQ CX, $16
	JAE sse_loop
	JMP sse_tail
sse_found:
	NOTL BX
	ANDL $0xffff, BX
	BSFL BX, BX
	ADDQ BX, AX
	MOVQ AX, ret+16(FP)
	RET
sse_tail:
	TESTQ CX, CX
	JZ sse_done
sse_tail_loop:
	MOVBLZX (SI), BX
	CMPL BX, $0x20
	JB sse_done
	CMPL BX, $0x7e
	JA sse_done
	INCQ SI
	INCQ AX
	DECQ CX
	JNZ sse_tail_loop
sse_done:
	MOVQ AX, ret+16(FP)
	RET

// func scanASCIIAVX2(p *byte, n int) int
TEXT ·scanASCIIAVX2(SB), NOSPLIT, $0-24
	MOVQ p+0(FP), SI
	MOVQ n+8(FP), CX
	XORQ AX, AX
	CMPQ CX, $32
	JB avx_tail
	MOVL $0x1f1f1f1f, DX
	MOVD DX, X0
	VPBROADCASTB X0, Y0
	MOVL $0x7f7f7f7f, DX
	MOVD DX, X1
	VPBROADCASTB X1, Y1
avx_loop:
	VMOVDQU (SI), Y2
	VPCMPGTB Y0, Y2, Y3
	VPCMPGTB Y2, Y1, Y4
	VPAND Y4, Y3, Y3
	VPMOVMSKB Y3, BX
	CMPL BX, $-1
	JNE avx_found
	ADDQ $32, SI
	ADDQ $32, AX
	SUBQ $32, CX
	CMPQ CX, $32
	JAE avx_loop
	JMP avx_tail
avx_found:
	NOTL BX
	BSFL BX, BX
	ADDQ BX, AX
	MOVQ AX, ret+16(FP)
	RET
avx_tail:
	TESTQ CX, CX
	JZ avx_done
avx_tail_loop:
	MOVBLZX (SI), BX
	CMPL BX, $0x20
	JB avx_done
	CMPL BX, $0x7e
	JA avx_done
	INCQ SI
	INCQ AX
	DECQ CX
	JNZ avx_tail_loop
avx_done:
	MOVQ AX, ret+16(FP)
	RET
