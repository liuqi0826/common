package geom

import (
	"math"
	"testing"
)

func TestMathConstants(t *testing.T) {
	assertNear(t, Tau, 2*Pi, 1e-12, "tau")
	assertNear(t, Deg2Rad*180, Pi, 1e-12, "deg2rad")
	assertNear(t, Rad2Deg*Pi, 180, 1e-12, "rad2deg")
	assertTrue(t, AlmostZero(1e-12), "almost zero")
	assertTrue(t, !AlmostZero(1), "not zero")
	assertTrue(t, IsFinite(1), "finite")
	assertTrue(t, !IsFinite(Infinity), "inf")
}

func TestNormalizeAngle(t *testing.T) {
	assertNear(t, NormalizeAngleDeg(270), -90, 1e-9, "deg")
	assertNear(t, NormalizeAngleRad(3*Pi/2), -HalfPi, 1e-9, "rad")
}

func TestInterpolateHelpers(t *testing.T) {
	assertNear(t, Remap(5, 0, 10, 0, 100), 50, 1e-12, "remap")
	assertNear(t, Repeat(7, 5), 2, 1e-12, "repeat")
	assertNear(t, PingPong(7, 5), 3, 1e-12, "pingpong")
	assertNear(t, DeltaAngle(10, 350), -20, 1e-9, "delta")
	assertNear(t, LerpAngle(10, 350, 0.5), 0, 1e-9, "lerpAngle")
	assertNear(t, MoveTowards(0, 10, 3), 3, 1e-12, "move")
	assertNear(t, Damp(0, 10, 100, 1), 10, 1e-6, "damp")

	vel := 0.0
	v := SmoothDamp(0, 10, &vel, 0.2, Infinity, 0.016)
	assertTrue(t, v > 0 && v < 10, "smoothDamp progress")
	assertNear(t, EaseInOutCubic(0.5), 0.5, 1e-9, "ease mid")
}

func TestMoveTowardsVectors(t *testing.T) {
	a := Vector2{X: 0, Y: 0}
	b := Vector2{X: 10, Y: 0}
	m := MoveTowardsVector2(&a, &b, 3)
	assertNear(t, m.X, 3, 1e-12, "v2")

	a4 := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	b4 := Vector4{X: 0, Y: 0, Z: 10, W: 1}
	m4 := MoveTowardsVector4(&a4, &b4, 4)
	assertNear(t, m4.Z, 4, 1e-12, "v4")
}

func TestBezierCubic(t *testing.T) {
	p0 := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	p1 := Vector4{X: 1, Y: 1, Z: 0, W: 1}
	p2 := Vector4{X: 2, Y: 1, Z: 0, W: 1}
	p3 := Vector4{X: 3, Y: 0, Z: 0, W: 1}
	start := BezierCubic3(&p0, &p1, &p2, &p3, 0)
	endPt := BezierCubic3(&p0, &p1, &p2, &p3, 1)
	assertTrue(t, start.Equals(&p0), "t0")
	assertTrue(t, endPt.Equals(&p3), "t1")

	var curve BezierCubic3D
	curve.Set(&p0, &p1, &p2, &p3)
	mid := curve.Evaluate(0.5)
	assertNear(t, mid.X, 1.5, 1e-9, "mid x")
	len := curve.ApproximateLength(32)
	assertTrue(t, len > 3 && len < 5, "length")
}

func TestCatmullRomSpline(t *testing.T) {
	pts := []Vector2{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
		{X: 2, Y: 0},
		{X: 3, Y: 1},
	}
	var spline CatmullRomSpline2D
	spline.Set(pts, false)
	start := spline.Evaluate(0)
	assertTrue(t, Vector2Equals(&start, &pts[0]), "start")
	end := spline.Evaluate(1)
	assertNear(t, end.X, 3, 1e-9, "end x")
	assertTrue(t, spline.ApproximateLength(64) > 0, "len")
}

func TestHermite(t *testing.T) {
	p0 := Vector2{X: 0, Y: 0}
	p1 := Vector2{X: 1, Y: 0}
	m0 := Vector2{X: 0, Y: 1}
	m1 := Vector2{X: 0, Y: -1}
	mid := Hermite2(&p0, &m0, &p1, &m1, 0.5)
	assertNear(t, mid.X, 0.5, 1e-9, "hx")
	assertTrue(t, mid.Y > 0, "arch")
}

func TestHitInfoRaycast(t *testing.T) {
	origin := Vector4{X: -5, Y: 0, Z: 0, W: 1}
	dir := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	var ray Ray
	ray.Constructor(&origin, &dir)

	var sphere Sphere
	sphere.Constructor(&VECTOR4_ZERO, 1)
	hit := ray.RaycastSphere(&sphere)
	assertTrue(t, hit.IsHit(), "sphere hit")
	assertNear(t, hit.Point.X, -1, 1e-9, "point")
	assertNear(t, hit.T, 4, 1e-9, "t")
	assertTrue(t, hit.Normal.X < 0, "normal outward")

	var box Box
	box.SetFromCenterAndSize(&VECTOR4_ZERO, &Vector4{X: 2, Y: 2, Z: 2, W: 1})
	hitBox := ray.RaycastBox(&box)
	assertTrue(t, hitBox.IsHit(), "box")

	miss := ray.RaycastSphere(&Sphere{Center: Vector4{X: 0, Y: 10, Z: 0, W: 1}, Radius: 1})
	assertTrue(t, !miss.IsHit(), "miss")

	best := ClosestHit(miss, hit, hitBox)
	assertTrue(t, best.IsHit(), "closest")
	assertNear(t, best.T, math.Min(hit.T, hitBox.T), 1e-9, "closest t")
}

func TestHitInfoPlaneTriangle(t *testing.T) {
	origin := Vector4{X: 0, Y: 0, Z: 5, W: 1}
	dir := Vector4{X: 0, Y: 0, Z: -1, W: 1}
	var ray Ray
	ray.Constructor(&origin, &dir)

	var plane Plane
	plane.ConstructorFromPoints(
		&Vector4{X: 0, Y: 0, Z: 0, W: 1},
		&Vector4{X: 1, Y: 0, Z: 0, W: 1},
		&Vector4{X: 0, Y: 1, Z: 0, W: 1},
	)
	hit := ray.RaycastPlane(&plane)
	assertTrue(t, hit.IsHit(), "plane")
	assertNear(t, hit.Point.Z, 0, 1e-9, "z")

	var tri Triangle
	tri.Constructor(
		&Vector4{X: -1, Y: -1, Z: 0, W: 1},
		&Vector4{X: 1, Y: -1, Z: 0, W: 1},
		&Vector4{X: 0, Y: 1, Z: 0, W: 1},
	)
	hitTri := ray.RaycastTriangle(&tri)
	assertTrue(t, hitTri.IsHit(), "triangle")
}
