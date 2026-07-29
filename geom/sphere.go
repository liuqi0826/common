package geom

import "math"

type Sphere struct {
	Center Vector4
	Radius float64
}

func (this *Sphere) Constructor(center *Vector4, radius float64) {
	this.Center = center.Clone()
	this.Radius = radius
}

func (this *Sphere) Set(center *Vector4, radius float64) *Sphere {
	this.Center = center.Clone()
	this.Radius = radius
	return this
}

func (this *Sphere) Clone() Sphere {
	return Sphere{Center: this.Center.Clone(), Radius: this.Radius}
}

func (this *Sphere) CopyFrom(sphere *Sphere) *Sphere {
	this.Center = sphere.Center.Clone()
	this.Radius = sphere.Radius
	return this
}

func (this *Sphere) Equals(sphere *Sphere) bool {
	return this.Center.Equals(&sphere.Center) && FloatEqual(this.Radius, sphere.Radius)
}

func (this *Sphere) IsEmpty() bool {
	return this.Radius < 0
}

func (this *Sphere) MakeEmpty() *Sphere {
	this.Center.Zero()
	this.Radius = -1
	return this
}

func (this *Sphere) ContainsPoint(point *Vector4) bool {
	return Vector4DistanceSquared(&this.Center, point) <= this.Radius*this.Radius
}

func (this *Sphere) DistanceToPoint(point *Vector4) float64 {
	return Vector4Distance(&this.Center, point) - this.Radius
}

func (this *Sphere) IntersectsSphere(sphere *Sphere) bool {
	r := this.Radius + sphere.Radius
	return Vector4DistanceSquared(&this.Center, &sphere.Center) <= r*r
}

func (this *Sphere) IntersectsBox(box *Box) bool {
	return box.IntersectsSphere(this)
}

func (this *Sphere) ClampPoint(point *Vector4) Vector4 {
	delta := point.Clone()
	delta.Subtract(&this.Center)
	lenSq := delta.LengthSquared()
	if lenSq > this.Radius*this.Radius && lenSq > 0 {
		delta.Normalize()
		delta.Multiply(this.Radius)
	}
	delta.Add(&this.Center)
	return delta
}

func (this *Sphere) ExpandByPoint(point *Vector4) *Sphere {
	if this.IsEmpty() {
		this.Center = point.Clone()
		this.Radius = 0
		return this
	}
	dist := Vector4Distance(&this.Center, point)
	if dist > this.Radius {
		this.Radius = dist
	}
	return this
}

func (this *Sphere) Translate(offset *Vector4) *Sphere {
	this.Center.Add(offset)
	return this
}

func (this *Sphere) ApplyMatrix4(mtx *Matrix4x4) *Sphere {
	this.Center = *mtx.TransformVector(&this.Center)
	scale := mtx.GetScale()
	maxScale := Max(Max(math.Abs(scale.X), math.Abs(scale.Y)), math.Abs(scale.Z))
	this.Radius *= maxScale
	return this
}

func (this *Sphere) SetFromPoints(points []*Vector4) *Sphere {
	this.MakeEmpty()
	if len(points) == 0 {
		return this
	}
	box := Box{}
	box.SetFromPoints(points)
	this.Center = box.GetCenter().Clone()
	this.Radius = 0
	for _, p := range points {
		d := Vector4DistanceSquared(&this.Center, p)
		if d > this.Radius {
			this.Radius = d
		}
	}
	this.Radius = math.Sqrt(this.Radius)
	return this
}

func (this *Sphere) SetFromBox(box *Box) *Sphere {
	this.Center = box.GetCenter().Clone()
	this.Radius = box.GetRadius()
	return this
}

func (this *Sphere) GetBoundingBox() Box {
	r := Vector4{X: this.Radius, Y: this.Radius, Z: this.Radius, W: 1}
	var box Box
	box.SetFromCenterAndSize(&this.Center, &Vector4{X: r.X * 2, Y: r.Y * 2, Z: r.Z * 2, W: 1})
	return box
}
