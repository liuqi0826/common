//go:build linux && !android && amd64

#include "textflag.h"

// Dedicated wrappers: SDYNIMPORT symbols must be loaded via MOVQ (GOT), not passed as Go args.

// func doDlopen(name *byte, flags uintptr) uintptr
TEXT ·doDlopen(SB), NOSPLIT, $0-24
	MOVQ ·_dlopen(SB), AX
	MOVQ name+0(FP), DI
	MOVQ flags+8(FP), SI
	XORQ DX, DX
	CALL AX
	MOVQ AX, ret+16(FP)
	RET

// func doDlsym(handle uintptr, name *byte) uintptr
TEXT ·doDlsym(SB), NOSPLIT, $0-24
	MOVQ ·_dlsym(SB), AX
	MOVQ handle+0(FP), DI
	MOVQ name+8(FP), SI
	XORQ DX, DX
	CALL AX
	MOVQ AX, ret+16(FP)
	RET

// func doDlclose(handle uintptr) uintptr
TEXT ·doDlclose(SB), NOSPLIT, $0-16
	MOVQ ·_dlclose(SB), AX
	MOVQ handle+0(FP), DI
	XORQ SI, SI
	XORQ DX, DX
	CALL AX
	MOVQ AX, ret+8(FP)
	RET

// func doDlerror() uintptr
TEXT ·doDlerror(SB), NOSPLIT, $0-8
	MOVQ ·_dlerror(SB), AX
	XORQ DI, DI
	XORQ SI, SI
	XORQ DX, DX
	CALL AX
	MOVQ AX, ret+0(FP)
	RET

// func ccall6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr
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

// func ccall9(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr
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
