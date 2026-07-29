package geom

import (
	"math"
	"testing"
)

func TestVector4ProjectRejectClamp(t *testing.T) {
	v := Vector4{X: 3, Y: 4, Z: 0, W: 1}
	onto := VECTOR4_X_AXIS
	proj := v.ProjectOn(&onto)
	assertNear(t, proj.X, 3, 1e-12, "proj")
	assertNear(t, proj.Y, 0, 1e-12, "proj y")
	rej := v.RejectFrom(&onto)
	assertNear(t, rej.X, 0, 1e-12, "rej x")
	assertNear(t, rej.Y, 4, 1e-12, "rej y")

	v.ClampLength(2)
	assertNear(t, v.Length(), 2, 1e-9, "clampLen")

	a := Vector4{X: -1, Y: 5, Z: 0, W: 1}
	min := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	max := Vector4{X: 2, Y: 2, Z: 2, W: 1}
	a.Clamp(&min, &max)
	assertVec4Near(t, &a, &Vector4{X: 0, Y: 2, Z: 0, W: 1}, 1e-12, "clamp")

	lerp := Vector4Lerp(&VECTOR4_ZERO, &Vector4{X: 10, Y: 0, Z: 0, W: 1}, 0.3)
	assertNear(t, lerp.X, 3, 1e-12, "lerp")
}

func TestMatrixInvertAndLookAt(t *testing.T) {
	var m Matrix4x4
	m.ConstructorTranslation(1, 2, 3)
	m.AppendScale(2, 2, 2)
	inv := m.Clone()
	assertTrue(t, inv.Invert(), "invert")
	id := m.Multiply(&inv)
	assertNear(t, id.Raw[0], 1, 1e-9, "i00")
	assertNear(t, id.Raw[12], 0, 1e-9, "i12")

	eye := Vector4{X: 0, Y: 0, Z: 5, W: 1}
	target := VECTOR4_ZERO
	up := VECTOR4_Y_AXIS
	var view Matrix4x4
	view.ConstructorLookAt(&eye, &target, &up)
	forward := view.TransformLinearVector(&Vector4{X: 0, Y: 0, Z: -1, W: 1})
	_ = forward
	assertNear(t, view.Raw[14], -5, 1e-6, "lookat z translation-ish")
}

func TestRectangleOps(t *testing.T) {
	var a Rectangle
	a.Set(0, 0, 10, 5)
	assertTrue(t, a.ContainsPoint(&Vector2{X: 3, Y: 2}), "contains")
	assertFalse(t, a.ContainsPoint(&Vector2{X: 11, Y: 2}), "outside")
	var b Rectangle
	b.Set(8, 3, 10, 10)
	assertTrue(t, a.Intersects(&b), "intersects")
	inter := a.Intersection(&b)
	assertNear(t, inter.X, 8, 1e-12, "ix")
	assertNear(t, inter.Width, 2, 1e-12, "iw")
	assertTrue(t, a.ContainsRect(&Rectangle{X: 1, Y: 1, Width: 2, Height: 2}), "contains rect")
}

func TestCapsuleCylinderConeVolumesIntersects(t *testing.T) {
	var cap Capsule
	cap.Constructor(1, 4)
	bb := cap.GetBoundingBox()
	assertTrue(t, bb.ContainsPoint(&VECTOR4_ZERO), "cap bbox")

	var cyl Cylinder
	cyl.Constructor(2, 4)
	var box Box
	box.SetFromCenterAndSize(&VECTOR4_ZERO, &Vector4{X: 1, Y: 1, Z: 1, W: 1})
	assertTrue(t, cyl.IntersectsBox(&box), "cyl box")

	var cone Cone
	cone.Constructor(2, 4)
	var s Sphere
	s.Constructor(&Vector4{X: 2.5, Y: -2, Z: 0, W: 1}, 1)
	assertTrue(t, cone.IntersectsSphere(&s), "cone sphere")
}

func TestPlaneIntersectPlane(t *testing.T) {
	var a Plane
	a.Constructor(&VECTOR4_ZERO, &VECTOR4_Y_AXIS)
	var b Plane
	b.Constructor(&VECTOR4_ZERO, &VECTOR4_X_AXIS)
	origin, dir := a.IntersectPlane(&b)
	assertTrue(t, origin != nil && dir != nil, "line")
	assertNear(t, math.Abs(dir.Z), 1, 1e-9, "dir along Z")
}

func TestQuaternionFromToAndConjugate(t *testing.T) {
	q := Quaternion{}
	from := VECTOR4_X_AXIS
	to := VECTOR4_Y_AXIS
	q.FromToRotation(&from, &to)
	r := q.RotateVector(&from)
	assertNear(t, r.X, 0, 1e-6, "x")
	assertNear(t, r.Y, 1, 1e-6, "y")

	c := q.Conjugated()
	back := c.RotateVector(&r)
	assertNear(t, back.X, 1, 1e-5, "back x")
}

func TestMatrixDecomposeEulerRoundtrip(t *testing.T) {
	q := Quaternion{}
	axis := VECTOR4_Z_AXIS
	q.FromAxisAngle(&axis, math.Pi/6)
	pos := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	scale := Vector4{X: 1, Y: 1, Z: 1, W: 1}
	var m Matrix4x4
	m.ConstructorTRS(&pos, &q, &scale)
	comps := m.Decompose(EULER_ANGLES)
	var out Matrix4x4
	assertTrue(t, out.Recompose(comps, EULER_ANGLES), "recompose")
	v := VECTOR4_X_AXIS
	assertVec4Near(t, m.TransformLinearVector(&v), out.TransformLinearVector(&v), 1e-5, "euler roundtrip")
}

func TestRayMissCases(t *testing.T) {
	origin := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	dir := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	var ray Ray
	ray.Constructor(&origin, &dir)

	var box Box
	box.Constructor(&Vector4{X: 2, Y: 5, Z: 5, W: 1}, &Vector4{X: 3, Y: 6, Z: 6, W: 1})
	assertFalse(t, ray.IntersectAABB(&box), "aabb miss")
	assertTrue(t, ray.IntersectAABBWithHitPoint(&box) == nil, "hit nil")

	var sph Sphere
	sph.Constructor(&Vector4{X: 0, Y: 10, Z: 0, W: 1}, 1)
	assertFalse(t, ray.IntersectSphere(&sph), "sphere miss")
}
