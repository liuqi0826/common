//go:build js

package dl

import (
	"strings"
	"testing"
)

func TestJSOpenUnavailable(t *testing.T) {
	_, err := Open("anything")
	if err == nil {
		t.Fatal("Open on wasm: want error")
	}
	if !strings.Contains(err.Error(), "not available") {
		t.Fatalf("unexpected error: %v", err)
	}
}
