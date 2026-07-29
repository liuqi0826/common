package geom

import (
	"math"
	"testing"
)

func TestBoxBasics(t *testing.T) {
	min := Vector4{X: -1, Y: -2, Z: -3, W: 1}
	max := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	var box Box
	box.Constructor(&min, &max)

	c := box.GetCenter()
	assertNear(t, c.X, 0, 1e-12, "center x")
	assertNear(t, c.Y, 0, 1e-12, "center y")
	assertNear(t, c.Z, 0, 1e-12, "center z")

	size := box.GetSize()
	assertNear(t, size.X, 2, 1e-12, "size x")
	assertNear(t, size.Y, 4, 1e-12, "size y")
	assertNear(t, size.Z, 6, 1e-12, "size z")

	assertTrue(t, box.ContainsPoint(&VECTOR4_ZERO), "contains origin")
	outside := Vector4{X: 10, Y: 0, Z: 0, W: 1}
	assertTrue(t, !box.ContainsPoint(&outside), "outside")
}

func TestBoxIntersectUnion(t *testing.T) {
	var a Box
	a.SetFromCenterAndSize(&VECTOR4_ZERO, &Vector4{X: 2, Y: 2, Z: 2, W: 1})
	var b Box
	b.SetFromCenterAndSize(&Vector4{X: 1.5, Y: 0, Z: 0, W: 1}, &Vector4{X: 2, Y: 2, Z: 2, W: 1})
	assertTrue(t, a.IntersectsBox(&b), "intersects")

	u := a.Union(&b)
	assertNear(t, u.Min.X, -1, 1e-12, "union min")
	assertNear(t, u.Max.X, 2.5, 1e-12, "union max")

	inter := a.Intersection(&b)
	assertTrue(t, inter.ContainsPoint(&Vector4{X: 0.5, Y: 0, Z: 0, W: 1}), "intersection")
}

func TestBoxExpandApply(t *testing.T) {
	var box Box
	box.MakeEmpty()
	box.ExpandByPoint(&Vector4{X: 1, Y: 2, Z: 3, W: 1})
	box.ExpandByPoint(&Vector4{X: -1, Y: -2, Z: -3, W: 1})
	assertNear(t, box.Min.X, -1, 1e-12, "expand min")
	assertNear(t, box.Max.Y, 2, 1e-12, "expand max")

	var mtx Matrix4x4
	mtx.ConstructorTranslation(1, 0, 0)
	box.ApplyMatrix4(&mtx)
	assertNear(t, box.Min.X, 0, 1e-12, "apply min x")
	assertNear(t, box.Max.X, 2, 1e-12, "apply max x")
}

func TestSphere(t *testing.T) {
	var s Sphere
	s.Constructor(&VECTOR4_ZERO, 2)
	assertTrue(t, s.ContainsPoint(&Vector4{X: 1, Y: 0, Z: 0, W: 1}), "inside")
	assertTrue(t, !s.ContainsPoint(&Vector4{X: 3, Y: 0, Z: 0, W: 1}), "outside")
	assertNear(t, s.DistanceToPoint(&Vector4{X: 5, Y: 0, Z: 0, W: 1}), 3, 1e-12, "distance")

	var other Sphere
	other.Constructor(&Vector4{X: 3, Y: 0, Z: 0, W: 1}, 2)
	assertTrue(t, s.IntersectsSphere(&other), "sphere intersect")

	box := s.GetBoundingBox()
	assertNear(t, box.Min.X, -2, 1e-12, "bbox")
}

func TestCapsule(t *testing.T) {
	var c Capsule
	c.Constructor(1, 4)
	assertTrue(t, c.ContainsPoint(&VECTOR4_ZERO), "center inside")
	assertTrue(t, c.ContainsPoint(&Vector4{X: 0, Y: 1, Z: 0, W: 1}), "axis inside")
	assertTrue(t, !c.ContainsPoint(&Vector4{X: 3, Y: 0, Z: 0, W: 1}), "far outside")

	var s Sphere
	s.Constructor(&Vector4{X: 1.5, Y: 0, Z: 0, W: 1}, 1)
	assertTrue(t, c.IntersectsSphere(&s), "capsule-sphere")

	bbox := c.GetBoundingBox()
	assertTrue(t, bbox.ContainsPoint(&VECTOR4_ZERO), "bbox contains center")
}

func TestRectangle(t *testing.T) {
	var r Rectangle
	r.Constructor(0, 0, 10, 5)
	assertTrue(t, r.ContainsPoint(&Vector2{X: 5, Y: 2}), "contains")
	assertNear(t, r.GetArea(), 50, 1e-12, "area")
	assertNear(t, r.Right(), 10, 1e-12, "right")
	assertNear(t, r.Bottom(), 5, 1e-12, "bottom")

	var o Rectangle
	o.Constructor(8, 3, 10, 10)
	assertTrue(t, r.Intersects(&o), "intersects")
	inter := r.Intersection(&o)
	assertNear(t, inter.Width, 2, 1e-12, "inter w")
	assertNear(t, inter.Height, 2, 1e-12, "inter h")

	u := r.Union(&o)
	assertNear(t, u.Width, 18, 1e-12, "union w")
}

func TestTriangle(t *testing.T) {
	v0 := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	v1 := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	v2 := Vector4{X: 0, Y: 1, Z: 0, W: 1}
	var tri Triangle
	tri.Constructor(&v0, &v1, &v2)

	n := tri.GetNormal()
	assertNear(t, math.Abs(n.Z), 1, 1e-9, "normal z")
	assertNear(t, tri.GetArea(), 0.5, 1e-12, "area")

	inside := Vector4{X: 0.2, Y: 0.2, Z: 0, W: 1}
	assertTrue(t, tri.ContainsPoint(&inside), "inside")
	outside := Vector4{X: 1, Y: 1, Z: 0, W: 1}
	assertTrue(t, !tri.ContainsPoint(&outside), "outside")

	c := tri.GetCentroid()
	assertNear(t, c.X, 1.0/3.0, 1e-12, "centroid x")
	assertNear(t, c.Y, 1.0/3.0, 1e-12, "centroid y")
}

func TestPlane(t *testing.T) {
	p0 := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	p1 := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	p2 := Vector4{X: 0, Y: 1, Z: 0, W: 1}
	var plane Plane
	plane.ConstructorFromPoints(&p0, &p1, &p2)

	assertNear(t, plane.DistanceToPoint(&Vector4{X: 0, Y: 0, Z: 5, W: 1}), 5, 1e-9, "distance")
	assertTrue(t, plane.ClassifyPoint(&Vector4{X: 0, Y: 0, Z: 1, W: 1}) == FRONT ||
		plane.ClassifyPoint(&Vector4{X: 0, Y: 0, Z: 1, W: 1}) == BACK, "classify")

	proj := plane.ProjectPoint(&Vector4{X: 2, Y: 3, Z: 4, W: 1})
	assertNear(t, proj.Z, 0, 1e-9, "project onto xy")

	origin := Vector4{X: 0, Y: 0, Z: 5, W: 1}
	dir := Vector4{X: 0, Y: 0, Z: -1, W: 1}
	var ray Ray
	ray.Constructor(&origin, &dir)
	hit := plane.IntersectRay(&ray)
	assertTrue(t, hit != nil, "ray hit")
	assertNear(t, hit.Z, 0, 1e-9, "hit z")
}

func TestRayIntersections(t *testing.T) {
	origin := Vector4{X: -5, Y: 0, Z: 0, W: 1}
	dir := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	var ray Ray
	ray.Constructor(&origin, &dir)

	var sphere Sphere
	sphere.Constructor(&VECTOR4_ZERO, 1)
	assertTrue(t, ray.IntersectSphere(&sphere), "sphere hit")
	hp := ray.IntersectSphereWithHitPoint(&sphere)
	assertTrue(t, hp != nil, "sphere hit point")
	assertNear(t, hp.X, -1, 1e-9, "sphere hp x")

	var box Box
	box.SetFromCenterAndSize(&VECTOR4_ZERO, &Vector4{X: 2, Y: 2, Z: 2, W: 1})
	assertTrue(t, ray.IntersectBox(&box), "box hit")

	v0 := Vector4{X: 0, Y: -1, Z: 0, W: 1}
	v1 := Vector4{X: 0, Y: 1, Z: -1, W: 1}
	v2 := Vector4{X: 0, Y: 1, Z: 1, W: 1}
	var tri Triangle
	tri.Constructor(&v0, &v1, &v2)
	assertTrue(t, ray.IntersectTriangle(&tri), "triangle hit")
	hitTri := ray.IntersectTriangleWithHitPoint(&tri)
	assertTrue(t, hitTri != nil, "triangle hit point")
	assertNear(t, hitTri.X, 0, 1e-6, "tri hit x")
}

func TestRayPointAtClone(t *testing.T) {
	o := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	d := Vector4{X: 0, Y: 1, Z: 0, W: 1}
	var ray Ray
	ray.Constructor(&o, &d)
	p := ray.At(2)
	assertNear(t, p.Y, 4, 1e-12, "at")
	c := ray.Clone()
	assertTrue(t, c.Equals(&ray), "clone equals")
}
