//go:build darwin && amd64

#include "textflag.h"

// func msgSendDrawableSize(msgSend, recv, sel uintptr, w, h float64)
TEXT ·msgSendDrawableSize(SB), NOSPLIT, $0-40
	MOVQ msgSend+0(FP), AX
	MOVQ recv+8(FP), DI
	MOVQ sel+16(FP), SI
	MOVSD w+24(FP), X0
	MOVSD h+32(FP), X1
	CALL AX
	RET
