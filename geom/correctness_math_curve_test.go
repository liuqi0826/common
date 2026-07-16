package geom

import (
	"math"
	"testing"
)

func TestEaseFunctionsEndpoints(t *testing.T) {
	eases := []struct {
		name string
		fn   func(float64) float64
	}{
		{"linear", EaseLinear},
		{"inQuad", EaseInQuad},
		{"outQuad", EaseOutQuad},
		{"inOutQuad", EaseInOutQuad},
		{"inCubic", EaseInCubic},
		{"outCubic", EaseOutCubic},
		{"inOutCubic", EaseInOutCubic},
		{"inSine", EaseInSine},
		{"outSine", EaseOutSine},
		{"inOutSine", EaseInOutSine},
	}
	for _, e := range eases {
		assertNear(t, e.fn(0), 0, 1e-12, e.name+"0")
		assertNear(t, e.fn(1), 1, 1e-12, e.name+"1")
	}
	assertNear(t, EaseInQuad(0.5), 0.25, 1e-12, "inQuad mid")
	assertNear(t, EaseOutQuad(0.5), 0.75, 1e-12, "outQuad mid")
	assertNear(t, EaseInOutSine(0.5), 0.5, 1e-12, "inOutSine mid")
}

func TestMoveTowardsAngle(t *testing.T) {
	assertNear(t, MoveTowardsAngle(10, 350, 5), 5, 1e-9, "wrap toward")
	assertNear(t, MoveTowardsAngle(10, 20, 100), 20, 1e-9, "reach")
	assertNear(t, MoveTowardsAngle(350, 10, 5), 355, 1e-9, "wrap other")
}

func TestSmoothDampSettles(t *testing.T) {
	vel := 0.0
	v := 0.0
	for i := 0; i < 500; i++ {
		v = SmoothDamp(v, 10, &vel, 0.1, Infinity, 0.016)
	}
	assertNear(t, v, 10, 1e-2, "settle")
}

func TestBezierDerivative(t *testing.T) {
	p0 := Vector2{X: 0, Y: 0}
	p1 := Vector2{X: 1, Y: 0}
	p2 := Vector2{X: 2, Y: 0}
	p3 := Vector2{X: 3, Y: 0}
	var c BezierCubic2D
	c.Set(&p0, &p1, &p2, &p3)
	d0 := c.Derivative(0)
	assertNear(t, d0.X, 3, 1e-12, "d0x")
	assertNear(t, d0.Y, 0, 1e-12, "d0y")
	d1 := c.Derivative(1)
	assertNear(t, d1.X, 3, 1e-12, "d1x")

	q0 := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	q1 := Vector4{X: 0, Y: 1, Z: 0, W: 1}
	q2 := Vector4{X: 0, Y: 2, Z: 0, W: 1}
	q3 := Vector4{X: 0, Y: 3, Z: 0, W: 1}
	var c3 BezierCubic3D
	c3.Set(&q0, &q1, &q2, &q3)
	d := c3.Derivative(0)
	assertNear(t, d.Y, 3, 1e-12, "3d dy")
}

func TestHitInfo2D(t *testing.T) {
	miss := Miss2D()
	assertFalse(t, miss.Hit, "miss")
	hit := HitAt2D(&Vector2{X: 3, Y: 4}, &Vector2{X: 0, Y: 1}, 1.5, 2)
	assertTrue(t, hit.IsHit(), "hit")
	assertNear(t, hit.Distance, 1.5, 1e-12, "dist")
	assertNear(t, hit.Point.X, 3, 1e-12, "pt")
	assertNear(t, hit.T, 2, 1e-12, "t")
}

func TestTransform2D3DRoundtripBasics(t *testing.T) {
	var t2 Transform2D
	t2.Constructor()
	t2.SetPosition(10, 20)
	t2.SetRotation(math.Pi / 2)
	t2.SetScale(2, 2)
	t2.Update(nil)
	m := t2.GetLocalTransform()
	p := Vector2{X: 1, Y: 0}
	tp := m.TransformPoint(&p)
	assertNear(t, tp.X, 10, 1e-9, "t2 x")
	assertNear(t, tp.Y, 22, 1e-9, "t2 y")

	var t3 Transform3D
	t3.Constructor()
	t3.SetPosition(1, 2, 3)
	t3.SetQuaternion(0, 0, 0, 1)
	t3.SetScale(2, 2, 2)
	t3.Update(nil)
	v := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	out := t3.GetLocalTransform().TransformVector(&v)
	assertNear(t, out.X, 3, 1e-9, "t3 x")
	assertNear(t, out.Y, 2, 1e-9, "t3 y")
	assertNear(t, out.Z, 3, 1e-9, "t3 z")
}
