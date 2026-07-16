//go:build linux || (darwin && !ios) || freebsd || openbsd || netbsd || dragonfly || android

package internal

import (
	"unsafe"
)

func dynOpen(name string) (uintptr, error) {
	return dlopen(name)
}

func dynSym(h uintptr, name string) (uintptr, error) {
	return dlsym(h, name)
}

func dynClose(h uintptr) error {
	return dlclose(h)
}

func cstring(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	var n int
	for {
		if *(*byte)(unsafe.Pointer(p + uintptr(n))) == 0 {
			break
		}
		n++
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), n))
}
