package geom

import (
	"math"
	"testing"
)

func TestVector2Basics(t *testing.T) {
	v := Vector2{}
	v.Set(3, 4)
	assertNear(t, v.Length(), 5, 1e-12, "length")
	assertNear(t, v.LengthSquared(), 25, 1e-12, "lengthSq")

	n := v.Normalized()
	assertNear(t, n.Length(), 1, 1e-12, "normalized")

	a := Vector2{X: 1, Y: 2}
	b := Vector2{X: 3, Y: 4}
	a.Add(&b)
	assertTrue(t, a.Equals(&Vector2{X: 4, Y: 6}), "add")

	c := Vector2{X: 1, Y: 0}
	c.Rotate(math.Pi / 2)
	assertNear(t, c.X, 0, 1e-12, "rotate x")
	assertNear(t, c.Y, 1, 1e-12, "rotate y")
}

func TestVector2DotCross(t *testing.T) {
	a := Vector2{X: 1, Y: 0}
	b := Vector2{X: 0, Y: 1}
	assertNear(t, a.DotProduct(&b), 0, 1e-12, "dot")
	assertNear(t, a.CrossProduct(&b), 1, 1e-12, "cross")
	assertNear(t, Vector2AngleBetween(&a, &b), math.Pi/2, 1e-12, "angle")
}

func TestVector2ProjectReflect(t *testing.T) {
	v := Vector2{X: 1, Y: 1}
	axis := Vector2{X: 1, Y: 0}
	p := v.ProjectOn(&axis)
	assertNear(t, p.X, 1, 1e-12, "project x")
	assertNear(t, p.Y, 0, 1e-12, "project y")

	inc := Vector2{X: 1, Y: -1}
	n := Vector2{X: 0, Y: 1}
	r := inc.Reflect(&n)
	assertNear(t, r.X, 1, 1e-12, "reflect x")
	assertNear(t, r.Y, 1, 1e-12, "reflect y")
}

func TestVector2LerpClamp(t *testing.T) {
	a := Vector2{X: 0, Y: 0}
	b := Vector2{X: 10, Y: 20}
	l := Vector2Lerp(&a, &b, 0.5)
	assertTrue(t, l.Equals(&Vector2{X: 5, Y: 10}), "lerp")

	v := Vector2{X: -5, Y: 15}
	min := Vector2{X: 0, Y: 0}
	max := Vector2{X: 10, Y: 10}
	v.Clamp(&min, &max)
	assertTrue(t, v.Equals(&Vector2{X: 0, Y: 10}), "clamp")
}

func TestVector4Basics(t *testing.T) {
	v := Vector4{}
	v.SetXYZ(3, 4, 12)
	assertNear(t, v.Length(), 13, 1e-12, "length")

	a := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	b := Vector4{X: 0, Y: 1, Z: 0, W: 1}
	c := a.CrossProduct(&b)
	assertNear(t, c.X, 0, 1e-12, "cross x")
	assertNear(t, c.Y, 0, 1e-12, "cross y")
	assertNear(t, c.Z, 1, 1e-12, "cross z")
	assertNear(t, a.DotProduct(&b), 0, 1e-12, "dot")
}

func TestVector4DistanceLerp(t *testing.T) {
	a := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	b := Vector4{X: 3, Y: 4, Z: 0, W: 1}
	assertNear(t, Vector4Distance(&a, &b), 5, 1e-12, "distance")
	assertNear(t, Vector4DistanceSquared(&a, &b), 25, 1e-12, "distanceSq")

	l := Vector4Lerp(&a, &b, 0.5)
	assertNear(t, l.X, 1.5, 1e-12, "lerp x")
	assertNear(t, l.Y, 2, 1e-12, "lerp y")
}

func TestVector4ProjectReflect(t *testing.T) {
	v := Vector4{X: 1, Y: 1, Z: 0, W: 1}
	axis := VECTOR4_X_AXIS
	p := v.ProjectOn(&axis)
	assertNear(t, p.X, 1, 1e-12, "project")
	assertNear(t, p.Y, 0, 1e-12, "project y")

	rej := v.RejectFrom(&axis)
	assertNear(t, rej.X, 0, 1e-12, "reject x")
	assertNear(t, rej.Y, 1, 1e-12, "reject y")
}

func TestVector4ClampLength(t *testing.T) {
	v := Vector4{X: 3, Y: 4, Z: 0, W: 1}
	v.ClampLength(2.5)
	assertNear(t, v.Length(), 2.5, 1e-12, "clampLength")
}
