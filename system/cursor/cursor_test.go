package cursor

import "testing"

func TestConstructor(t *testing.T) {
	c := &Cursor{}
	if err := c.Constructor(Hand); err != nil {
		t.Fatal(err)
	}
	if c.Handle() == 0 {
		t.Fatal("handle")
	}
	if c.Shape() != Hand {
		t.Fatal(c.Shape())
	}
	c.Destroy()
}
