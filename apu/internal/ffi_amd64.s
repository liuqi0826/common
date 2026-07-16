//go:build (linux || (darwin && !ios) || freebsd || openbsd || netbsd || dragonfly || android) && amd64

#include "textflag.h"

TEXT ·call0(SB), NOSPLIT, $0-16
	MOVQ fn+0(FP), AX
	CALL AX
	MOVQ AX, ret+8(FP)
	RET

TEXT ·call1(SB), NOSPLIT, $0-24
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	CALL AX
	MOVQ AX, ret+16(FP)
	RET

TEXT ·call2(SB), NOSPLIT, $0-32
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	CALL AX
	MOVQ AX, ret+24(FP)
	RET

TEXT ·call3(SB), NOSPLIT, $0-40
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	CALL AX
	MOVQ AX, ret+32(FP)
	RET

TEXT ·call4(SB), NOSPLIT, $0-48
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	MOVQ a4+32(FP), CX
	CALL AX
	MOVQ AX, ret+40(FP)
	RET

TEXT ·call5(SB), NOSPLIT, $0-56
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	MOVQ a4+32(FP), CX
	MOVQ a5+40(FP), R8
	CALL AX
	MOVQ AX, ret+48(FP)
	RET

TEXT ·call6(SB), NOSPLIT, $0-64
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	MOVQ a4+32(FP), CX
	MOVQ a5+40(FP), R8
	MOVQ a6+48(FP), R9
	CALL AX
	MOVQ AX, ret+56(FP)
	RET

// func call7(fn, a1, a2, a3, a4, a5, a6, a7 uintptr) uintptr
// 调用带 7 个参数的 C 函数（第 7 个参数经栈传递）。
TEXT ·call7(SB), NOSPLIT, $16-72
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	MOVQ a4+32(FP), CX
	MOVQ a5+40(FP), R8
	MOVQ a6+48(FP), R9
	MOVQ a7+56(FP), R10
	MOVQ SP, BX
	SUBQ $16, SP
	ANDQ $~15, SP
	MOVQ R10, 0(SP)
	CALL AX
	MOVQ BX, SP
	MOVQ AX, ret+64(FP)
	RET
