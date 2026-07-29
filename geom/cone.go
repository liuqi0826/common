package geom

import "math"

// Cone 圆锥：底面中心在 Center，主轴沿 Y 向上，Height 为高，Radius 为底面半径，顶点在 Center+(0,Height/2,0)。
type Cone struct {
	Center Vector4
	Radius float64
	Height float64
}

func (this *Cone) Constructor(radius, height float64) {
	this.Center.Constructor()
	this.Radius = radius
	this.Height = height
}

func (this *Cone) Set(center *Vector4, radius, height float64) *Cone {
	this.Center = center.Clone()
	this.Radius = radius
	this.Height = height
	return this
}

func (this *Cone) Clone() Cone {
	return Cone{Center: this.Center.Clone(), Radius: this.Radius, Height: this.Height}
}

func (this *Cone) CopyFrom(c *Cone) *Cone {
	this.Center = c.Center.Clone()
	this.Radius = c.Radius
	this.Height = c.Height
	return this
}

func (this *Cone) Equals(c *Cone) bool {
	return this.Center.Equals(&c.Center) && FloatEqual(this.Radius, c.Radius) && FloatEqual(this.Height, c.Height)
}

func (this *Cone) GetApex() Vector4 {
	return Vector4{X: this.Center.X, Y: this.Center.Y + this.Height*0.5, Z: this.Center.Z, W: 1}
}

func (this *Cone) GetBaseCenter() Vector4 {
	return Vector4{X: this.Center.X, Y: this.Center.Y - this.Height*0.5, Z: this.Center.Z, W: 1}
}

// radiusAtY 高度 y 处的截面半径（世界 Y）。
func (this *Cone) radiusAtY(y float64) float64 {
	apexY := this.Center.Y + this.Height*0.5
	if this.Height < Epsilon {
		return this.Radius
	}
	t := (apexY - y) / this.Height
	return this.Radius * Clamp(t, 0, 1)
}

func (this *Cone) ContainsPoint(point *Vector4) bool {
	half := this.Height * 0.5
	if point.Y < this.Center.Y-half-Epsilon || point.Y > this.Center.Y+half+Epsilon {
		return false
	}
	dx := point.X - this.Center.X
	dz := point.Z - this.Center.Z
	r := this.radiusAtY(point.Y)
	return dx*dx+dz*dz <= r*r+Epsilon
}

func (this *Cone) DistanceToPoint(point *Vector4) float64 {
	if this.ContainsPoint(point) {
		dx := point.X - this.Center.X
		dz := point.Z - this.Center.Z
		radial := math.Sqrt(dx*dx + dz*dz)
		r := this.radiusAtY(point.Y)
		toSide := r - radial
		apexY := this.Center.Y + this.Height*0.5
		baseY := this.Center.Y - this.Height*0.5
		toApex := apexY - point.Y
		toBase := point.Y - baseY
		return -Min(toSide, Min(toApex, toBase))
	}
	closest := this.ClosestPoint(point)
	return Vector4Distance(&closest, point)
}

func (this *Cone) ClosestPoint(point *Vector4) Vector4 {
	apex := this.GetApex()
	base := this.GetBaseCenter()
	half := this.Height * 0.5

	// 投影到轴线
	y := Clamp(point.Y, this.Center.Y-half, this.Center.Y+half)
	dx := point.X - this.Center.X
	dz := point.Z - this.Center.Z
	radial := math.Sqrt(dx*dx + dz*dz)
	r := this.radiusAtY(y)

	if this.ContainsPoint(point) {
		toSide := r - radial
		toApex := apex.Y - point.Y
		toBase := point.Y - base.Y
		if toApex <= toSide && toApex <= toBase {
			return apex
		}
		if toBase <= toSide {
			if radial < Epsilon {
				return Vector4{X: base.X + this.Radius, Y: base.Y, Z: base.Z, W: 1}
			}
			s := this.Radius / radial
			return Vector4{X: this.Center.X + dx*s, Y: base.Y, Z: this.Center.Z + dz*s, W: 1}
		}
		if radial < Epsilon {
			return Vector4{X: this.Center.X + r, Y: point.Y, Z: this.Center.Z, W: 1}
		}
		s := r / radial
		return Vector4{X: this.Center.X + dx*s, Y: point.Y, Z: this.Center.Z + dz*s, W: 1}
	}

	// 外侧：与母线/底面的最近点（简化：夹到当前高度圆盘）
	if y <= this.Center.Y-half {
		if radial <= this.Radius {
			return Vector4{X: point.X, Y: base.Y, Z: point.Z, W: 1}
		}
		s := this.Radius / radial
		return Vector4{X: this.Center.X + dx*s, Y: base.Y, Z: this.Center.Z + dz*s, W: 1}
	}
	if y >= this.Center.Y+half {
		return apex
	}
	if radial < Epsilon {
		return Vector4{X: this.Center.X + r, Y: y, Z: this.Center.Z, W: 1}
	}
	s := r / radial
	return Vector4{X: this.Center.X + dx*s, Y: y, Z: this.Center.Z + dz*s, W: 1}
}

func (this *Cone) IntersectsSphere(sphere *Sphere) bool {
	return this.DistanceToPoint(&sphere.Center) <= sphere.Radius+Epsilon
}

func (this *Cone) GetBoundingBox() Box {
	half := this.Height * 0.5
	r := this.Radius
	min := Vector4{X: this.Center.X - r, Y: this.Center.Y - half, Z: this.Center.Z - r, W: 1}
	max := Vector4{X: this.Center.X + r, Y: this.Center.Y + half, Z: this.Center.Z + r, W: 1}
	var box Box
	box.Constructor(&min, &max)
	return box
}

func (this *Cone) GetBoundingSphere() Sphere {
	half := this.Height * 0.5
	radius := math.Sqrt(this.Radius*this.Radius + half*half)
	return Sphere{Center: this.Center.Clone(), Radius: radius}
}

func (this *Cone) Translate(offset *Vector4) *Cone {
	this.Center.Add(offset)
	return this
}

func (this *Cone) GetVolume() float64 {
	return math.Pi * this.Radius * this.Radius * this.Height / 3.0
}

func (this *Cone) GetLateralArea() float64 {
	slant := math.Sqrt(this.Radius*this.Radius + this.Height*this.Height)
	return math.Pi * this.Radius * slant
}
