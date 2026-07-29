package geom

import "math"

// Cylinder 圆柱体：中心在 Center，主轴沿 Y，Height 为总高，Radius 为半径。
type Cylinder struct {
	Center Vector4
	Radius float64
	Height float64
}

func (this *Cylinder) Constructor(radius, height float64) {
	this.Center.Constructor()
	this.Radius = radius
	this.Height = height
}

func (this *Cylinder) Set(center *Vector4, radius, height float64) *Cylinder {
	this.Center = center.Clone()
	this.Radius = radius
	this.Height = height
	return this
}

func (this *Cylinder) Clone() Cylinder {
	return Cylinder{Center: this.Center.Clone(), Radius: this.Radius, Height: this.Height}
}

func (this *Cylinder) CopyFrom(c *Cylinder) *Cylinder {
	this.Center = c.Center.Clone()
	this.Radius = c.Radius
	this.Height = c.Height
	return this
}

func (this *Cylinder) Equals(c *Cylinder) bool {
	return this.Center.Equals(&c.Center) && FloatEqual(this.Radius, c.Radius) && FloatEqual(this.Height, c.Height)
}

func (this *Cylinder) GetTop() Vector4 {
	return Vector4{X: this.Center.X, Y: this.Center.Y + this.Height*0.5, Z: this.Center.Z, W: 1}
}

func (this *Cylinder) GetBottom() Vector4 {
	return Vector4{X: this.Center.X, Y: this.Center.Y - this.Height*0.5, Z: this.Center.Z, W: 1}
}

func (this *Cylinder) ContainsPoint(point *Vector4) bool {
	dx := point.X - this.Center.X
	dz := point.Z - this.Center.Z
	if dx*dx+dz*dz > this.Radius*this.Radius+Epsilon {
		return false
	}
	half := this.Height * 0.5
	return point.Y >= this.Center.Y-half-Epsilon && point.Y <= this.Center.Y+half+Epsilon
}

func (this *Cylinder) DistanceToPoint(point *Vector4) float64 {
	dx := point.X - this.Center.X
	dz := point.Z - this.Center.Z
	radial := math.Sqrt(dx*dx+dz*dz) - this.Radius
	half := this.Height * 0.5
	dy := 0.0
	if point.Y > this.Center.Y+half {
		dy = point.Y - (this.Center.Y + half)
	} else if point.Y < this.Center.Y-half {
		dy = (this.Center.Y - half) - point.Y
	}
	if radial < 0 && dy == 0 {
		return Max(radial, -Min(point.Y-(this.Center.Y-half), (this.Center.Y+half)-point.Y))
	}
	if radial < 0 {
		return dy
	}
	if dy == 0 {
		return radial
	}
	return math.Sqrt(radial*radial + dy*dy)
}

func (this *Cylinder) ClosestPoint(point *Vector4) Vector4 {
	dx := point.X - this.Center.X
	dz := point.Z - this.Center.Z
	radial := math.Sqrt(dx*dx + dz*dz)
	half := this.Height * 0.5
	y := Clamp(point.Y, this.Center.Y-half, this.Center.Y+half)
	if radial < Epsilon {
		return Vector4{X: this.Center.X + this.Radius, Y: y, Z: this.Center.Z, W: 1}
	}
	scale := this.Radius / radial
	if this.ContainsPoint(point) {
		// 内部：投影到侧面或端面最近点
		toSide := this.Radius - radial
		toTop := (this.Center.Y + half) - point.Y
		toBottom := point.Y - (this.Center.Y - half)
		if toSide <= toTop && toSide <= toBottom {
			return Vector4{X: this.Center.X + dx*scale, Y: point.Y, Z: this.Center.Z + dz*scale, W: 1}
		}
		if toTop < toBottom {
			return Vector4{X: point.X, Y: this.Center.Y + half, Z: point.Z, W: 1}
		}
		return Vector4{X: point.X, Y: this.Center.Y - half, Z: point.Z, W: 1}
	}
	rx := this.Center.X + dx*Min(1, scale)
	rz := this.Center.Z + dz*Min(1, scale)
	if radial > this.Radius {
		rx = this.Center.X + dx*scale
		rz = this.Center.Z + dz*scale
	}
	return Vector4{X: rx, Y: y, Z: rz, W: 1}
}

func (this *Cylinder) IntersectsSphere(sphere *Sphere) bool {
	return this.DistanceToPoint(&sphere.Center) <= sphere.Radius+Epsilon
}

func (this *Cylinder) IntersectsBox(box *Box) bool {
	bb := this.GetBoundingBox()
	if !bb.IntersectsBox(box) {
		return false
	}
	verts := box.GetVertex()
	for _, v := range verts {
		if this.ContainsPoint(v) {
			return true
		}
	}
	if box.ContainsPoint(&this.Center) {
		return true
	}
	closest := box.ClampPoint(&this.Center)
	return this.DistanceToPoint(&closest) <= Epsilon
}

func (this *Cylinder) GetBoundingBox() Box {
	r := this.Radius
	half := this.Height * 0.5
	min := Vector4{X: this.Center.X - r, Y: this.Center.Y - half, Z: this.Center.Z - r, W: 1}
	max := Vector4{X: this.Center.X + r, Y: this.Center.Y + half, Z: this.Center.Z + r, W: 1}
	var box Box
	box.Constructor(&min, &max)
	return box
}

func (this *Cylinder) GetBoundingSphere() Sphere {
	half := this.Height * 0.5
	return Sphere{
		Center: this.Center.Clone(),
		Radius: math.Sqrt(this.Radius*this.Radius + half*half),
	}
}

func (this *Cylinder) Translate(offset *Vector4) *Cylinder {
	this.Center.Add(offset)
	return this
}

func (this *Cylinder) GetVolume() float64 {
	return math.Pi * this.Radius * this.Radius * this.Height
}

func (this *Cylinder) GetLateralArea() float64 {
	return 2 * math.Pi * this.Radius * this.Height
}
