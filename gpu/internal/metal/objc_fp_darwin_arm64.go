//go:build darwin && arm64

package metal

func msgSendDrawableSize(msgSend, recv, sel uintptr, w, h float64)
func msgSendClearColorFP(msgSend, recv, sel uintptr, red, green, blue, alpha float64)

func msgSendClearColor(msgSend, recv, sel uintptr, r, g, b, a float64) {
	msgSendClearColorFP(msgSend, recv, sel, r, g, b, a)
}
