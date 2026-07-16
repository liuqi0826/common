package window

// Modifiers 修饰键状态。
type Modifiers struct {
	Alt   bool
	Ctrl  bool
	Shift bool
	Meta  bool
}

// TouchAction 触控动作阶段。
type TouchAction int

const (
	TouchStart TouchAction = iota
	TouchMove
	TouchEnd
	TouchCancel
)

// RawTouch 原始触控点（客户区像素）。
type RawTouch struct {
	ID    int
	X     int
	Y     int
	Force float64
}

// IMEAction IME 组合阶段。
type IMEAction int

const (
	IMEStart IMEAction = iota
	IMEUpdate
	IMEEnd
)
