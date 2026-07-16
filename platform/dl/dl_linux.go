//go:build linux && !android

package dl

import (
	"fmt"
	"unsafe"
)

/*
无 CGO 的动态加载。

每个 libc 符号都需要汇编 JMP trampoline；对
//go:cgo_import_dynamic 符号取 &var 在 ELF 上不是合法函数指针。
*/

//go:cgo_import_dynamic libc_dlopen dlopen "libdl.so.2"
//go:cgo_import_dynamic libc_dlsym dlsym "libdl.so.2"
//go:cgo_import_dynamic libc_dlclose dlclose "libdl.so.2"
//go:cgo_import_dynamic libc_dlerror dlerror "libdl.so.2"
//go:cgo_import_dynamic _ _ "libdl.so.2"

const (
	rtldNow  = 0x2
	rtldLazy = 0x1
)

func Open(name string) (*Lib, error) {
	cname := cString(name)
	h := Call(dlopenTrampolineAddr(), uintptr(unsafe.Pointer(&cname[0])), uintptr(rtldNow))
	if h == 0 {
		return nil, fmt.Errorf("dl.Open(%q): %s", name, lastError())
	}
	return &Lib{handle: h, name: name}, nil
}

func lookup(l *Lib, name string) (uintptr, error) {
	if l == nil || l.handle == 0 {
		return 0, fmt.Errorf("dl: library not open")
	}
	cname := cString(name)
	p := Call(dlsymTrampolineAddr(), l.handle, uintptr(unsafe.Pointer(&cname[0])))
	if p == 0 {
		return 0, fmt.Errorf("dl.Sym(%s.%s): %s", l.name, name, lastError())
	}
	return p, nil
}

func closeLib(l *Lib) error {
	r := Call(dlcloseTrampolineAddr(), l.handle)
	if r != 0 {
		return fmt.Errorf("dl.Close(%s): %s", l.name, lastError())
	}
	return nil
}

func lastError() string {
	p := Call(dlerrorTrampolineAddr())
	if p == 0 {
		return "unknown error"
	}
	return goString(p)
}

func cString(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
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
		if n > 4096 {
			break
		}
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), n))
}
