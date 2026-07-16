//go:build linux || android

package internal

import (
	"errors"
	"unsafe"
)

func dlopen(name string) (uintptr, error) {
	h := sysDLOpen(uintptr(unsafe.Pointer(cstring(name))), 1)
	if h == 0 {
		msg := dlerrorStr()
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

func dlerrorStr() string {
	return goString(sysDLError())
}

func sysDLOpen(name uintptr, flags uintptr) uintptr
func sysDLSym(handle uintptr, name uintptr) uintptr
func sysDLClose(handle uintptr) uintptr
func sysDLError() uintptr

// 由 Go 链接器解析的动态导入（无 CGO）。

//go:cgo_import_dynamic _dlopen dlopen "libdl.so.2"
//go:cgo_import_dynamic _dlsym dlsym "libdl.so.2"
//go:cgo_import_dynamic _dlclose dlclose "libdl.so.2"
//go:cgo_import_dynamic _dlerror dlerror "libdl.so.2"
