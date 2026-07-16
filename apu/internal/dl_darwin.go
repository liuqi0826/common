//go:build darwin && !ios

package internal

import (
	"errors"
	"unsafe"
)

func dlopen(name string) (uintptr, error) {
	h := sysDLOpen(uintptr(unsafe.Pointer(cstring(name))), 1)
	if h == 0 {
		msg := goString(sysDLError())
		if msg == "" {
			msg = "unknown"
		}
		return 0, errors.New("apu: dlopen failed: " + msg)
	}
	return h, nil
}

func dlsym(h uintptr, name string) (uintptr, error) {
	s := sysDLSym(h, uintptr(unsafe.Pointer(cstring(name))))
	if s == 0 {
		return 0, errors.New("apu: dlsym failed: " + name)
	}
	return s, nil
}

func dlclose(h uintptr) error {
	sysDLClose(h)
	return nil
}

func sysDLOpen(name uintptr, flags uintptr) uintptr
func sysDLSym(handle uintptr, name uintptr) uintptr
func sysDLClose(handle uintptr) uintptr
func sysDLError() uintptr

//go:cgo_import_dynamic _dlopen dlopen "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic _dlsym dlsym "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic _dlclose dlclose "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic _dlerror dlerror "/usr/lib/libSystem.B.dylib"
