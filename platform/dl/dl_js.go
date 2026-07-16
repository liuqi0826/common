//go:build js

package dl

import "fmt"

func Open(name string) (*Lib, error) {
	return nil, fmt.Errorf("dl.Open(%q): not available on wasm", name)
}

func lookup(l *Lib, name string) (uintptr, error) {
	return 0, fmt.Errorf("dl.Sym: not available on wasm")
}

func closeLib(l *Lib) error {
	return nil
}
