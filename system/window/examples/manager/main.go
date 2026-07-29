package main

import (
	"fmt"

	"github.com/liuqi0826/common/events"
	"github.com/liuqi0826/common/system/window"
)

// 演示 Manager 登记、焦点与跨窗口派发（无需真实 OS 窗口）。
func main() {
	m := &window.Manager{}
	m.Constructor()
	m.AddEventListener(events.WINDOW_FOCUS, func(e *events.Event) {
		w := e.Target.(*window.Window)
		fmt.Printf("manager windowFocus id=%d title=%q\n", w.ID(), w.Title())
	}, nil)

	a := &window.Window{}
	a.ConstructorDetached()
	m.Attach(a)
	b := &window.Window{}
	b.ConstructorDetached()
	m.Attach(b)
	defer a.Close()
	defer b.Close()

	a.AddEventListener(events.KEY_DOWN, func(e *events.Event) {
		fmt.Printf("A key %s\n", e.Data.(*events.KeyboardEventData).Code)
	}, nil)
	b.AddEventListener(events.KEY_DOWN, func(e *events.Event) {
		fmt.Printf("B key %s\n", e.Data.(*events.KeyboardEventData).Code)
	}, nil)

	a.InjectFocus(true)
	fmt.Printf("focused=%d len=%d\n", m.Focused().ID(), m.Len())

	m.Broadcast(events.KEY_DOWN, &events.KeyboardEventData{Code: "KeyZ"})
	m.DispatchToFocused(events.KEY_DOWN, &events.KeyboardEventData{Code: "KeyF"})

	for _, evs := range m.PollAll() {
		_ = evs // detached 无生命周期事件
	}
}
