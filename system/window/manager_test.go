package window

import (
	"testing"

	"github.com/liuqi0826/common/events"
)

func TestManagerRegisterFocusBroadcast(t *testing.T) {
	m := &Manager{}
	m.Constructor()
	a := &Window{}
	a.ConstructorDetached()
	m.Attach(a)
	b := &Window{}
	b.ConstructorDetached()
	m.Attach(b)
	defer a.Close()
	defer b.Close()

	if m.Len() != 2 {
		t.Fatalf("len=%d", m.Len())
	}
	if m.WindowByID(a.ID()) != a || b.ID() == a.ID() {
		t.Fatal("id")
	}

	var mgrFocus int
	var lastFocus *Window
	m.AddEventListener(events.WINDOW_FOCUS, func(e *events.Event) {
		mgrFocus++
		lastFocus, _ = e.Target.(*Window)
	}, nil)

	a.InjectFocus(true)
	if m.Focused() != a || mgrFocus != 1 || lastFocus != a {
		t.Fatalf("focused=%v hits=%d last=%v", m.Focused(), mgrFocus, lastFocus)
	}
	a.InjectFocus(false)
	if m.Focused() != nil {
		t.Fatal("blur")
	}

	var hits int
	a.AddEventListener(events.KEY_DOWN, func(*events.Event) { hits++ }, nil)
	b.AddEventListener(events.KEY_DOWN, func(*events.Event) { hits++ }, nil)
	m.Broadcast(events.KEY_DOWN, &events.KeyboardEventData{Code: "KeyX"})
	if hits != 2 {
		t.Fatalf("broadcast hits=%d", hits)
	}

	b.InjectFocus(true)
	if m.Focused() != b || lastFocus != b {
		t.Fatalf("focusB focused=%v last=%v", m.Focused(), lastFocus)
	}
	var toFocus int
	b.AddEventListener(events.TEXT_INPUT, func(*events.Event) { toFocus++ }, nil)
	m.DispatchToFocused(events.TEXT_INPUT, &events.TextInputEventData{Text: "z"})
	if toFocus != 1 {
		t.Fatalf("toFocused=%d", toFocus)
	}

	a.Close()
	if m.Len() != 1 || m.WindowByID(a.ID()) != nil {
		t.Fatal("unregister")
	}
}

func TestDefaultDetachedClose(t *testing.T) {
	before := DefaultManager().Len()
	w := &Window{}
	w.ConstructorDetached()
	DefaultManager().Attach(w)
	if DefaultManager().Len() != before+1 {
		t.Fatal("register")
	}
	_ = w.Close()
	if DefaultManager().Len() != before {
		t.Fatal("close unregister")
	}
}
