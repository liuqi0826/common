//go:build linux && !android && amd64

#include "textflag.h"

// Trampolines: JMP to cgo_import_dynamic symbols, then take address of trampoline.

TEXT ·dlopen_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	JMP libc_dlopen(SB)

TEXT ·dlsym_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	JMP libc_dlsym(SB)

TEXT ·dlclose_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	JMP libc_dlclose(SB)

TEXT ·dlerror_trampoline(SB), NOSPLIT|NOFRAME, $0-0
	JMP libc_dlerror(SB)

TEXT ·dlopenTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	LEAQ ·dlopen_trampoline(SB), AX
	MOVQ AX, ret+0(FP)
	RET

TEXT ·dlsymTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	LEAQ ·dlsym_trampoline(SB), AX
	MOVQ AX, ret+0(FP)
	RET

TEXT ·dlcloseTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	LEAQ ·dlclose_trampoline(SB), AX
	MOVQ AX, ret+0(FP)
	RET

TEXT ·dlerrorTrampolineAddr(SB), NOSPLIT|NOFRAME, $0-8
	LEAQ ·dlerror_trampoline(SB), AX
	MOVQ AX, ret+0(FP)
	RET
