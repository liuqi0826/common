//go:build windows

package dl

import (
	"fmt"
	"syscall"
)

func Open(name string) (*Lib, error) {
	h, err := syscall.LoadLibrary(name)
	if err != nil {
		return nil, fmt.Errorf("dl.Open(%q): %w", name, err)
	}
	return &Lib{handle: uintptr(h), name: name}, nil
}

func lookup(l *Lib, name string) (uintptr, error) {
	if l == nil || l.handle == 0 {
		return 0, fmt.Errorf("dl: library not open")
	}
	p, err := syscall.GetProcAddress(syscall.Handle(l.handle), name)
	if err != nil {
		return 0, fmt.Errorf("dl.Sym(%s.%s): %w", l.name, name, err)
	}
	return p, nil
}

func closeLib(l *Lib) error {
	return syscall.FreeLibrary(syscall.Handle(l.handle))
}
