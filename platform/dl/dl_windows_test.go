//go:build windows

package dl

import (
	"syscall"
	"testing"
)

func TestWindowsOpenKernel32(t *testing.T) {
	lib, err := Open("kernel32.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()

	if lib.Name() != "kernel32.dll" {
		t.Fatalf("Name: got %q", lib.Name())
	}
	if lib.Handle() == 0 {
		t.Fatal("Handle is 0")
	}

	getPID, err := lib.Sym("GetCurrentProcessId")
	if err != nil {
		t.Fatal(err)
	}
	if getPID == 0 {
		t.Fatal("GetCurrentProcessId address is 0")
	}

	pid, _, _ := syscall.SyscallN(getPID)
	want := uint32(syscall.Getpid())
	if uint32(pid) != want {
		t.Fatalf("GetCurrentProcessId via Sym: got %d want %d", pid, want)
	}
}

func TestWindowsSymMissing(t *testing.T) {
	lib, err := Open("kernel32.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()

	_, err = lib.Sym("___NoSuchExport___")
	if err == nil {
		t.Fatal("Sym missing export: want error")
	}
}

func TestWindowsMustSym(t *testing.T) {
	lib, err := Open("kernel32.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()

	p := lib.MustSym("GetCurrentProcessId")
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

func TestWindowsCloseIdempotent(t *testing.T) {
	lib, err := Open("kernel32.dll")
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if lib.Handle() != 0 {
		t.Fatalf("Handle after Close: got %v", lib.Handle())
	}
	if err := lib.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
