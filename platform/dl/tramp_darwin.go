//go:build darwin && (amd64 || arm64)

package dl

func dlopenTrampolineAddr() uintptr
func dlsymTrampolineAddr() uintptr
func dlcloseTrampolineAddr() uintptr
func dlerrorTrampolineAddr() uintptr
