//go:build !windows

package monitor

func platformGetMonitors() []*Monitor {
	return []*Monitor{{
		name:    "Primary",
		workW:   1920,
		workH:   1080,
		mode:    VideoMode{Width: 1920, Height: 1080, RefreshRate: 60},
		scaleX:  1,
		scaleY:  1,
		primary: true,
	}}
}
