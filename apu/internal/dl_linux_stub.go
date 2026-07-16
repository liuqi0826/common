//go:build (linux || android) && !amd64 && !arm64

package internal

func sysDLOpen(name uintptr, flags uintptr) uintptr { return 0 }
func sysDLSym(handle uintptr, name uintptr) uintptr { return 0 }
func sysDLClose(handle uintptr) uintptr             { return 0 }
func sysDLError() uintptr                           { return 0 }
