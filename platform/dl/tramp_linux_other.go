//go:build linux && !android && !amd64

package dl

func dlopenTrampolineAddr() uintptr  { panic("dl: need amd64") }
func dlsymTrampolineAddr() uintptr   { panic("dl: need amd64") }
func dlcloseTrampolineAddr() uintptr { panic("dl: need amd64") }
func dlerrorTrampolineAddr() uintptr { panic("dl: need amd64") }
