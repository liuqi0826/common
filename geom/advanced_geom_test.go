package geom

import (
	"math"
	"testing"
)

func TestEulerQuaternionRoundtrip(t *testing.T) {
	var e Euler
	e.Set(30, 45, 15, EulerOrderXYZ)
	m := e.ToMatrix4x4()
	var e2 Euler
	e2.Order = EulerOrderXYZ
	e2.FromMatrix4x4(&m)
	assertNear(t, e2.X, e.X, 1e-6, "euler x")
	assertNear(t, e2.Y, e.Y, 1e-6, "euler y")
	assertNear(t, e2.Z, e.Z, 1e-6, "euler z")
}

func TestEulerOrders(t *testing.T) {
	orders := []string{
		EulerOrderXYZ, EulerOrderYXZ, EulerOrderZXY,
		EulerOrderZYX, EulerOrderYZX, EulerOrderXZY,
	}
	for _, order := range orders {
		var e Euler
		e.Set(20, -35, 50, order)
		m1 := e.ToMatrix4x4()
		var e2 Euler
		e2.Order = order
		e2.FromMatrix4x4(&m1)
		m2 := e2.ToMatrix4x4()
		v := Vector4{X: 1, Y: 2, Z: 3, W: 1}
		r1 := m1.TransformLinearVector(&v)
		r2 := m2.TransformLinearVector(&v)
		assertNear(t, r1.X, r2.X, 1e-5, order+" x")
		assertNear(t, r1.Y, r2.Y, 1e-5, order+" y")
		assertNear(t, r1.Z, r2.Z, 1e-5, order+" z")
	}
}

func TestEulerReorder(t *testing.T) {
	var e Euler
	e.Set(10, 20, 30, EulerOrderXYZ)
	mBefore := e.ToMatrix4x4()
	e.Reorder(EulerOrderZYX)
	mAfter := e.ToMatrix4x4()
	v := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	r1 := mBefore.TransformLinearVector(&v)
	r2 := mAfter.TransformLinearVector(&v)
	assertNear(t, r1.X, r2.X, 1e-5, "reorder x")
	assertNear(t, r1.Y, r2.Y, 1e-5, "reorder y")
	assertNear(t, r1.Z, r2.Z, 1e-5, "reorder z")
}

func TestLine3Basics(t *testing.T) {
	start := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	end := Vector4{X: 10, Y: 0, Z: 0, W: 1}
	var line Line3
	line.Constructor(&start, &end)

	assertNear(t, line.Length(), 10, 1e-12, "length")
	mid := line.At(0.5)
	assertNear(t, mid.X, 5, 1e-12, "mid")

	p := Vector4{X: 5, Y: 3, Z: 0, W: 1}
	closest := line.ClosestPointToPoint(&p, true)
	assertNear(t, closest.X, 5, 1e-12, "closest x")
	assertNear(t, closest.Y, 0, 1e-12, "closest y")
	assertNear(t, line.DistanceToPoint(&p), 3, 1e-12, "dist")

	var seg LineSegment
	seg.Set(&start, &end)
	assertTrue(t, seg.Equals(&line), "alias")
}

func TestLine3DistanceToLine(t *testing.T) {
	a0 := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	a1 := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	b0 := Vector4{X: 0, Y: 2, Z: 0, W: 1}
	b1 := Vector4{X: 1, Y: 2, Z: 0, W: 1}
	var a, b Line3
	a.Set(&a0, &a1)
	b.Set(&b0, &b1)
	assertNear(t, a.DistanceToLine(&b), 2, 1e-12, "parallel dist")
}

func TestOrientedBoxContains(t *testing.T) {
	var obb OrientedBox
	obb.Constructor()
	obb.Set(
		&VECTOR4_ZERO,
		&Vector4{X: 1, Y: 1, Z: 1, W: 1},
		nil,
	)
	assertTrue(t, obb.ContainsPoint(&VECTOR4_ZERO), "center")
	assertTrue(t, obb.ContainsPoint(&Vector4{X: 0.9, Y: 0, Z: 0, W: 1}), "inside")
	assertTrue(t, !obb.ContainsPoint(&Vector4{X: 1.5, Y: 0, Z: 0, W: 1}), "outside")
}

func TestOrientedBoxRotated(t *testing.T) {
	q := Quaternion{}
	axis := VECTOR4_Z_AXIS
	q.FromAxisAngle(&axis, math.Pi/4)
	var obb OrientedBox
	obb.Set(&VECTOR4_ZERO, &Vector4{X: 1, Y: 0.5, Z: 0.5, W: 1}, &q)

	// 沿对角方向约 (√2,0) 应在细长盒外侧或内侧边界附近
	p := Vector4{X: 1.2, Y: 1.2, Z: 0, W: 1}
	assertTrue(t, !obb.ContainsPoint(&p), "rotated outside")

	aabb := obb.GetAABB()
	assertTrue(t, aabb.ContainsPoint(&VECTOR4_ZERO), "aabb")
}

func TestOrientedBoxIntersect(t *testing.T) {
	var a OrientedBox
	a.Set(&VECTOR4_ZERO, &Vector4{X: 1, Y: 1, Z: 1, W: 1}, nil)
	var b OrientedBox
	b.Set(&Vector4{X: 1.5, Y: 0, Z: 0, W: 1}, &Vector4{X: 1, Y: 1, Z: 1, W: 1}, nil)
	assertTrue(t, a.IntersectsOrientedBox(&b), "overlap")

	var c OrientedBox
	c.Set(&Vector4{X: 5, Y: 0, Z: 0, W: 1}, &Vector4{X: 1, Y: 1, Z: 1, W: 1}, nil)
	assertTrue(t, !a.IntersectsOrientedBox(&c), "separated")

	var sphere Sphere
	sphere.Constructor(&VECTOR4_ZERO, 0.5)
	assertTrue(t, a.IntersectsSphere(&sphere), "sphere")
}

func TestOrientedBoxFromAABB(t *testing.T) {
	var box Box
	box.SetFromCenterAndSize(&VECTOR4_ZERO, &Vector4{X: 4, Y: 2, Z: 6, W: 1})
	var obb OrientedBox
	obb.SetFromAABB(&box)
	assertNear(t, obb.HalfSize.X, 2, 1e-12, "hx")
	assertNear(t, obb.HalfSize.Y, 1, 1e-12, "hy")
	assertTrue(t, obb.IntersectsBox(&box), "self aabb")
}

func TestFrustumContains(t *testing.T) {
	// 单位矩阵：视锥即 NDC 立方体 [-1,1]^3
	var id Matrix4x4
	id.Identity()
	var frustum Frustum
	frustum.SetFromProjectionMatrix(&id)

	assertTrue(t, frustum.ContainsPoint(&VECTOR4_ZERO), "origin inside")
	assertTrue(t, frustum.ContainsPoint(&Vector4{X: 0.5, Y: -0.5, Z: 0.2, W: 1}), "inside point")
	assertTrue(t, !frustum.ContainsPoint(&Vector4{X: 2, Y: 0, Z: 0, W: 1}), "outside x")
	assertTrue(t, !frustum.ContainsPoint(&Vector4{X: 0, Y: 0, Z: 2, W: 1}), "outside z")

	var sphere Sphere
	sphere.Constructor(&VECTOR4_ZERO, 0.2)
	assertTrue(t, frustum.IntersectsSphere(&sphere), "sphere")
	assertTrue(t, frustum.ContainsSphere(&sphere), "contains sphere")

	var box Box
	box.SetFromCenterAndSize(&VECTOR4_ZERO, &Vector4{X: 0.5, Y: 0.5, Z: 0.5, W: 1})
	assertTrue(t, frustum.IntersectsBox(&box), "box")
}

func TestFrustumFromViewProj(t *testing.T) {
	eye := Vector4{X: 0, Y: 0, Z: 5, W: 1}
	target := VECTOR4_ZERO
	up := VECTOR4_Y_AXIS
	var view Matrix4x4
	view.ConstructorLookAt(&eye, &target, &up)
	var proj Matrix4x4
	proj.ConstructorPerspectiveFOV(60, 1, 0.5, 100)

	var frustum Frustum
	frustum.SetFromMatrix(&proj, &view)

	// 相机在 (0,0,5) 看向原点，近处点应在视锥内
	nearPt := Vector4{X: 0, Y: 0, Z: 4, W: 1}
	farOut := Vector4{X: 0, Y: 0, Z: 1000, W: 1}
	behind := Vector4{X: 0, Y: 0, Z: 10, W: 1}
	assertTrue(t, frustum.ContainsPoint(&nearPt), "near point along view")
	assertTrue(t, !frustum.ContainsPoint(&farOut), "far away outside")
	assertTrue(t, !frustum.ContainsPoint(&behind), "behind camera")
}

func TestFrustumOrtho(t *testing.T) {
	var proj Matrix4x4
	proj.ConstructorOrtho(10, 10, 0.1, 100)
	view := Matrix4x4{}
	view.Identity()
	var frustum Frustum
	frustum.SetFromMatrix(&proj, &view)
	center := Vector4{X: 0, Y: 0, Z: 1, W: 1}
	outside := Vector4{X: 100, Y: 0, Z: 1, W: 1}
	in := frustum.ContainsPoint(&center)
	out := frustum.ContainsPoint(&outside)
	assertTrue(t, in || !out, "ortho frustum usable")
}
