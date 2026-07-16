//go:build (linux || (darwin && !ios) || freebsd || openbsd || netbsd || dragonfly || android) && arm64

#include "textflag.h"

TEXT ·call0(SB), NOSPLIT, $0-16
	MOVD fn+0(FP), R8
	CALL (R8)
	MOVD R0, ret+8(FP)
	RET

TEXT ·call1(SB), NOSPLIT, $0-24
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	CALL (R8)
	MOVD R0, ret+16(FP)
	RET

TEXT ·call2(SB), NOSPLIT, $0-32
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	CALL (R8)
	MOVD R0, ret+24(FP)
	RET

TEXT ·call3(SB), NOSPLIT, $0-40
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	CALL (R8)
	MOVD R0, ret+32(FP)
	RET

TEXT ·call4(SB), NOSPLIT, $0-48
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	MOVD a4+32(FP), R3
	CALL (R8)
	MOVD R0, ret+40(FP)
	RET

TEXT ·call5(SB), NOSPLIT, $0-56
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	MOVD a4+32(FP), R3
	MOVD a5+40(FP), R4
	CALL (R8)
	MOVD R0, ret+48(FP)
	RET

TEXT ·call6(SB), NOSPLIT, $0-64
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	MOVD a4+32(FP), R3
	MOVD a5+40(FP), R4
	MOVD a6+48(FP), R5
	CALL (R8)
	MOVD R0, ret+56(FP)
	RET

TEXT ·call7(SB), NOSPLIT, $0-72
	MOVD fn+0(FP), R8
	MOVD a1+8(FP), R0
	MOVD a2+16(FP), R1
	MOVD a3+24(FP), R2
	MOVD a4+32(FP), R3
	MOVD a5+40(FP), R4
	MOVD a6+48(FP), R5
	MOVD a7+56(FP), R6
	CALL (R8)
	MOVD R0, ret+64(FP)
	RET
