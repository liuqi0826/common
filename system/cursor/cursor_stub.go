//go:build !windows

package cursor

func platformCreateStandard(shape Shape) (uintptr, error) {
	return uintptr(shape) + 1, nil
}

func platformDestroy(handle uintptr) {}
