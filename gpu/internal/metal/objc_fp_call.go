//go:build darwin

package metal

import "github.com/liuqi0826/common/platform/dl"

func callMsg(msgSend, recv, sel, arg uintptr) uintptr {
	return dl.Call(msgSend, recv, sel, arg)
}
