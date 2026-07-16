package geom

import "math"

// HitInfo 三维射线/碰撞相交结果。
type HitInfo struct {
	Hit      bool
	Point    Vector4
	Normal   Vector4
	Distance float64
	T        float64 // 射线参数：Point ≈ Origin + Direction * T
}

func Miss() HitInfo {
	return HitInfo{Hit: false}
}

func HitAt(point, normal *Vector4, distance, t float64) HitInfo {
	n := VECTOR4_Z_AXIS
	if normal != nil {
		n = normal.Clone()
	}
	return HitInfo{
		Hit:      true,
		Point:    point.Clone(),
		Normal:   n,
		Distance: distance,
		T:        t,
	}
}

func (this *HitInfo) IsHit() bool {
	return this.Hit
}

func (this *HitInfo) Clone() HitInfo {
	return HitInfo{
		Hit:      this.Hit,
		Point:    this.Point.Clone(),
		Normal:   this.Normal.Clone(),
		Distance: this.Distance,
		T:        this.T,
	}
}

// HitInfo2D 二维相交结果。
type HitInfo2D struct {
	Hit      bool
	Point    Vector2
	Normal   Vector2
	Distance float64
	T        float64
}

func Miss2D() HitInfo2D {
	return HitInfo2D{Hit: false}
}

func HitAt2D(point, normal *Vector2, distance, t float64) HitInfo2D {
	n := VECTOR2_X_AXIS
	if normal != nil {
		n = normal.Clone()
	}
	return HitInfo2D{
		Hit:      true,
		Point:    point.Clone(),
		Normal:   n,
		Distance: distance,
		T:        t,
	}
}

func (this *HitInfo2D) IsHit() bool {
	return this.Hit
}

// ClosestHit 在多次检测中取 T 最小的命中。
func ClosestHit(hits ...HitInfo) HitInfo {
	best := Miss()
	for _, h := range hits {
		if !h.Hit {
			continue
		}
		if !best.Hit || h.T < best.T {
			best = h
		}
	}
	return best
}

func ClosestHit2D(hits ...HitInfo2D) HitInfo2D {
	best := Miss2D()
	for _, h := range hits {
		if !h.Hit {
			continue
		}
		if !best.Hit || h.T < best.T {
			best = h
		}
	}
	return best
}

// ---- Ray → HitInfo ----

func (this *Ray) RaycastPlane(plane *Plane) HitInfo {
	p := this.IntersectPlaneHitPoint(plane)
	if p == nil {
		return Miss()
	}
	t := rayParam(this, p)
	n := plane.Normal.Clone()
	if n.DotProduct(this.Direction) > 0 {
		n.Negate()
	}
	return HitAt(p, &n, Vector4Distance(this.Origin, p), t)
}

func (this *Ray) RaycastSphere(sphere *Sphere) HitInfo {
	p := this.IntersectSphereWithHitPoint(sphere)
	if p == nil {
		return Miss()
	}
	t := rayParam(this, p)
	n := Vector4{X: p.X - sphere.Center.X, Y: p.Y - sphere.Center.Y, Z: p.Z - sphere.Center.Z, W: 1}
	n.Normalize()
	return HitAt(p, &n, Vector4Distance(this.Origin, p), t)
}

func (this *Ray) RaycastTriangle(triangle *Triangle) HitInfo {
	p := this.IntersectTriangleWithHitPoint(triangle)
	if p == nil {
		return Miss()
	}
	t := rayParam(this, p)
	n := triangle.GetNormal()
	if n.DotProduct(this.Direction) > 0 {
		n.Negate()
	}
	return HitAt(p, n, Vector4Distance(this.Origin, p), t)
}

func (this *Ray) RaycastBox(box *Box) HitInfo {
	p := this.IntersectBoxWithHitPoint(box)
	if p == nil {
		return Miss()
	}
	t := rayParam(this, p)
	n := boxHitNormal(box, p)
	return HitAt(p, &n, Vector4Distance(this.Origin, p), t)
}

func (this *Ray) RaycastAABB(box *Box) HitInfo {
	return this.RaycastBox(box)
}

func rayParam(ray *Ray, point *Vector4) float64 {
	d := ray.Direction.LengthSquared()
	if d < Epsilon {
		return 0
	}
	v := Vector4{X: point.X - ray.Origin.X, Y: point.Y - ray.Origin.Y, Z: point.Z - ray.Origin.Z, W: 1}
	return v.DotProduct(ray.Direction) / d
}

func boxHitNormal(box *Box, point *Vector4) Vector4 {
	// 取距离表面最近的轴作为法线
	dxMin := math.Abs(point.X - box.Min.X)
	dxMax := math.Abs(point.X - box.Max.X)
	dyMin := math.Abs(point.Y - box.Min.Y)
	dyMax := math.Abs(point.Y - box.Max.Y)
	dzMin := math.Abs(point.Z - box.Min.Z)
	dzMax := math.Abs(point.Z - box.Max.Z)
	m := dxMin
	n := Vector4{X: -1, Y: 0, Z: 0, W: 1}
	if dxMax < m {
		m = dxMax
		n = Vector4{X: 1, Y: 0, Z: 0, W: 1}
	}
	if dyMin < m {
		m = dyMin
		n = Vector4{X: 0, Y: -1, Z: 0, W: 1}
	}
	if dyMax < m {
		m = dyMax
		n = Vector4{X: 0, Y: 1, Z: 0, W: 1}
	}
	if dzMin < m {
		m = dzMin
		n = Vector4{X: 0, Y: 0, Z: -1, W: 1}
	}
	if dzMax < m {
		n = Vector4{X: 0, Y: 0, Z: 1, W: 1}
	}
	return n
}
