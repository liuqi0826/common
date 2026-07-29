package geom

import "math"

type Triangle struct {
	Vector [3]*Vector4
}

func (this *Triangle) Constructor(v0, v1, v2 *Vector4) {
	this.Vector = [3]*Vector4{}
	if v0 != nil {
		vct := v0.Clone()
		this.Vector[0] = &vct
	} else {
		this.Vector[0] = &Vector4{W: 1.0}
	}
	if v1 != nil {
		vct := v1.Clone()
		this.Vector[1] = &vct
	} else {
		this.Vector[1] = &Vector4{W: 1.0}
	}
	if v2 != nil {
		vct := v2.Clone()
		this.Vector[2] = &vct
	} else {
		this.Vector[2] = &Vector4{W: 1.0}
	}
}

func (this *Triangle) Clone() Triangle {
	var t Triangle
	t.Constructor(this.Vector[0], this.Vector[1], this.Vector[2])
	return t
}

func (this *Triangle) Equals(other *Triangle) bool {
	return this.Vector[0].Equals(other.Vector[0]) &&
		this.Vector[1].Equals(other.Vector[1]) &&
		this.Vector[2].Equals(other.Vector[2])
}

func (this *Triangle) GetNormal() *Vector4 {
	e1 := this.Vector[1].Clone()
	e2 := this.Vector[2].Clone()
	e1.Subtract(this.Vector[0])
	e2.Subtract(this.Vector[0])
	normal := e1.CrossProduct(&e2)
	normal.Normalize()
	return normal
}

func (this *Triangle) GetArea() float64 {
	e1 := this.Vector[1].Clone()
	e2 := this.Vector[2].Clone()
	e1.Subtract(this.Vector[0])
	e2.Subtract(this.Vector[0])
	cross := e1.CrossProduct(&e2)
	return cross.Length() * 0.5
}

func (this *Triangle) GetCentroid() Vector4 {
	return Vector4{
		X: (this.Vector[0].X + this.Vector[1].X + this.Vector[2].X) / 3.0,
		Y: (this.Vector[0].Y + this.Vector[1].Y + this.Vector[2].Y) / 3.0,
		Z: (this.Vector[0].Z + this.Vector[1].Z + this.Vector[2].Z) / 3.0,
		W: 1.0,
	}
}

func (this *Triangle) GetPlane() Plane {
	normal := this.GetNormal()
	point := this.Vector[0].Clone()
	return Plane{Point: &point, Normal: normal}
}

func (this *Triangle) GetEdge(i int) (Vector4, Vector4) {
	a := this.Vector[i%3].Clone()
	b := this.Vector[(i+1)%3].Clone()
	return a, b
}

func (this *Triangle) GetBarycentricCoordinates(point *Vector4) (u, v, w float64) {
	v0 := Vector4{
		X: this.Vector[2].X - this.Vector[0].X,
		Y: this.Vector[2].Y - this.Vector[0].Y,
		Z: this.Vector[2].Z - this.Vector[0].Z,
		W: 1,
	}
	v1 := Vector4{
		X: this.Vector[1].X - this.Vector[0].X,
		Y: this.Vector[1].Y - this.Vector[0].Y,
		Z: this.Vector[1].Z - this.Vector[0].Z,
		W: 1,
	}
	v2 := Vector4{
		X: point.X - this.Vector[0].X,
		Y: point.Y - this.Vector[0].Y,
		Z: point.Z - this.Vector[0].Z,
		W: 1,
	}
	dot00 := v0.DotProduct(&v0)
	dot01 := v0.DotProduct(&v1)
	dot02 := v0.DotProduct(&v2)
	dot11 := v1.DotProduct(&v1)
	dot12 := v1.DotProduct(&v2)
	invDenom := 1 / (dot00*dot11 - dot01*dot01)
	u = (dot11*dot02 - dot01*dot12) * invDenom
	v = (dot00*dot12 - dot01*dot02) * invDenom
	w = 1 - u - v
	return
}

func (this *Triangle) PointInTriangle(point *Vector4) bool {
	u, v, w := this.GetBarycentricCoordinates(point)
	return u >= 0 && v >= 0 && w >= 0 && !math.IsNaN(u)
}

func (this *Triangle) ContainsPoint(point *Vector4) bool {
	return this.PointInTriangle(point)
}

func (this *Triangle) ClosestPoint(point *Vector4) Vector4 {
	u, v, w := this.GetBarycentricCoordinates(point)
	u = Clamp(u, 0, 1)
	v = Clamp(v, 0, 1)
	w = Clamp(w, 0, 1)
	sum := u + v + w
	if sum == 0 {
		return this.GetCentroid()
	}
	u /= sum
	v /= sum
	w /= sum
	return Vector4{
		X: this.Vector[0].X*w + this.Vector[1].X*v + this.Vector[2].X*u,
		Y: this.Vector[0].Y*w + this.Vector[1].Y*v + this.Vector[2].Y*u,
		Z: this.Vector[0].Z*w + this.Vector[1].Z*v + this.Vector[2].Z*u,
		W: 1,
	}
}
