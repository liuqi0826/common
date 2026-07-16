package dl

import (
	"strings"
	"testing"
	"unsafe"
)

func TestNilLib(t *testing.T) {
	var lib *Lib
	if lib.Name() != "" {
		t.Fatalf("Name: got %q", lib.Name())
	}
	if lib.Handle() != 0 {
		t.Fatalf("Handle: got %v", lib.Handle())
	}
	if err := lib.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := lib.Sym("anything"); err == nil {
		t.Fatal("Sym on nil Lib: want error")
	}
}

func TestPtr(t *testing.T) {
	x := 42
	p := Ptr(unsafe.Pointer(&x))
	if p == 0 {
		t.Fatal("Ptr returned 0")
	}
	if *(*int)(unsafe.Pointer(p)) != 42 {
		t.Fatal("Ptr does not round-trip")
	}
	if Ptr(nil) != 0 {
		t.Fatal("Ptr(nil) want 0")
	}
}

func TestOpenMissing(t *testing.T) {
	_, err := Open("___common_platform_dl_missing_lib___")
	if err == nil {
		t.Fatal("Open missing library: want error")
	}
	if !strings.Contains(err.Error(), "dl.Open") {
		t.Fatalf("error should mention dl.Open: %v", err)
	}
}

func TestClosedLibSym(t *testing.T) {
	lib := &Lib{handle: 0, name: "closed"}
	if _, err := lib.Sym("x"); err == nil {
		t.Fatal("Sym on closed Lib: want error")
	}
	if err := lib.Close(); err != nil {
		t.Fatalf("Close zero handle: %v", err)
	}
}
