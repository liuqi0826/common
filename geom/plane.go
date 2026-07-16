package geom

import "math"

func CreatePlaneFromPoints(p0 *Vector4, p1 *Vector4, p2 *Vector4) *Plane {
	v1 := p1.Clone()
	v1.Subtract(p0)
	v2 := p2.Clone()
	v2.Subtract(p0)
	normal := v1.CrossProduct(&v2)
	normal.Normalize()
	point := p0.Clone()
	return &Plane{
		Point:  &point,
		Normal: normal,
	}
}

func CreatePlaneFromNormalAndConstant(normal *Vector4, constant float64) *Plane {
	n := normal.Clone()
	n.Normalize()
	point := Vector4{X: n.X * -constant, Y: n.Y * -constant, Z: n.Z * -constant, W: 1}
	return &Plane{Point: &point, Normal: &n}
}

type Plane struct {
	Point  *Vector4 // 平面上的一个点
	Normal *Vector4 // 平面法向量（已归一化）
}

func (this *Plane) Plane(point *Vector4, normal *Vector4) {
	p := point.Clone()
	n := normal.Clone()
	this.Point = &p
	this.Normal = &n
	this.Normal.Normalize()
}

func (this *Plane) FromPoints(p0 *Vector4, p1 *Vector4, p2 *Vector4) {
	v1 := p1.Clone()
	v1.Subtract(p0)
	v2 := p2.Clone()
	v2.Subtract(p0)
	normal := v1.CrossProduct(&v2)
	normal.Normalize()
	point := p0.Clone()
	this.Point = &point
	this.Normal = normal
}

func (this *Plane) Set(point *Vector4, normal *Vector4) *Plane {
	this.Plane(point, normal)
	return this
}

func (this *Plane) SetComponents(a, b, c, d float64) *Plane {
	normal := Vector4{X: a, Y: b, Z: c, W: 1}
	len := normal.Length()
	if len > 0 {
		normal.Normalize()
		d /= len
	}
	point := Vector4{X: -normal.X * d, Y: -normal.Y * d, Z: -normal.Z * d, W: 1}
	this.Point = &point
	this.Normal = &normal
	return this
}

func (this *Plane) Constant() float64 {
	return -this.Normal.DotProduct(this.Point)
}

func (this *Plane) Normalize() *Plane {
	this.Normal.Normalize()
	return this
}

func (this *Plane) DistanceToPoint(point *Vector4) float64 {
	p := point.Clone()
	p.Subtract(this.Point)
	return this.Normal.DotProduct(&p)
}

func (this *Plane) ClassifyPoint(v *Vector4) string {
	d := this.DistanceToPoint(v)
	if d > Epsilon {
		return FRONT
	} else if d < -Epsilon {
		return BACK
	}
	return INTERSECT
}

func (this *Plane) IsPointOnPlane(point *Vector4) bool {
	return math.Abs(this.DistanceToPoint(point)) < Epsilon
}

func (this *Plane) ProjectPoint(point *Vector4) Vector4 {
	d := this.DistanceToPoint(point)
	return Vector4{
		X: point.X - this.Normal.X*d,
		Y: point.Y - this.Normal.Y*d,
		Z: point.Z - this.Normal.Z*d,
		W: 1,
	}
}

func (this *Plane) ReflectPoint(point *Vector4) Vector4 {
	d := this.DistanceToPoint(point)
	return Vector4{
		X: point.X - 2*this.Normal.X*d,
		Y: point.Y - 2*this.Normal.Y*d,
		Z: point.Z - 2*this.Normal.Z*d,
		W: 1,
	}
}

func (this *Plane) CoplanarPoint() Vector4 {
	return this.Point.Clone()
}

func (this *Plane) IntersectRay(ray *Ray) *Vector4 {
	denominator := ray.Direction.DotProduct(this.Normal)
	if math.Abs(denominator) < 1e-10 {
		if math.Abs(this.DistanceToPoint(ray.Origin)) < 1e-10 {
			return &Vector4{X: ray.Origin.X, Y: ray.Origin.Y, Z: ray.Origin.Z, W: ray.Origin.W}
		}
		return nil
	}
	t := this.DistanceToPoint(ray.Origin) / -denominator
	if t < 0 {
		return nil
	}
	return ray.PointAt(t)
}

func (this *Plane) IntersectPlane(other *Plane) (origin *Vector4, direction *Vector4) {
	dir := this.Normal.CrossProduct(other.Normal)
	det := dir.LengthSquared()
	if det < Epsilon {
		return nil, nil
	}
	d1 := this.Constant()
	d2 := other.Constant()
	c1 := -d1
	c2 := -d2
	n2CrossDir := other.Normal.CrossProduct(dir)
	dirCrossN1 := dir.CrossProduct(this.Normal)
	o := Vector4{
		X: (n2CrossDir.X*c1 + dirCrossN1.X*c2) / det,
		Y: (n2CrossDir.Y*c1 + dirCrossN1.Y*c2) / det,
		Z: (n2CrossDir.Z*c1 + dirCrossN1.Z*c2) / det,
		W: 1,
	}
	dir.Normalize()
	return &o, dir
}

func (this *Plane) ApplyMatrix4(mtx *Matrix4x4) *Plane {
	point := mtx.TransformVector(this.Point)
	normal := mtx.TransformLinearVector(this.Normal)
	normal.Normalize()
	this.Point = point
	this.Normal = normal
	return this
}

func (this *Plane) Equals(other *Plane) bool {
	return this.Point.Equals(other.Point) && this.Normal.Equals(other.Normal)
}

func (this *Plane) Clone() Plane {
	point := this.Point.Clone()
	normal := this.Normal.Clone()
	return Plane{
		Point:  &point,
		Normal: &normal,
	}
}
