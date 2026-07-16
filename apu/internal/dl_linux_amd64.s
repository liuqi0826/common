//go:build (linux || android) && amd64

#include "textflag.h"

TEXT ·sysDLOpen(SB), NOSPLIT, $0-24
	MOVQ name+0(FP), DI
	MOVQ flags+8(FP), SI
	CALL _dlopen(SB)
	MOVQ AX, ret+16(FP)
	RET

TEXT ·sysDLSym(SB), NOSPLIT, $0-24
	MOVQ handle+0(FP), DI
	MOVQ name+8(FP), SI
	CALL _dlsym(SB)
	MOVQ AX, ret+16(FP)
	RET

TEXT ·sysDLClose(SB), NOSPLIT, $0-16
	MOVQ handle+0(FP), DI
	CALL _dlclose(SB)
	MOVQ AX, ret+8(FP)
	RET

TEXT ·sysDLError(SB), NOSPLIT, $0-8
	CALL _dlerror(SB)
	MOVQ AX, ret+0(FP)
	RET
