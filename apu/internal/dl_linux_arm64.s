//go:build (linux || android) && arm64

#include "textflag.h"

TEXT ·sysDLOpen(SB), NOSPLIT, $0-24
	MOVD name+0(FP), R0
	MOVD flags+8(FP), R1
	CALL _dlopen(SB)
	MOVD R0, ret+16(FP)
	RET

TEXT ·sysDLSym(SB), NOSPLIT, $0-24
	MOVD handle+0(FP), R0
	MOVD name+8(FP), R1
	CALL _dlsym(SB)
	MOVD R0, ret+16(FP)
	RET

TEXT ·sysDLClose(SB), NOSPLIT, $0-16
	MOVD handle+0(FP), R0
	CALL _dlclose(SB)
	MOVD R0, ret+8(FP)
	RET

TEXT ·sysDLError(SB), NOSPLIT, $0-8
	CALL _dlerror(SB)
	MOVD R0, ret+0(FP)
	RET
