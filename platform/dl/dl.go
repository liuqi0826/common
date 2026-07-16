// Package dl 在无 CGO 的情况下加载共享库并解析符号。
package dl

import "unsafe"

// Lib 为已打开的动态库。
type Lib struct {
	handle uintptr
	name   string
}

// Name 返回打开时使用的库路径/名称。
func (this *Lib) Name() string {
	if this == nil {
		return ""
	}
	return this.name
}

// Handle 返回原生模块句柄。
func (this *Lib) Handle() uintptr {
	if this == nil {
		return 0
	}
	return this.handle
}

// Sym 查找导出符号；未找到时返回 0。
func (this *Lib) Sym(name string) (uintptr, error) {
	return lookup(this, name)
}

// MustSym 查找符号，失败时 panic。
func (this *Lib) MustSym(name string) uintptr {
	p, err := this.Sym(name)
	if err != nil {
		panic(err)
	}
	return p
}

// Close 卸载库。
func (this *Lib) Close() error {
	if this == nil || this.handle == 0 {
		return nil
	}
	err := closeLib(this)
	this.handle = 0
	return err
}

// Ptr 将 Go 指针转换为 FFI 可用的 uintptr。
func Ptr(p unsafe.Pointer) uintptr {
	return uintptr(p)
}
