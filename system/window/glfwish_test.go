package window

import (
	"testing"

	"github.com/liuqi0826/common/system/cursor"
)

func TestShouldCloseAndInputAliases(t *testing.T) {
	w := &Window{}
	w.ConstructorDetached()
	DefaultManager().Attach(w)
	defer w.Close()

	if w.ShouldClose() {
		t.Fatal("initial")
	}
	w.SetShouldClose(true)
	if !w.ShouldClose() {
		t.Fatal("set")
	}
	w.SetShouldClose(false)

	w.InjectKey(true, false, 0x41, 0, Modifiers{})
	if !w.GetKey(0x41) {
		t.Fatal("GetKey")
	}
	w.InjectMouseButton(0, true, 3, 4, Modifiers{})
	if !w.GetMouseButton(0) {
		t.Fatal("GetMouseButton")
	}
	x, y := w.GetCursorPos()
	if x != 3 || y != 4 {
		t.Fatalf("cursor %d %d", x, y)
	}
}

func TestCursorModeDetached(t *testing.T) {
	w := &Window{}
	w.ConstructorDetached()
	DefaultManager().Attach(w)
	defer w.Close()
	w.SetCursorMode(cursor.Hidden)
	if w.CursorMode() != cursor.Hidden {
		t.Fatal(w.CursorMode())
	}
	c := &cursor.Cursor{}
	if err := c.Constructor(cursor.Hand); err != nil {
		t.Fatal(err)
	}
	w.SetCursor(c) // detached: no-op
	c.Destroy()
}
