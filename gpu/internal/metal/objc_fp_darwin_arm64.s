//go:build darwin && arm64

#include "textflag.h"

// func msgSendDrawableSize(msgSend, recv, sel uintptr, w, h float64)
TEXT ·msgSendDrawableSize(SB), NOSPLIT, $0-40
	MOVD msgSend+0(FP), R8
	MOVD recv+8(FP), R0
	MOVD sel+16(FP), R1
	MOVD w+24(FP), R9
	FMOVD R9, F0
	MOVD h+32(FP), R9
	FMOVD R9, F1
	BL (R8)
	RET

// func msgSendClearColorFP(msgSend, recv, sel uintptr, red, green, blue, alpha float64)
// NOTE: do not name a parameter "g" — it aliases the goroutine register on arm64.
TEXT ·msgSendClearColorFP(SB), NOSPLIT, $0-56
	MOVD msgSend+0(FP), R8
	MOVD recv+8(FP), R0
	MOVD sel+16(FP), R1
	MOVD red+24(FP), R9
	FMOVD R9, F0
	MOVD green+32(FP), R9
	FMOVD R9, F1
	MOVD blue+40(FP), R9
	FMOVD R9, F2
	MOVD alpha+48(FP), R9
	FMOVD R9, F3
	BL (R8)
	RET
