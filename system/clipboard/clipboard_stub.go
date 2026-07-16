//go:build !windows

package clipboard

func platformGetString() (string, error) {
	return "", ErrNotSupported
}

func platformSetString(s string) error {
	return ErrNotSupported
}
