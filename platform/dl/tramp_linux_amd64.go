//go:build linux && !android && amd64

package dl

// Trampoline 入口（在汇编中定义）；对这些地址调用 Call。
func dlopenTrampolineAddr() uintptr
func dlsymTrampolineAddr() uintptr
func dlcloseTrampolineAddr() uintptr
func dlerrorTrampolineAddr() uintptr
