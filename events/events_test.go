package events

import (
	"sync"
	"testing"
)

func TestEventDispatcherDispatch(t *testing.T) {
	d := &EventDispatcher{}
	d.Constructor(nil)

	called := false
	d.AddEventListener(MESSAGE, func(e *Event) {
		called = true
		if e.Type != MESSAGE {
			t.Errorf("Type: got %q want %q", e.Type, MESSAGE)
		}
		if e.Target != d {
			t.Errorf("Target: got %v want dispatcher", e.Target)
		}
		if e.GetHost() != d {
			t.Errorf("GetHost: got %v want dispatcher", e.GetHost())
		}
	}, nil)

	d.DispatchEvent(&Event{Type: MESSAGE})
	if !called {
		t.Fatal("listener not invoked synchronously")
	}
}

func TestEventDispatcherRemoveListener(t *testing.T) {
	d := &EventDispatcher{}
	d.Constructor(nil)

	called := false
	fn := func(*Event) { called = true }
	d.AddEventListener(CLICK, fn, nil)
	if !d.HasEventListener(CLICK) {
		t.Fatal("HasEventListener: want true after add")
	}

	d.RemoveEventListener(CLICK, fn, nil)
	if d.HasEventListener(CLICK) {
		t.Fatal("HasEventListener: want false after remove")
	}
	if _, ok := d.subs[CLICK]; ok {
		t.Fatal("empty type bucket should be deleted from map")
	}

	d.DispatchEvent(&Event{Type: CLICK})
	if called {
		t.Fatal("listener should not run after remove")
	}
}

func TestEventDispatcherEmptyBucketAfterPartialRemove(t *testing.T) {
	d := &EventDispatcher{}
	d.Constructor(nil)

	a, b := new(int), new(int)
	fa := func(*Event) {}
	fb := func(*Event) {}
	d.AddEventListener(OPEN, fa, a)
	d.AddEventListener(OPEN, fb, b)
	d.RemoveEventListener(OPEN, fa, a)
	if !d.HasEventListener(OPEN) {
		t.Fatal("bucket should remain while one listener left")
	}
	if len(d.subs[OPEN]) != 1 {
		t.Fatalf("remaining listeners: got %d want 1", len(d.subs[OPEN]))
	}

	d.RemoveEventListener(OPEN, fb, b)
	if d.HasEventListener(OPEN) {
		t.Fatal("HasEventListener: want false after last remove")
	}
	if _, ok := d.subs[OPEN]; ok {
		t.Fatal("empty type bucket should be deleted after last remove")
	}
}

func TestEventDispatcherDuplicateListener(t *testing.T) {
	d := &EventDispatcher{}
	d.Constructor(nil)

	n := 0
	fn := func(*Event) { n++ }
	d.AddEventListener(CHANGE, fn, nil)
	d.AddEventListener(CHANGE, fn, nil)
	d.DispatchEvent(&Event{Type: CHANGE})
	if n != 1 {
		t.Fatalf("duplicate listener invoked %d times, want 1", n)
	}
}

func TestEventDispatcherTargetScopedListeners(t *testing.T) {
	d := &EventDispatcher{}
	d.Constructor(nil)

	a, b := new(int), new(int)
	na, nb := 0, 0
	fa := func(*Event) { na++ }
	fb := func(*Event) { nb++ }

	d.AddEventListener(SELECT, fa, a)
	d.AddEventListener(SELECT, fb, b)
	d.RemoveEventListener(SELECT, fa, a)
	d.DispatchEvent(&Event{Type: SELECT})
	if na != 0 {
		t.Fatalf("fa should be removed, got %d", na)
	}
	if nb != 1 {
		t.Fatalf("fb should run once, got %d", nb)
	}
	if !d.HasEventListener(SELECT) {
		t.Fatal("HasEventListener: want true while fb remains")
	}
}

func TestEventDispatcherConcurrent(t *testing.T) {
	d := &EventDispatcher{}
	d.Constructor(nil)

	var hits sync.Map
	const n = 32
	var ready sync.WaitGroup
	var start sync.WaitGroup
	start.Add(1)
	ready.Add(n)

	for i := 0; i < n; i++ {
		i := i
		go func() {
			ready.Done()
			start.Wait()
			fn := func(e *Event) {
				hits.Store(i, true)
			}
			d.AddEventListener(MESSAGE, fn, i)
			d.DispatchEvent(&Event{Type: MESSAGE})
			d.RemoveEventListener(MESSAGE, fn, i)
		}()
	}

	ready.Wait()
	start.Done()

	// 再并发派发一轮，确保无死锁。
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			d.DispatchEvent(&Event{Type: MESSAGE})
		}()
	}
	wg.Wait()
}
