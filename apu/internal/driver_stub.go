//go:build !windows && !(js && wasm) && !linux && !darwin && !android && !ios && !freebsd && !openbsd && !netbsd && !dragonfly

package internal

func openDriver(cfg DriverConfig) (Driver, error) {
	return newNullDriver(cfg), nil
}
