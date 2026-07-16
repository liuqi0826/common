//go:build darwin && arm64

#include "textflag.h"

// System V / Apple ARM64: args in R0-R7, call via BLR.
TEXT ·ccall6(SB), NOSPLIT, $0-64
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	MOVD a4+32(FP), R3
	MOVD a5+40(FP), R4
	MOVD a6+48(FP), R5
	BL (R8)
	MOVD R0, ret+56(FP)
	RET

TEXT ·ccall9(SB), $48-88
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	MOVD a4+32(FP), R3
	MOVD a5+40(FP), R4
	MOVD a6+48(FP), R5
	MOVD a7+56(FP), R6
	MOVD a8+64(FP), R7
	// 9th arg on stack at [sp, #0] after call push — place before BLR
	MOVD a9+72(FP), R9
	MOVD R9, 0(RSP)
	BL (R8)
	MOVD R0, ret+80(FP)
	RET
