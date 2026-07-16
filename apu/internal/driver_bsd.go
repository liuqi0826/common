//go:build freebsd || openbsd || netbsd || dragonfly

package internal

func openDriver(cfg DriverConfig) (Driver, error) {
	return openOSSDriver(cfg)
}
