package events

import "testing"

func TestConstLifecycleSpelling(t *testing.T) {
	if CLOSING != "closing" {
		t.Fatalf("CLOSING: got %q want closing", CLOSING)
	}
	if REMOVED != "removed" {
		t.Fatalf("REMOVED: got %q want removed", REMOVED)
	}
}

func TestConstCoverageSmoke(t *testing.T) {
	required := []string{
		POINTER_DOWN, TOUCH_START, IME_START, TEXT_INPUT,
		WINDOW_CLOSE_REQUEST, WINDOW_FOCUS, DISCONNECT, PROGRESS,
		GAMEPAD_CONNECTED, DEVICE_ORIENTATION, COPY, DRAG_START,
		APP_PAUSE, UPDATE, SUBMIT, READY, DESTROY,
	}
	for _, s := range required {
		if s == "" {
			t.Fatal("empty event const")
		}
	}
}
