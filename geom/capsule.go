package geom

// Capsule 胶囊体：中心在 Center，主轴默认沿 Y，Height 为总高度（含两端半球），Radius 为半径。
type Capsule struct {
	Center Vector4
	Radius float64
	Height float64
}

func (this *Capsule) Constructor(radius, height float64) {
	this.Center.Constructor()
	this.Radius = radius
	this.Height = height
}

func (this *Capsule) Set(center *Vector4, radius, height float64) *Capsule {
	this.Center = center.Clone()
	this.Radius = radius
	this.Height = height
	return this
}

func (this *Capsule) Clone() Capsule {
	return Capsule{Center: this.Center.Clone(), Radius: this.Radius, Height: this.Height}
}

func (this *Capsule) CopyFrom(c *Capsule) *Capsule {
	this.Center = c.Center.Clone()
	this.Radius = c.Radius
	this.Height = c.Height
	return this
}

func (this *Capsule) Equals(c *Capsule) bool {
	return this.Center.Equals(&c.Center) && FloatEqual(this.Radius, c.Radius) && FloatEqual(this.Height, c.Height)
}

func (this *Capsule) cylinderHeight() float64 {
	h := this.Height - 2*this.Radius
	if h < 0 {
		return 0
	}
	return h
}

func (this *Capsule) GetSegmentStart() Vector4 {
	half := this.cylinderHeight() * 0.5
	return Vector4{X: this.Center.X, Y: this.Center.Y - half, Z: this.Center.Z, W: 1}
}

func (this *Capsule) GetSegmentEnd() Vector4 {
	half := this.cylinderHeight() * 0.5
	return Vector4{X: this.Center.X, Y: this.Center.Y + half, Z: this.Center.Z, W: 1}
}

func (this *Capsule) GetCenter() Vector4 {
	return this.Center.Clone()
}

func (this *Capsule) closestPointOnSegment(point *Vector4) Vector4 {
	a := this.GetSegmentStart()
	b := this.GetSegmentEnd()
	ab := Vector4{X: b.X - a.X, Y: b.Y - a.Y, Z: b.Z - a.Z, W: 1}
	ap := Vector4{X: point.X - a.X, Y: point.Y - a.Y, Z: point.Z - a.Z, W: 1}
	denom := ab.LengthSquared()
	if denom == 0 {
		return a
	}
	t := Clamp(ap.DotProduct(&ab)/denom, 0.0, 1.0)
	return Vector4{X: a.X + ab.X*t, Y: a.Y + ab.Y*t, Z: a.Z + ab.Z*t, W: 1}
}

func (this *Capsule) ContainsPoint(point *Vector4) bool {
	closest := this.closestPointOnSegment(point)
	return Vector4DistanceSquared(&closest, point) <= this.Radius*this.Radius
}

func (this *Capsule) DistanceToPoint(point *Vector4) float64 {
	closest := this.closestPointOnSegment(point)
	return Vector4Distance(&closest, point) - this.Radius
}

func (this *Capsule) IntersectsSphere(sphere *Sphere) bool {
	closest := this.closestPointOnSegment(&sphere.Center)
	r := this.Radius + sphere.Radius
	return Vector4DistanceSquared(&closest, &sphere.Center) <= r*r
}

func (this *Capsule) IntersectsCapsule(other *Capsule) bool {
	a0 := this.GetSegmentStart()
	a1 := this.GetSegmentEnd()
	b0 := other.GetSegmentStart()
	b1 := other.GetSegmentEnd()
	d2 := segmentSegmentDistanceSquared(&a0, &a1, &b0, &b1)
	r := this.Radius + other.Radius
	return d2 <= r*r
}

func (this *Capsule) Translate(offset *Vector4) *Capsule {
	this.Center.Add(offset)
	return this
}

func (this *Capsule) GetBoundingBox() Box {
	start := this.GetSegmentStart()
	end := this.GetSegmentEnd()
	r := this.Radius
	min := Vector4{
		X: Min(start.X, end.X) - r,
		Y: Min(start.Y, end.Y) - r,
		Z: Min(start.Z, end.Z) - r,
		W: 1,
	}
	max := Vector4{
		X: Max(start.X, end.X) + r,
		Y: Max(start.Y, end.Y) + r,
		Z: Max(start.Z, end.Z) + r,
		W: 1,
	}
	var box Box
	box.Constructor(&min, &max)
	return box
}

func (this *Capsule) GetBoundingSphere() Sphere {
	return Sphere{Center: this.Center.Clone(), Radius: this.Height * 0.5}
}

func segmentSegmentDistanceSquared(p1, q1, p2, q2 *Vector4) float64 {
	d1 := Vector4{X: q1.X - p1.X, Y: q1.Y - p1.Y, Z: q1.Z - p1.Z, W: 1}
	d2 := Vector4{X: q2.X - p2.X, Y: q2.Y - p2.Y, Z: q2.Z - p2.Z, W: 1}
	r := Vector4{X: p1.X - p2.X, Y: p1.Y - p2.Y, Z: p1.Z - p2.Z, W: 1}
	a := d1.LengthSquared()
	e := d2.LengthSquared()
	f := d2.DotProduct(&r)

	var s, t float64
	if a <= Epsilon && e <= Epsilon {
		return r.LengthSquared()
	}
	if a <= Epsilon {
		s = 0
		t = Clamp(f/e, 0, 1)
	} else {
		c := d1.DotProduct(&r)
		if e <= Epsilon {
			t = 0
			s = Clamp(-c/a, 0, 1)
		} else {
			b := d1.DotProduct(&d2)
			denom := a*e - b*b
			if denom != 0 {
				s = Clamp((b*f-c*e)/denom, 0, 1)
			} else {
				s = 0
			}
			t = (b*s + f) / e
			if t < 0 {
				t = 0
				s = Clamp(-c/a, 0, 1)
			} else if t > 1 {
				t = 1
				s = Clamp((b-c)/a, 0, 1)
			}
		}
	}
	c1 := Vector4{X: p1.X + d1.X*s, Y: p1.Y + d1.Y*s, Z: p1.Z + d1.Z*s, W: 1}
	c2 := Vector4{X: p2.X + d2.X*t, Y: p2.Y + d2.Y*t, Z: p2.Z + d2.Z*t, W: 1}
	diff := Vector4{X: c1.X - c2.X, Y: c1.Y - c2.Y, Z: c1.Z - c2.Z, W: 1}
	return diff.LengthSquared()
}
