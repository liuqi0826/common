//go:build darwin && amd64

#include "textflag.h"

TEXT ·ccall6(SB), NOSPLIT, $0-64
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

TEXT ·ccall9(SB), $48-88
	MOVQ fn+0(FP), AX
	MOVQ a1+8(FP), DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	MOVQ a4+32(FP), CX
	MOVQ a5+40(FP), R8
	MOVQ a6+48(FP), R9
	MOVQ a7+56(FP), R10
	MOVQ R10, 0(SP)
	MOVQ a8+64(FP), R10
	MOVQ R10, 8(SP)
	MOVQ a9+72(FP), R10
	MOVQ R10, 16(SP)
	CALL AX
	MOVQ AX, ret+80(FP)
	RET
