package cursor

import "testing"

func TestCreateStandard(t *testing.T) {
	c, err := CreateStandard(Hand)
	if err != nil {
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
