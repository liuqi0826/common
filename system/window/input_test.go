package window

import (
	"testing"

	"github.com/liuqi0826/common/events"
)

func TestWindowDispatchListeners(t *testing.T) {
	w := &Window{}
	w.ConstructorDetached()
	DefaultManager().Attach(w)
	defer w.Close()
	var keyHits, mouseHits int
	w.AddEventListener(events.KEY_DOWN, func(e *events.Event) {
		keyHits++
		kd := e.Data.(*events.KeyboardEventData)
		if kd.Code != "KeyA" || !kd.ShiftKey {
			t.Errorf("keyboard: %#v", e.Data)
		}
	}, nil)
	w.AddEventListener(events.MOUSE_MOVE, func(e *events.Event) { mouseHits++ }, nil)

	w.InjectKey(true, false, 0x41, 0, Modifiers{Shift: true})
	if keyHits != 1 || !w.KeyDown(0x41) {
		t.Fatalf("key")
	}
	w.InjectMouseButton(0, true, 10, 20, Modifiers{})
	w.InjectMouseMove(15, 25, Modifiers{})
	if mouseHits != 1 || !w.MouseDown(0) {
		t.Fatalf("mouse")
	}
}

func TestTouchPointerIMEGamepad(t *testing.T) {
	w := &Window{}
	w.ConstructorDetached()
	DefaultManager().Attach(w)
	defer w.Close()
	var touch, ptr, ime, pad int
	w.AddEventListener(events.TOUCH_START, func(*events.Event) { touch++ }, nil)
	w.AddEventListener(events.POINTER_DOWN, func(*events.Event) { ptr++ }, nil)
	w.AddEventListener(events.IME_UPDATE, func(*events.Event) { ime++ }, nil)
	w.AddEventListener(events.GAMEPAD_CONNECTED, func(*events.Event) { pad++ }, nil)

	w.InjectTouches(TouchStart,
		[]RawTouch{{ID: 1, X: 10, Y: 20}},
		[]RawTouch{{ID: 1, X: 10, Y: 20}},
		Modifiers{},
	)
	if touch != 1 || ptr != 1 || len(w.Touches()) != 1 {
		t.Fatalf("touch=%d ptr=%d touches=%d", touch, ptr, len(w.Touches()))
	}

	w.InjectIME(IMEUpdate, "ni", 1, 2)
	if ime != 1 || w.IMEText() != "ni" {
		t.Fatalf("ime")
	}
	w.InjectIME(IMEEnd, "", 0, 0)
	if w.IMEText() != "" {
		t.Fatal("ime clear")
	}

	w.InjectGamepadConnect(0, "testpad", true)
	if pad != 1 || !w.GamepadConnected(0) {
		t.Fatal("gamepad")
	}
	w.InjectGamepadButton(0, 0, true, 1)
}

func TestMapKey(t *testing.T) {
	code, key := mapKey(0x41)
	if code != "KeyA" || key != "a" {
		t.Fatalf("%s %s", code, key)
	}
}
