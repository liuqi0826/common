//go:build (linux && !android && amd64) || (darwin && (amd64 || arm64))

package dl

import (
	"testing"
	"unsafe"
)

func openSystemLib(t *testing.T) *Lib {
	t.Helper()
	candidates := []string{
		"libc.so.6",
		"libc.so",
		"/usr/lib/libSystem.B.dylib",
		"/usr/lib/system/libsystem_c.dylib",
	}
	var last error
	for _, name := range candidates {
		lib, err := Open(name)
		if err == nil {
			return lib
		}
		last = err
	}
	t.Fatalf("open system libc: %v", last)
	return nil
}

func TestUnixOpenAndClose(t *testing.T) {
	lib := openSystemLib(t)
	if lib.Handle() == 0 {
		t.Fatal("Handle is 0")
	}
	if lib.Name() == "" {
		t.Fatal("Name empty")
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if lib.Handle() != 0 {
		t.Fatalf("Handle after Close: got %v", lib.Handle())
	}
}

func TestUnixSymAndCallStrlen(t *testing.T) {
	lib := openSystemLib(t)
	defer lib.Close()

	strlen, err := lib.Sym("strlen")
	if err != nil {
		t.Fatal(err)
	}
	if strlen == 0 {
		t.Fatal("strlen address is 0")
	}

	s := append([]byte("platform-dl"), 0)
	n := Call(strlen, uintptr(unsafe.Pointer(&s[0])))
	if n != 11 {
		t.Fatalf("strlen via Call: got %d want 11", n)
	}
}

func TestUnixSymMissing(t *testing.T) {
	lib := openSystemLib(t)
	defer lib.Close()

	_, err := lib.Sym("___NoSuchExport___")
	if err == nil {
		t.Fatal("Sym missing export: want error")
	}
}

func TestUnixMustSym(t *testing.T) {
	lib := openSystemLib(t)
	defer lib.Close()

	p := lib.MustSym("strlen")
	if p == 0 {
		t.Fatal("MustSym returned 0")
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("MustSym missing: want panic")
		}
	}()
	_ = lib.MustSym("___NoSuchExport___")
}

func TestUnixCallTooManyArgs(t *testing.T) {
	lib := openSystemLib(t)
	defer lib.Close()
	fn, err := lib.Sym("strlen")
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("Call with 10 args: want panic")
		}
	}()
	_ = Call(fn, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
}
