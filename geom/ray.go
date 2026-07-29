package geom

import (
	"math"
)

type Ray struct {
	Origin    *Vector4
	Direction *Vector4
}

func (this *Ray) Constructor(origin *Vector4, direction *Vector4) {
	var o = origin.Clone()
	var d = direction.Clone()
	this.Origin = &o
	this.Direction = &d
}
func (this *Ray) ClosestPoint(point *Vector4) *Vector4 {
	v := Vector4{
		X: point.X - this.Origin.X,
		Y: point.Y - this.Origin.Y,
		Z: point.Z - this.Origin.Z,
		W: 1,
	}
	denom := this.Direction.LengthSquared()
	if denom < Epsilon {
		p := this.Origin.Clone()
		return &p
	}
	t := v.DotProduct(this.Direction) / denom
	if t < 0 {
		t = 0
	}
	p := Vector4{
		X: this.Origin.X + this.Direction.X*t,
		Y: this.Origin.Y + this.Direction.Y*t,
		Z: this.Origin.Z + this.Direction.Z*t,
		W: 1,
	}
	return &p
}
func (this *Ray) IntersectPlane(plane *Plane) bool {
	var n Vector4 = *plane.Normal
	var p Vector4 = *plane.Point
	var t float64 = (n.DotProduct(&p) - n.DotProduct(this.Origin)) / n.DotProduct(this.Direction)
	if t >= 0.0 {
		return true
	}
	return false
}
func (this *Ray) IntersectPlaneHitPoint(plane *Plane) *Vector4 {
	// 计算射线方向与平面法向量的点积
	var denominator = this.Direction.DotProduct(plane.Normal)
	// 如果点积接近0，说明射线与平面平行
	if math.Abs(denominator) < 1e-10 {
		// 检查射线起点是否在平面上
		if math.Abs(plane.DistanceToPoint(this.Origin)) < 1e-10 {
			return &Vector4{X: this.Origin.X, Y: this.Origin.Y, Z: this.Origin.Z, W: this.Origin.W}
		}
		return nil
	}
	// 计算参数t
	var t = plane.DistanceToPoint(this.Origin) / -denominator
	// 如果t为负，说明交点在射线起点后方
	if t < 0 {
		return nil
	}
	// 计算交点
	var intersectionPoint = this.PointAt(t)
	return intersectionPoint

	// var n Vector4 = *plane.Normal
	// var p Vector4 = *plane.Point
	// var t float64 = (n.DotProduct(&p) - n.DotProduct(this.Origin)) / n.DotProduct(this.Direction)
	// if t >= 0.0 {
	// 	var point Vector4 = this.Direction.Clone()
	// 	point.Scale(t)
	// 	point.Add(this.Origin)
	// 	return &point
	// }
	// return nil
}
func (this *Ray) IntersectSphere(sphere *Sphere) bool {
	var e Vector4 = Vector4{X: sphere.Center.X - this.Origin.X, Y: sphere.Center.Y - this.Origin.Y, Z: sphere.Center.Z - this.Origin.Z}
	var elen float64 = e.Length()
	var a float64 = this.Direction.DotProduct(&e)
	var f float64 = math.Sqrt(sphere.Radius*sphere.Radius - elen*elen + a*a)
	if f >= 0 {
		return true
	}
	return false
}
func (this *Ray) IntersectSphereWithHitPoint(sphere *Sphere) *Vector4 {
	var e Vector4 = Vector4{X: sphere.Center.X - this.Origin.X, Y: sphere.Center.Y - this.Origin.Y, Z: sphere.Center.Z - this.Origin.Z}
	var elen float64 = e.Length()
	var a float64 = this.Direction.DotProduct(&e)
	var f float64 = math.Sqrt(sphere.Radius*sphere.Radius - elen*elen + a*a)
	if f >= 0 {
		var t float64 = a - f
		var point Vector4 = this.Direction.Clone()
		point.Scale(t)
		point.Add(this.Origin)
		return &point
	}
	return nil
}
func (this *Ray) IntersectTriangle(triangle *Triangle) bool {
	var e1 Vector4 = triangle.Vector[1].Clone()
	var e2 Vector4 = triangle.Vector[2].Clone()
	e1.Subtract(triangle.Vector[0])
	e2.Subtract(triangle.Vector[0])
	var p *Vector4 = this.Direction.CrossProduct(&e2)
	var det float64 = e1.DotProduct(p)
	var t Vector4
	if det > 0 {
		t = this.Origin.Clone()
		t.Subtract(triangle.Vector[0])
	} else {
		t = triangle.Vector[0].Clone()
		t.Subtract(this.Origin)
		det = -det
	}
	if det < 1e-10 {
		return false
	}
	var tu float64 = t.DotProduct(p)
	if tu < 0 || tu > det {
		return false
	}
	q := *t.CrossProduct(&e1)
	tv := this.Direction.DotProduct(&q)
	if tv < 0 || tv+tu > det {
		return false
	}
	return true
}
func (this *Ray) IntersectTriangleWithHitPoint(triangle *Triangle) *Vector4 {
	var e1 Vector4 = triangle.Vector[1].Clone()
	var e2 Vector4 = triangle.Vector[2].Clone()
	e1.Subtract(triangle.Vector[0])
	e2.Subtract(triangle.Vector[0])
	var p *Vector4 = this.Direction.CrossProduct(&e2)
	var det float64 = e1.DotProduct(p)
	var t Vector4
	if det > 0 {
		t = this.Origin.Clone()
		t.Subtract(triangle.Vector[0])
	} else {
		t = triangle.Vector[0].Clone()
		t.Subtract(this.Origin)
		det = -det
	}
	if det < 1e-10 {
		return nil
	}
	var tu float64 = t.DotProduct(p)
	if tu < 0 || tu > det {
		return nil
	}
	q := *t.CrossProduct(&e1)
	tv := this.Direction.DotProduct(&q)
	if tv < 0 || tv+tu > det {
		return nil
	}
	rt := e2.DotProduct(&q)
	invDet := 1 / det
	rt = rt * invDet
	point := this.Direction.Clone()
	point.Multiply(rt)
	point.Add(this.Origin)
	return &point
}
// rayAABBInterval 返回射线与 AABB 的进入/离开参数（相对 Origin+t*Direction）。
// 不相交时 ok=false。
func (this *Ray) rayAABBInterval(aabb *Box) (tEnter, tExit float64, ok bool) {
	tEnter = 0.0
	tExit = math.Inf(1)
	ox, oy, oz := this.Origin.X, this.Origin.Y, this.Origin.Z
	dx, dy, dz := this.Direction.X, this.Direction.Y, this.Direction.Z

	update := func(o, d, minV, maxV float64) bool {
		if math.Abs(d) < Epsilon {
			return o >= minV-Epsilon && o <= maxV+Epsilon
		}
		inv := 1.0 / d
		t1 := (minV - o) * inv
		t2 := (maxV - o) * inv
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tEnter {
			tEnter = t1
		}
		if t2 < tExit {
			tExit = t2
		}
		return tEnter <= tExit+Epsilon
	}

	if !update(ox, dx, aabb.Min.X, aabb.Max.X) {
		return 0, 0, false
	}
	if !update(oy, dy, aabb.Min.Y, aabb.Max.Y) {
		return 0, 0, false
	}
	if !update(oz, dz, aabb.Min.Z, aabb.Max.Z) {
		return 0, 0, false
	}
	if tExit < -Epsilon {
		return 0, 0, false
	}
	if tEnter < 0 {
		tEnter = 0
	}
	return tEnter, tExit, tEnter <= tExit+Epsilon
}

func (this *Ray) IntersectAABB(aabb *Box) bool {
	_, _, ok := this.rayAABBInterval(aabb)
	return ok
}

func (this *Ray) IntersectAABBWithHitPoint(aabb *Box) *Vector4 {
	tEnter, _, ok := this.rayAABBInterval(aabb)
	if !ok {
		return nil
	}
	return this.PointAt(tEnter)
}

// PointAt 获取射线上距离起点指定距离的点
func (this Ray) PointAt(t float64) *Vector4 {
	d := this.Direction.Clone()
	d.Multiply(t)
	o := this.Origin.Clone()
	o.Add(&d)
	return &o
}

func (this *Ray) Set(origin *Vector4, direction *Vector4) *Ray {
	this.Constructor(origin, direction)
	return this
}

func (this *Ray) Clone() Ray {
	o := this.Origin.Clone()
	d := this.Direction.Clone()
	return Ray{Origin: &o, Direction: &d}
}

func (this *Ray) Equals(other *Ray) bool {
	return this.Origin.Equals(other.Origin) && this.Direction.Equals(other.Direction)
}

func (this *Ray) At(t float64) *Vector4 {
	return this.PointAt(t)
}

func (this *Ray) Recast(t float64) *Ray {
	p := this.PointAt(t)
	this.Origin = p
	return this
}

func (this *Ray) LookAt(target *Vector4) *Ray {
	dir := target.Clone()
	dir.Subtract(this.Origin)
	dir.Normalize()
	this.Direction = &dir
	return this
}

func (this *Ray) DistanceToPoint(point *Vector4) float64 {
	closest := this.ClosestPoint(point)
	return Vector4Distance(closest, point)
}

func (this *Ray) DistanceSquaredToPoint(point *Vector4) float64 {
	closest := this.ClosestPoint(point)
	return Vector4DistanceSquared(closest, point)
}

func (this *Ray) ApplyMatrix4(mtx *Matrix4x4) *Ray {
	this.Origin = mtx.TransformVector(this.Origin)
	this.Direction = mtx.TransformLinearVector(this.Direction)
	this.Direction.Normalize()
	return this
}

func (this *Ray) IntersectBox(box *Box) bool {
	return this.IntersectAABB(box)
}

func (this *Ray) IntersectBoxWithHitPoint(box *Box) *Vector4 {
	return this.IntersectAABBWithHitPoint(box)
}
