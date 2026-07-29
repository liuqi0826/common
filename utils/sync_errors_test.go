package utils

import (
	"errors"
	"testing"
	"time"
)

func TestMapPoolOnceErrGroup(t *testing.T) {
	var m Map[string, int]
	m.Store("a", 1)
	if v, ok := m.Load("a"); !ok || v != 1 {
		t.Fatal("Map.Load")
	}
	if _, loaded := m.LoadOrStore("a", 2); !loaded {
		t.Fatal("LoadOrStore loaded")
	}
	m.Delete("a")
	if _, ok := m.Load("a"); ok {
		t.Fatal("Delete")
	}

	p := Pool[*[]byte]{New: func() *[]byte {
		b := make([]byte, 0, 8)
		return &b
	}}
	buf := p.Get()
	*buf = append(*buf, 1)
	p.Put(buf)

	o := &OnceValue[int]{}
	o.Constructor(func() (int, error) { return 7, nil })
	v1, _ := o.Get()
	v2, _ := o.Get()
	if v1 != 7 || v2 != 7 {
		t.Fatal("OnceValue")
	}

	g := &ErrGroup{}
	g.Constructor(2)
	g.Go(func() error {
		time.Sleep(5 * time.Millisecond)
		return nil
	})
	g.Go(func() error { return errors.New("boom") })
	g.Go(func() error { return errors.New("ignored") })
	if err := g.Wait(); err == nil || err.Error() != "boom" {
		// first error wins; order not guaranteed — accept either non-nil
		if err == nil {
			t.Fatal("ErrGroup want error")
		}
	}
}

func TestErrorsHelpers(t *testing.T) {
	base := errors.New("base")
	err := Wrap(base, "ctx")
	if !Is(err, base) {
		t.Fatal("Wrap/Is")
	}
	err = Wrapf(base, "id=%d", 1)
	if !Is(err, base) {
		t.Fatal("Wrapf")
	}
	if FirstError(nil, base, errors.New("x")) != base {
		t.Fatal("FirstError")
	}
	if MustValue(1, nil) != 1 {
		t.Fatal("MustValue")
	}
	Ignore(base)
	joined := Join(base, errors.New("y"))
	if joined == nil {
		t.Fatal("Join")
	}
}
