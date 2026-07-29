package geom

import "math"

//  4----5
// /|   /|
//0----1 |
//| 7--|-6
//3----2

type Box struct {
	Min Vector4
	Max Vector4
}

func (this *Box) Constructor(min, max *Vector4) {
	this.Min = min.Clone()
	this.Max = max.Clone()
}

func (this *Box) MakeEmpty() *Box {
	this.Min.Set(math.Inf(1), math.Inf(1), math.Inf(1), 1)
	this.Max.Set(math.Inf(-1), math.Inf(-1), math.Inf(-1), 1)
	return this
}

func (this *Box) IsEmpty() bool {
	return this.Max.X < this.Min.X || this.Max.Y < this.Min.Y || this.Max.Z < this.Min.Z
}

func (this *Box) SetFromCenterAndSize(center *Vector4, size *Vector4) *Box {
	half := Vector4{X: size.X * 0.5, Y: size.Y * 0.5, Z: size.Z * 0.5, W: 1}
	this.Min.Set(center.X-half.X, center.Y-half.Y, center.Z-half.Z, 1)
	this.Max.Set(center.X+half.X, center.Y+half.Y, center.Z+half.Z, 1)
	return this
}

func (this *Box) SetFromPoints(points []*Vector4) *Box {
	this.MakeEmpty()
	for _, p := range points {
		this.ExpandByPoint(p)
	}
	return this
}

func (this *Box) Clone() Box {
	return Box{Min: this.Min.Clone(), Max: this.Max.Clone()}
}

func (this *Box) CopyFrom(box *Box) *Box {
	this.Min = box.Min.Clone()
	this.Max = box.Max.Clone()
	return this
}

func (this *Box) Equals(box *Box) bool {
	return this.Min.Equals(&box.Min) && this.Max.Equals(&box.Max)
}

func (this *Box) GetCenter() *Vector4 {
	return &Vector4{
		X: (this.Min.X + this.Max.X) * 0.5,
		Y: (this.Min.Y + this.Max.Y) * 0.5,
		Z: (this.Min.Z + this.Max.Z) * 0.5,
		W: 1.0,
	}
}

func (this *Box) GetSize() Vector4 {
	return Vector4{
		X: this.Max.X - this.Min.X,
		Y: this.Max.Y - this.Min.Y,
		Z: this.Max.Z - this.Min.Z,
		W: 1.0,
	}
}

func (this *Box) GetExtent() Vector4 {
	size := this.GetSize()
	return Vector4{X: size.X * 0.5, Y: size.Y * 0.5, Z: size.Z * 0.5, W: 1.0}
}

func (this *Box) GetRadius() float64 {
	return Vector4Distance(&this.Max, &this.Min) * 0.5
}

func (this *Box) GetVertex() [8]*Vector4 {
	var list [8]*Vector4
	list[0] = &Vector4{X: this.Min.X, Y: this.Max.Y, Z: this.Min.Z, W: 1}
	list[1] = &Vector4{X: this.Max.X, Y: this.Max.Y, Z: this.Min.Z, W: 1}
	list[2] = &Vector4{X: this.Max.X, Y: this.Min.Y, Z: this.Min.Z, W: 1}
	list[3] = &Vector4{X: this.Min.X, Y: this.Min.Y, Z: this.Min.Z, W: 1}
	list[4] = &Vector4{X: this.Min.X, Y: this.Max.Y, Z: this.Max.Z, W: 1}
	list[5] = &Vector4{X: this.Max.X, Y: this.Max.Y, Z: this.Max.Z, W: 1}
	list[6] = &Vector4{X: this.Max.X, Y: this.Min.Y, Z: this.Max.Z, W: 1}
	list[7] = &Vector4{X: this.Min.X, Y: this.Min.Y, Z: this.Max.Z, W: 1}
	return list
}

func (this *Box) ContainsPoint(point *Vector4) bool {
	return point.X >= this.Min.X && point.X <= this.Max.X &&
		point.Y >= this.Min.Y && point.Y <= this.Max.Y &&
		point.Z >= this.Min.Z && point.Z <= this.Max.Z
}

func (this *Box) ContainsBox(box *Box) bool {
	return this.Min.X <= box.Min.X && box.Max.X <= this.Max.X &&
		this.Min.Y <= box.Min.Y && box.Max.Y <= this.Max.Y &&
		this.Min.Z <= box.Min.Z && box.Max.Z <= this.Max.Z
}

func (this *Box) IntersectsBox(box *Box) bool {
	return !(box.Max.X < this.Min.X || box.Min.X > this.Max.X ||
		box.Max.Y < this.Min.Y || box.Min.Y > this.Max.Y ||
		box.Max.Z < this.Min.Z || box.Min.Z > this.Max.Z)
}

func (this *Box) IntersectsSphere(sphere *Sphere) bool {
	closest := this.ClampPoint(&sphere.Center)
	return Vector4DistanceSquared(&closest, &sphere.Center) <= sphere.Radius*sphere.Radius
}

func (this *Box) ExpandByPoint(point *Vector4) *Box {
	this.Min.Min(point)
	this.Max.Max(point)
	return this
}

func (this *Box) ExpandByBox(box *Box) *Box {
	this.ExpandByPoint(&box.Min)
	this.ExpandByPoint(&box.Max)
	return this
}

func (this *Box) ExpandByScalar(scalar float64) *Box {
	this.Min.X -= scalar
	this.Min.Y -= scalar
	this.Min.Z -= scalar
	this.Max.X += scalar
	this.Max.Y += scalar
	this.Max.Z += scalar
	return this
}

func (this *Box) Union(box *Box) Box {
	result := this.Clone()
	result.ExpandByBox(box)
	return result
}

func (this *Box) Intersection(box *Box) Box {
	return Box{
		Min: Vector4{
			X: Max(this.Min.X, box.Min.X),
			Y: Max(this.Min.Y, box.Min.Y),
			Z: Max(this.Min.Z, box.Min.Z),
			W: 1,
		},
		Max: Vector4{
			X: Min(this.Max.X, box.Max.X),
			Y: Min(this.Max.Y, box.Max.Y),
			Z: Min(this.Max.Z, box.Max.Z),
			W: 1,
		},
	}
}

func (this *Box) ClampPoint(point *Vector4) Vector4 {
	return Vector4{
		X: Clamp(point.X, this.Min.X, this.Max.X),
		Y: Clamp(point.Y, this.Min.Y, this.Max.Y),
		Z: Clamp(point.Z, this.Min.Z, this.Max.Z),
		W: 1,
	}
}

func (this *Box) DistanceToPoint(point *Vector4) float64 {
	clamped := this.ClampPoint(point)
	return Vector4Distance(&clamped, point)
}

func (this *Box) Translate(offset *Vector4) *Box {
	this.Min.Add(offset)
	this.Max.Add(offset)
	return this
}

func (this *Box) ApplyMatrix4(mtx *Matrix4x4) *Box {
	points := this.GetVertex()
	this.MakeEmpty()
	for _, p := range points {
		tp := mtx.TransformVector(p)
		this.ExpandByPoint(tp)
	}
	return this
}

func (this *Box) GetBoundingSphere() Sphere {
	center := this.GetCenter()
	return Sphere{Center: center.Clone(), Radius: this.GetRadius()}
}
