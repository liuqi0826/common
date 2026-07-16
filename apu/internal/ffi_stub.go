//go:build (linux || (darwin && !ios) || freebsd || openbsd || netbsd || dragonfly || android) && !amd64 && !arm64

package internal

func call0(fn uintptr) uintptr         { panic("apu: FFI unsupported on this architecture") }
func call1(fn, a1 uintptr) uintptr     { panic("apu: FFI unsupported on this architecture") }
func call2(fn, a1, a2 uintptr) uintptr { panic("apu: FFI unsupported on this architecture") }
func call3(fn, a1, a2, a3 uintptr) uintptr {
	panic("apu: FFI unsupported on this architecture")
}
func call4(fn, a1, a2, a3, a4 uintptr) uintptr {
	panic("apu: FFI unsupported on this architecture")
}
func call5(fn, a1, a2, a3, a4, a5 uintptr) uintptr {
	panic("apu: FFI unsupported on this architecture")
}
func call6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	panic("apu: FFI unsupported on this architecture")
}
func call7(fn, a1, a2, a3, a4, a5, a6, a7 uintptr) uintptr {
	panic("apu: FFI unsupported on this architecture")
}
