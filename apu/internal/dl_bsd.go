//go:build freebsd || openbsd || netbsd || dragonfly

package internal

import (
	"errors"
	"unsafe"
)

func dlopen(name string) (uintptr, error) {
	return 0, errors.New("apu: dlopen not wired on this BSD; using OSS")
}

func dlsym(h uintptr, name string) (uintptr, error) {
	return 0, errors.New("apu: dlsym unavailable")
}

func dlclose(h uintptr) error { return nil }

// BSD 上未使用动态库音频时避免未使用告警
var _ = unsafe.Sizeof(0)
