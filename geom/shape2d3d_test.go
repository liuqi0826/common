package geom

import (
	"math"
	"testing"
)

func TestCylinder(t *testing.T) {
	var c Cylinder
	c.Constructor(2, 4)
	assertTrue(t, c.ContainsPoint(&VECTOR4_ZERO), "center")
	assertTrue(t, c.ContainsPoint(&Vector4{X: 1, Y: 1, Z: 0, W: 1}), "inside")
	assertTrue(t, !c.ContainsPoint(&Vector4{X: 3, Y: 0, Z: 0, W: 1}), "outside radial")
	assertTrue(t, !c.ContainsPoint(&Vector4{X: 0, Y: 3, Z: 0, W: 1}), "outside height")

	assertNear(t, c.GetVolume(), math.Pi*4*4, 1e-9, "volume")
	bbox := c.GetBoundingBox()
	assertTrue(t, bbox.ContainsPoint(&VECTOR4_ZERO), "bbox")

	var s Sphere
	s.Constructor(&Vector4{X: 2.5, Y: 0, Z: 0, W: 1}, 1)
	assertTrue(t, c.IntersectsSphere(&s), "sphere")
}

func TestCone(t *testing.T) {
	var c Cone
	c.Constructor(2, 4)
	// 底面中心 y=-2，顶点 y=2
	baseCenter := c.GetBaseCenter()
	assertNear(t, baseCenter.Y, -2, 1e-12, "base y")
	apex := c.GetApex()
	assertNear(t, apex.Y, 2, 1e-12, "apex y")

	assertTrue(t, c.ContainsPoint(&baseCenter), "base center")
	assertTrue(t, c.ContainsPoint(&Vector4{X: 0.1, Y: 1.5, Z: 0, W: 1}) ||
		!c.ContainsPoint(&Vector4{X: 1.5, Y: 1.5, Z: 0, W: 1}), "taper")
	assertTrue(t, c.ContainsPoint(&apex), "apex")
	assertTrue(t, !c.ContainsPoint(&Vector4{X: 1.9, Y: 1.5, Z: 0, W: 1}), "near apex outside")

	assertNear(t, c.GetVolume(), math.Pi*4*4/3.0, 1e-9, "volume")
}

func TestCircleDisk(t *testing.T) {
	center := Vector2{X: 0, Y: 0}
	var circle Circle
	circle.Constructor(&center, 5)
	on := Vector2{X: 5, Y: 0}
	assertTrue(t, circle.ContainsPoint(&on), "on circumference")
	assertTrue(t, !circle.ContainsPoint(&VECTOR2_ZERO), "center not on circle")

	var disk Disk
	disk.Constructor(&center, 5)
	assertTrue(t, disk.ContainsPoint(&VECTOR2_ZERO), "disk center")
	assertTrue(t, disk.ContainsPoint(&on), "disk edge")
	assertTrue(t, !disk.ContainsPoint(&Vector2{X: 6, Y: 0}), "outside disk")

	assertTrue(t, circle.IntersectsDisk(&disk), "circle-disk")
	assertNear(t, disk.Area(), math.Pi*25, 1e-9, "area")

	p := Vector2{X: 10, Y: 0}
	closest := disk.ClosestPoint(&p)
	assertNear(t, closest.X, 5, 1e-12, "closest")
}

func TestPolygon(t *testing.T) {
	pts := []Vector2{
		{X: 0, Y: 0},
		{X: 4, Y: 0},
		{X: 4, Y: 3},
		{X: 0, Y: 3},
	}
	var poly Polygon
	poly.Constructor(pts)

	assertNear(t, poly.GetArea(), 12, 1e-12, "area")
	assertNear(t, poly.GetPerimeter(), 14, 1e-12, "perimeter")
	assertTrue(t, poly.IsConvex(), "convex")

	inside := Vector2{X: 2, Y: 1}
	outside := Vector2{X: 5, Y: 1}
	assertTrue(t, poly.ContainsPoint(&inside), "inside")
	assertTrue(t, !poly.ContainsPoint(&outside), "outside")

	c := poly.GetCentroid()
	assertNear(t, c.X, 2, 1e-9, "centroid x")
	assertNear(t, c.Y, 1.5, 1e-9, "centroid y")

	var disk Disk
	disk.Constructor(&inside, 0.5)
	assertTrue(t, poly.IntersectsDisk(&disk), "disk")
}

func TestPolygonConcave(t *testing.T) {
	// C 形
	pts := []Vector2{
		{X: 0, Y: 0},
		{X: 3, Y: 0},
		{X: 3, Y: 1},
		{X: 1, Y: 1},
		{X: 1, Y: 2},
		{X: 3, Y: 2},
		{X: 3, Y: 3},
		{X: 0, Y: 3},
	}
	var poly Polygon
	poly.Constructor(pts)
	assertTrue(t, !poly.IsConvex(), "concave")
	assertTrue(t, poly.ContainsPoint(&Vector2{X: 0.5, Y: 1.5}), "pocket wall")
	assertTrue(t, !poly.ContainsPoint(&Vector2{X: 2, Y: 1.5}), "indent empty")
}

func TestPolyline(t *testing.T) {
	pts := []Vector2{
		{X: 0, Y: 0},
		{X: 3, Y: 0},
		{X: 3, Y: 4},
	}
	var line Polyline
	line.Constructor(pts)
	assertNear(t, line.GetLength(), 7, 1e-12, "length")

	mid := line.At(0.5)
	// 总长 7，一半在 (3,0.5) 附近：前 3 单位到 (3,0)，再 0.5 向上
	assertNear(t, mid.X, 3, 1e-12, "mid x")
	assertNear(t, mid.Y, 0.5, 1e-12, "mid y")

	p := Vector2{X: 5, Y: 0}
	assertNear(t, line.DistanceToPoint(&p), 2, 1e-12, "dist")

	line.Close()
	assertTrue(t, line.IsClosed(), "closed")
	poly := line.ToPolygon()
	assertTrue(t, poly.Count() >= 3, "to polygon")
}
