//go:build darwin

package window

import "github.com/liuqi0826/common/platform/dl"

func syscallMsg(fn, a0, a1, a2 uintptr) (uintptr, uintptr, error) {
	r := dl.Call(fn, a0, a1, a2)
	return r, 0, nil
}

func syscallMsg3(fn, a0, a1, a2 uintptr) (uintptr, uintptr, error) {
	r := dl.Call(fn, a0, a1, a2)
	return r, 0, nil
}
