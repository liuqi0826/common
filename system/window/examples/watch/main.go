package main

import (
	"fmt"
	"time"

	"github.com/liuqi0826/common/events"
	"github.com/liuqi0826/common/system/window"
)

// 在 window 本体上监听输入事件；关闭窗口退出。
func main() {
	w := &window.Window{}
	if err := w.Constructor(window.Config{Title: "system/window input watch", Width: 640, Height: 480}); err != nil {
	
		panic(err)
	}
	window.DefaultManager().Attach(w)
	defer w.Close()

	w.AddEventListener(events.KEY_DOWN, func(e *events.Event) {
		k := e.Data.(*events.KeyboardEventData)
		fmt.Printf("keyDown code=%s key=%s vk=%d\n", k.Code, k.Key, k.KeyCode)
	}, nil)
	w.AddEventListener(events.KEY_UP, func(e *events.Event) {
		k := e.Data.(*events.KeyboardEventData)
		fmt.Printf("keyUp code=%s\n", k.Code)
	}, nil)
	w.AddEventListener(events.KEY_REPEAT, func(e *events.Event) {
		k := e.Data.(*events.KeyboardEventData)
		fmt.Printf("keyRepeat code=%s\n", k.Code)
	}, nil)
	w.AddEventListener(events.TEXT_INPUT, func(e *events.Event) {
		fmt.Printf("text %q\n", e.Data.(*events.TextInputEventData).Text)
	}, nil)
	w.AddEventListener(events.MOUSE_DOWN, func(e *events.Event) {
		m := e.Data.(*events.MouseEventData)
		fmt.Printf("mouseDown button=%d @(%d,%d)\n", m.Button, m.X, m.Y)
	}, nil)
	w.AddEventListener(events.MOUSE_UP, func(e *events.Event) {
		m := e.Data.(*events.MouseEventData)
		fmt.Printf("mouseUp button=%d @(%d,%d)\n", m.Button, m.X, m.Y)
	}, nil)
	w.AddEventListener(events.MOUSE_MOVE, func(e *events.Event) {
		m := e.Data.(*events.MouseEventData)
		fmt.Printf("move @(%d,%d) buttons=%d\n", m.X, m.Y, m.Buttons)
	}, nil)
	w.AddEventListener(events.MOUSE_WHEEL, func(e *events.Event) {
		m := e.Data.(*events.MouseEventData)
		fmt.Printf("wheel dy=%.2f\n", m.DeltaY)
	}, nil)
	w.AddEventListener(events.CURSOR_ENTER, func(*events.Event) { fmt.Println("cursorEnter") }, nil)
	w.AddEventListener(events.CURSOR_LEAVE, func(*events.Event) { fmt.Println("cursorLeave") }, nil)
	w.AddEventListener(events.FOCUS_IN, func(*events.Event) { fmt.Println("focusIn") }, nil)
	w.AddEventListener(events.FOCUS_OUT, func(*events.Event) { fmt.Println("focusOut") }, nil)
	w.AddEventListener(events.TOUCH_START, func(e *events.Event) {
		t := e.Data.(*events.TouchEventData)
		fmt.Printf("touchStart %d\n", len(t.ChangedTouches))
	}, nil)
	w.AddEventListener(events.POINTER_DOWN, func(e *events.Event) {
		p := e.Data.(*events.PointerEventData)
		fmt.Printf("pointerDown id=%d kind=%d\n", p.PointerID, p.Kind)
	}, nil)
	w.AddEventListener(events.IME_UPDATE, func(e *events.Event) {
		fmt.Printf("ime %q\n", e.Data.(*events.IMECompositionEventData).Text)
	}, nil)
	w.AddEventListener(events.GAMEPAD_CONNECTED, func(e *events.Event) {
		fmt.Printf("gamepad %s\n", e.Data.(*events.GamepadEventData).Name)
	}, nil)

	fmt.Println("move mouse / press keys; close window to quit")
	for !w.ShouldClose() {
		w.PollEvents(nil)
		w.PollGamepads()
		time.Sleep(time.Millisecond)
	}
}
