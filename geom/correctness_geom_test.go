package geom

import (
	"math"
	"testing"
)

func TestBoxDistanceAndClamp(t *testing.T) {
	var box Box
	box.Constructor(&Vector4{X: -1, Y: -2, Z: -3, W: 1}, &Vector4{X: 1, Y: 2, Z: 3, W: 1})
	outside := Vector4{X: 5, Y: 0, Z: 0, W: 1}
	assertNear(t, box.DistanceToPoint(&outside), 4, 1e-12, "dist")
	clamped := box.ClampPoint(&outside)
	assertVec4Near(t, &clamped, &Vector4{X: 1, Y: 0, Z: 0, W: 1}, 1e-12, "clamp")
	assertTrue(t, box.ContainsPoint(&VECTOR4_ZERO), "contains")
	assertNear(t, box.GetCenter().X, 0, 1e-12, "center")
}

func TestSphereDistance(t *testing.T) {
	var s Sphere
	s.Constructor(&VECTOR4_ZERO, 2)
	p := Vector4{X: 5, Y: 0, Z: 0, W: 1}
	assertNear(t, s.DistanceToPoint(&p), 3, 1e-12, "dist")
	assertTrue(t, s.ContainsPoint(&Vector4{X: 1, Y: 0, Z: 0, W: 1}), "inside")
	assertFalse(t, s.ContainsPoint(&p), "outside")
}

func TestCapsuleDistance(t *testing.T) {
	var c Capsule
	c.Constructor(1, 4) // 圆柱段高 2，半球半径 1
	side := Vector4{X: 3, Y: 0, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&side), 2, 1e-12, "side")
	above := Vector4{X: 0, Y: 5, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&above), 3, 1e-12, "cap")
	assertTrue(t, c.ContainsPoint(&VECTOR4_ZERO), "center")
	assertFalse(t, c.ContainsPoint(&side), "outside")
}

func TestCylinderDistanceClosest(t *testing.T) {
	var c Cylinder
	c.Constructor(2, 4)
	side := Vector4{X: 5, Y: 0, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&side), 3, 1e-12, "radial")
	closest := c.ClosestPoint(&side)
	assertNear(t, closest.X, 2, 1e-12, "closest x")
	assertNear(t, closest.Y, 0, 1e-12, "closest y")

	above := Vector4{X: 0, Y: 5, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&above), 3, 1e-12, "above axis")
	corner := Vector4{X: 5, Y: 5, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&corner), math.Sqrt(9+9), 1e-9, "corner")

	inside := Vector4{X: 0.5, Y: 0, Z: 0, W: 1}
	assertTrue(t, c.DistanceToPoint(&inside) < 0, "inside negative")
}

func TestConeDistanceClosest(t *testing.T) {
	var c Cone
	c.Constructor(2, 4)
	// 底面 y=-2 外沿
	p := Vector4{X: 4, Y: -2, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&p), 2, 1e-12, "base rim")
	closest := c.ClosestPoint(&p)
	assertNear(t, closest.X, 2, 1e-12, "closest")
	assertNear(t, closest.Y, -2, 1e-12, "closest y")

	aboveApex := Vector4{X: 0, Y: 5, Z: 0, W: 1}
	assertNear(t, c.DistanceToPoint(&aboveApex), 3, 1e-12, "above apex")
}

func TestTriangleBarycentric(t *testing.T) {
	a := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	b := Vector4{X: 2, Y: 0, Z: 0, W: 1}
	c := Vector4{X: 0, Y: 2, Z: 0, W: 1}
	var tri Triangle
	tri.Constructor(&a, &b, &c)

	mid := Vector4{X: 0.5, Y: 0.5, Z: 0, W: 1}
	u, v, w := tri.GetBarycentricCoordinates(&mid)
	assertNear(t, u+v+w, 1, 1e-9, "sum")
	assertTrue(t, tri.ContainsPoint(&mid), "inside")
	assertFalse(t, tri.ContainsPoint(&Vector4{X: 2, Y: 2, Z: 0, W: 1}), "outside")

	// 顶点 A：w=1（实现约定）
	ua, va, wa := tri.GetBarycentricCoordinates(&a)
	assertNear(t, wa, 1, 1e-9, "A.w")
	assertNear(t, ua+va, 0, 1e-9, "A.uv")

	out := Vector4{X: 3, Y: 0, Z: 0, W: 1}
	cp := tri.ClosestPoint(&out)
	assertNear(t, cp.X, 2, 1e-6, "closest on edge")
	assertNear(t, cp.Y, 0, 1e-6, "closest y")
}

func TestLine3ClampFalseAndSkew(t *testing.T) {
	start := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	end := Vector4{X: 2, Y: 0, Z: 0, W: 1}
	var line Line3
	line.Constructor(&start, &end)

	p := Vector4{X: 5, Y: 4, Z: 0, W: 1}
	tParam := line.ClosestPointToPointParameter(&p, false)
	assertNear(t, tParam, 2.5, 1e-12, "unclamped t")
	unclamped := line.ClosestPointToPoint(&p, false)
	assertNear(t, unclamped.X, 5, 1e-12, "unclamped x")
	clamped := line.ClosestPointToPoint(&p, true)
	assertNear(t, clamped.X, 2, 1e-12, "clamped x")
	assertNear(t, line.DistanceToPoint(&p), math.Sqrt(9+16), 1e-9, "seg dist")

	// 异面：x 轴线段与平行于 z、在 y=3 的线段
	a0 := Vector4{X: -1, Y: 0, Z: 0, W: 1}
	a1 := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	b0 := Vector4{X: 0, Y: 3, Z: -1, W: 1}
	b1 := Vector4{X: 0, Y: 3, Z: 1, W: 1}
	var a, b Line3
	a.Set(&a0, &a1)
	b.Set(&b0, &b1)
	assertNear(t, a.DistanceToLine(&b), 3, 1e-12, "skew")
}

func TestOrientedBoxDistance(t *testing.T) {
	var obb OrientedBox
	obb.Constructor()
	q := Quaternion{}
	z := VECTOR4_Z_AXIS
	q.FromAxisAngle(&z, math.Pi/4)
	obb.Set(&VECTOR4_ZERO, &Vector4{X: 1, Y: 1, Z: 1, W: 1}, &q)

	// 未旋转时 (2,0,0) 距离 1；45° 后 X 轴指向对角线
	p := Vector4{X: 3, Y: 0, Z: 0, W: 1}
	d := obb.DistanceToPoint(&p)
	assertTrue(t, d > 0, "outside")
	cp := obb.ClosestPoint(&p)
	assertTrue(t, obb.ContainsPoint(&cp) || obb.DistanceToPoint(&cp) < 1e-9, "closest on surface")
}

func TestPolygonDistanceClosest(t *testing.T) {
	pts := []Vector2{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 4, Y: 3}, {X: 0, Y: 3}}
	var poly Polygon
	poly.Constructor(pts)
	outside := Vector2{X: 6, Y: 1.5}
	assertNear(t, poly.DistanceToPoint(&outside), 2, 1e-12, "dist")
	cp := poly.ClosestPoint(&outside)
	assertNear(t, cp.X, 4, 1e-12, "cp x")
	assertNear(t, cp.Y, 1.5, 1e-12, "cp y")
	inside := Vector2{X: 2, Y: 1}
	assertNear(t, poly.DistanceToPoint(&inside), 0, 1e-12, "inside")
}

func TestPolylineDistance(t *testing.T) {
	pts := []Vector2{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}}
	var pl Polyline
	pl.Constructor(pts)
	p := Vector2{X: 5, Y: 3}
	assertNear(t, pl.DistanceToPoint(&p), 3, 1e-12, "dist")
	cp := pl.ClosestPoint(&p)
	assertNear(t, cp.X, 5, 1e-12, "cp")
	assertNear(t, cp.Y, 0, 1e-12, "cp y")
}

func TestCircleDiskDistance(t *testing.T) {
	c := Vector2{X: 0, Y: 0}
	var circle Circle
	circle.Constructor(&c, 5)
	assertNear(t, circle.DistanceToPoint(&Vector2{X: 10, Y: 0}), 5, 1e-12, "circle")
	cp := circle.ClosestPoint(&Vector2{X: 10, Y: 0})
	assertNear(t, cp.X, 5, 1e-12, "circle cp")

	var disk Disk
	disk.Constructor(&c, 5)
	assertNear(t, disk.DistanceToPoint(&Vector2{X: 10, Y: 0}), 5, 1e-12, "disk")
	assertNear(t, disk.DistanceToPoint(&VECTOR2_ZERO), -5, 1e-12, "disk inside signed")
}

func TestRayDistanceAndIntersections(t *testing.T) {
	origin := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	dir := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	var ray Ray
	ray.Constructor(&origin, &dir)

	p := Vector4{X: 2, Y: 3, Z: 0, W: 1}
	assertNear(t, ray.DistanceToPoint(&p), 3, 1e-12, "ray dist")
	cp := ray.ClosestPoint(&p)
	assertNear(t, cp.X, 2, 1e-12, "ray cp")

	behind := Vector4{X: -2, Y: 4, Z: 0, W: 1}
	assertNear(t, ray.DistanceToPoint(&behind), math.Sqrt(4+16), 1e-9, "behind clamps to origin")
	cpBehind := ray.ClosestPoint(&behind)
	assertNear(t, cpBehind.X, 0, 1e-12, "behind cp")
	assertNear(t, cpBehind.Y, 0, 1e-12, "behind cp y")

	var plane Plane
	plane.Constructor(&Vector4{X: 5, Y: 0, Z: 0, W: 1}, &VECTOR4_X_AXIS)
	assertTrue(t, ray.IntersectPlane(&plane), "plane")
	hit := ray.IntersectPlaneHitPoint(&plane)
	assertNear(t, hit.X, 5, 1e-9, "plane hit")

	var sph Sphere
	sph.Constructor(&Vector4{X: 10, Y: 0, Z: 0, W: 1}, 2)
	assertTrue(t, ray.IntersectSphere(&sph), "sphere")
	sh := ray.IntersectSphereWithHitPoint(&sph)
	assertNear(t, sh.X, 8, 1e-9, "sphere hit")

	a := Vector4{X: 4, Y: -1, Z: -1, W: 1}
	b := Vector4{X: 4, Y: 1, Z: -1, W: 1}
	c := Vector4{X: 4, Y: 0, Z: 1, W: 1}
	var tri Triangle
	tri.Constructor(&a, &b, &c)
	assertTrue(t, ray.IntersectTriangle(&tri), "tri")
	th := ray.IntersectTriangleWithHitPoint(&tri)
	assertNear(t, th.X, 4, 1e-6, "tri hit")

	var box Box
	box.Constructor(&Vector4{X: 6, Y: -1, Z: -1, W: 1}, &Vector4{X: 8, Y: 1, Z: 1, W: 1})
	assertTrue(t, ray.IntersectAABB(&box), "aabb")
	ah := ray.IntersectAABBWithHitPoint(&box)
	assertNear(t, ah.X, 6, 1e-9, "aabb hit")
}

func TestPlaneDistance(t *testing.T) {
	var plane Plane
	plane.Constructor(&VECTOR4_ZERO, &VECTOR4_Y_AXIS)
	assertNear(t, plane.DistanceToPoint(&Vector4{X: 1, Y: 3, Z: 0, W: 1}), 3, 1e-12, "dist")
	assertNear(t, plane.DistanceToPoint(&Vector4{X: 0, Y: -2, Z: 0, W: 1}), -2, 1e-12, "signed")
}

func TestFrustumPerspectiveContains(t *testing.T) {
	eye := Vector4{X: 0, Y: 0, Z: 5, W: 1}
	target := VECTOR4_ZERO
	up := VECTOR4_Y_AXIS
	var view Matrix4x4
	view.ConstructorLookAt(&eye, &target, &up)
	var proj Matrix4x4
	proj.ConstructorPerspectiveFOV(60, 1, 0.5, 100)

	var fr Frustum
	fr.SetFromMatrix(&proj, &view)
	assertTrue(t, fr.ContainsPoint(&Vector4{X: 0, Y: 0, Z: 4, W: 1}), "near along view")
	assertFalse(t, fr.ContainsPoint(&Vector4{X: 0, Y: 0, Z: 1000, W: 1}), "far outside")
	assertFalse(t, fr.ContainsPoint(&Vector4{X: 0, Y: 0, Z: 10, W: 1}), "behind camera")

	// 纯投影矩阵（无 view）亦应能提取有效平面
	var id Matrix4x4
	id.Identity()
	fr.SetFromProjectionMatrix(&id)
	assertTrue(t, fr.ContainsPoint(&VECTOR4_ZERO), "ndc identity")
}

func TestPerspectiveOrthoValues(t *testing.T) {
	var p Matrix4x4
	p.ConstructorPerspective(10, 20, 1, 101)
	assertNear(t, p.Raw[0], 2.0*1/10, 1e-12, "persp sx")
	assertNear(t, p.Raw[5], 2.0*1/20, 1e-12, "persp sy")
	assertNear(t, p.Raw[10], 101.0/(101-1), 1e-12, "persp z")

	var fov Matrix4x4
	fov.ConstructorPerspectiveFOV(90, 2, 1, 101)
	f := 1.0 / math.Tan(DegToRad(90)*0.5)
	assertNear(t, fov.Raw[0], f/2, 1e-12, "fov sx")
	assertNear(t, fov.Raw[5], f, 1e-12, "fov sy")

	var o Matrix4x4
	o.ConstructorOrtho(10, 20, 1, 101)
	assertNear(t, o.Raw[0], 0.2, 1e-12, "ortho sx")
	assertNear(t, o.Raw[5], 0.1, 1e-12, "ortho sy")
}
