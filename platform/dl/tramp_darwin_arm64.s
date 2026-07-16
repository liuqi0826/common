//go:build darwin && arm64

#include "textflag.h"

TEXT ·dlopen_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	B libc_dlopen(SB)

TEXT ·dlsym_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	B libc_dlsym(SB)

TEXT ·dlclose_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	B libc_dlclose(SB)

TEXT ·dlerror_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	B libc_dlerror(SB)

TEXT ·dlopenTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	MOVD $·dlopen_trampoline(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·dlsymTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	MOVD $·dlsym_trampoline(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·dlcloseTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	MOVD $·dlclose_trampoline(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·dlerrorTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	MOVD $·dlerror_trampoline(SB), R0
	MOVD R0, ret+0(FP)
	RET
