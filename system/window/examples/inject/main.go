package main

import (
	"fmt"

	"github.com/liuqi0826/common/events"
	"github.com/liuqi0826/common/system/window"
)

// ConstructorDetached + Inject，演示全量输入 API（无需真实窗口）。
func main() {
	w := &window.Window{}
	w.ConstructorDetached()
	window.DefaultManager().Attach(w)

	w.AddEventListener(events.KEY_DOWN, func(e *events.Event) {
		k := e.Data.(*events.KeyboardEventData)
		fmt.Printf("keyDown %s\n", k.Code)
	}, nil)
	w.AddEventListener(events.TOUCH_START, func(e *events.Event) {
		t := e.Data.(*events.TouchEventData)
		fmt.Printf("touchStart %d points\n", len(t.ChangedTouches))
	}, nil)
	w.AddEventListener(events.POINTER_MOVE, func(e *events.Event) {
		p := e.Data.(*events.PointerEventData)
		fmt.Printf("pointerMove id=%d kind=%d\n", p.PointerID, p.Kind)
	}, nil)
	w.AddEventListener(events.IME_UPDATE, func(e *events.Event) {
		fmt.Printf("ime %q\n", e.Data.(*events.IMECompositionEventData).Text)
	}, nil)
	w.AddEventListener(events.GAMEPAD_BUTTON, func(e *events.Event) {
		g := e.Data.(*events.GamepadEventData)
		fmt.Printf("pad%d btn%d pressed=%v\n", g.Index, g.Button, g.Pressed)
	}, nil)

	w.InjectKey(true, false, 0x41, 0, window.Modifiers{})
	w.InjectKey(false, false, 0x41, 0, window.Modifiers{})
	w.InjectTouches(window.TouchStart,
		[]window.RawTouch{{ID: 2, X: 100, Y: 200}},
		[]window.RawTouch{{ID: 2, X: 100, Y: 200}},
		window.Modifiers{},
	)
	w.InjectIME(window.IMEStart, "", 0, 0)
	w.InjectIME(window.IMEUpdate, "你好", 2, 2)
	w.InjectIME(window.IMEEnd, "", 0, 0)
	w.InjectGamepadConnect(0, "virtual", true)
	w.InjectGamepadButton(0, 0, true, 1)
	w.PollGamepads()
}
