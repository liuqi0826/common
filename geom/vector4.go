package geom

import (
	"math"
)

var VECTOR4_ZERO = Vector4{X: 0.0, Y: 0.0, Z: 0.0, W: 1.0}
var VECTOR4_ONE = Vector4{X: 1.0, Y: 1.0, Z: 1.0, W: 1.0}
var VECTOR4_X_AXIS = Vector4{X: 1.0, Y: 0.0, Z: 0.0, W: 1.0}
var VECTOR4_Y_AXIS = Vector4{X: 0.0, Y: 1.0, Z: 0.0, W: 1.0}
var VECTOR4_Z_AXIS = Vector4{X: 0.0, Y: 0.0, Z: 1.0, W: 1.0}

func Vector4AngleBetween(a *Vector4, b *Vector4) float64 {
	la := a.Length()
	lb := b.Length()
	if la == 0 || lb == 0 {
		return 0
	}
	dot := Clamp(a.DotProduct(b)/(la*lb), -1.0, 1.0)
	return math.Acos(dot)
}

func Vector4Distance(a *Vector4, b *Vector4) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	dz := a.Z - b.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func Vector4DistanceSquared(a *Vector4, b *Vector4) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	dz := a.Z - b.Z
	return dx*dx + dy*dy + dz*dz
}

func Vector4DistanceQuick(a *Vector4, b *Vector4) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	dz := a.Z - b.Z
	return Sqrt(dx*dx + dy*dy + dz*dz)
}

func Vector4Equals(a *Vector4, b *Vector4) bool {
	return FloatEqual(a.X, b.X) && FloatEqual(a.Y, b.Y) && FloatEqual(a.Z, b.Z) && FloatEqual(a.W, b.W)
}

func Vector4Lerp(a *Vector4, b *Vector4, t float64) Vector4 {
	return Vector4{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: a.Z + (b.Z-a.Z)*t,
		W: a.W + (b.W-a.W)*t,
	}
}

type Vector4 struct {
	X float64
	Y float64
	Z float64
	W float64
}

func (this *Vector4) Constructor() {
	this.X = 0.0
	this.Y = 0.0
	this.Z = 0.0
	this.W = 1.0
}

func (this *Vector4) Set(x float64, y float64, z float64, w float64) *Vector4 {
	this.X = x
	this.Y = y
	this.Z = z
	this.W = w
	return this
}

func (this *Vector4) SetXYZ(x float64, y float64, z float64) *Vector4 {
	this.X = x
	this.Y = y
	this.Z = z
	return this
}

func (this *Vector4) SetFrom(v *Vector4) *Vector4 {
	this.X = v.X
	this.Y = v.Y
	this.Z = v.Z
	this.W = v.W
	return this
}

func (this *Vector4) Zero() *Vector4 {
	this.X = 0.0
	this.Y = 0.0
	this.Z = 0.0
	this.W = 1.0
	return this
}

func (this *Vector4) CopyFrom(v *Vector4) *Vector4 {
	return this.SetFrom(v)
}

func (this *Vector4) Clone() Vector4 {
	return Vector4{X: this.X, Y: this.Y, Z: this.Z, W: this.W}
}

func (this *Vector4) Equals(v *Vector4) bool {
	return Vector4Equals(this, v)
}

func (this *Vector4) Length() float64 {
	return math.Sqrt(this.LengthSquared())
}

func (this *Vector4) LengthSquared() float64 {
	return this.X*this.X + this.Y*this.Y + this.Z*this.Z
}

func (this *Vector4) Length4() float64 {
	return math.Sqrt(this.X*this.X + this.Y*this.Y + this.Z*this.Z + this.W*this.W)
}

func (this *Vector4) Add(v *Vector4) *Vector4 {
	vector4AddFn(this, v, this)
	return this
}

func (this *Vector4) Subtract(v *Vector4) *Vector4 {
	vector4SubFn(this, v, this)
	return this
}

func (this *Vector4) Multiply(value float64) *Vector4 {
	vector4ScaleFn(this, value, this)
	return this
}

func (this *Vector4) Scale(v float64) *Vector4 {
	return this.Multiply(v)
}

func (this *Vector4) MultiplyComponents(v *Vector4) *Vector4 {
	this.X *= v.X
	this.Y *= v.Y
	this.Z *= v.Z
	return this
}

func (this *Vector4) Div(value float64) *Vector4 {
	n := 1 / value
	this.X *= n
	this.Y *= n
	this.Z *= n
	return this
}

func (this *Vector4) Normalize() *Vector4 {
	magSQ := this.LengthSquared()
	if magSQ > 0.0 {
		oneOverMag := 1.0 / math.Sqrt(magSQ)
		this.X *= oneOverMag
		this.Y *= oneOverMag
		this.Z *= oneOverMag
	}
	return this
}

func (this *Vector4) Normalized() Vector4 {
	v := this.Clone()
	v.Normalize()
	return v
}

func (this *Vector4) CrossProduct(v *Vector4) *Vector4 {
	return &Vector4{
		X: this.Y*v.Z - this.Z*v.Y,
		Y: this.Z*v.X - this.X*v.Z,
		Z: this.X*v.Y - this.Y*v.X,
		W: 1.0,
	}
}

func (this *Vector4) DotProduct(v *Vector4) float64 {
	return this.X*v.X + this.Y*v.Y + this.Z*v.Z
}

func (this *Vector4) Project() *Vector4 {
	if this.W != 0 {
		oneOverW := 1.0 / this.W
		this.X *= oneOverW
		this.Y *= oneOverW
		this.Z *= oneOverW
		this.W = 1.0
	}
	return this
}

func (this *Vector4) Negate() *Vector4 {
	this.X = -this.X
	this.Y = -this.Y
	this.Z = -this.Z
	return this
}

func (this *Vector4) Negated() Vector4 {
	return Vector4{X: -this.X, Y: -this.Y, Z: -this.Z, W: this.W}
}

func (this *Vector4) Lerp(v *Vector4, t float64) *Vector4 {
	this.X += (v.X - this.X) * t
	this.Y += (v.Y - this.Y) * t
	this.Z += (v.Z - this.Z) * t
	this.W += (v.W - this.W) * t
	return this
}

func (this *Vector4) ProjectOn(v *Vector4) Vector4 {
	denom := v.LengthSquared()
	if denom == 0 {
		return Vector4{W: 1.0}
	}
	s := this.DotProduct(v) / denom
	return Vector4{X: v.X * s, Y: v.Y * s, Z: v.Z * s, W: 1.0}
}

func (this *Vector4) RejectFrom(v *Vector4) Vector4 {
	p := this.ProjectOn(v)
	return Vector4{X: this.X - p.X, Y: this.Y - p.Y, Z: this.Z - p.Z, W: 1.0}
}

func (this *Vector4) Reflect(normal *Vector4) Vector4 {
	d := 2.0 * this.DotProduct(normal)
	return Vector4{
		X: this.X - normal.X*d,
		Y: this.Y - normal.Y*d,
		Z: this.Z - normal.Z*d,
		W: 1.0,
	}
}

func (this *Vector4) AngleTo(v *Vector4) float64 {
	return Vector4AngleBetween(this, v)
}

func (this *Vector4) DistanceTo(v *Vector4) float64 {
	return Vector4Distance(this, v)
}

func (this *Vector4) DistanceToSquared(v *Vector4) float64 {
	return Vector4DistanceSquared(this, v)
}

func (this *Vector4) Min(v *Vector4) *Vector4 {
	this.X = Min(this.X, v.X)
	this.Y = Min(this.Y, v.Y)
	this.Z = Min(this.Z, v.Z)
	return this
}

func (this *Vector4) Max(v *Vector4) *Vector4 {
	this.X = Max(this.X, v.X)
	this.Y = Max(this.Y, v.Y)
	this.Z = Max(this.Z, v.Z)
	return this
}

func (this *Vector4) Clamp(min *Vector4, max *Vector4) *Vector4 {
	this.X = Clamp(this.X, min.X, max.X)
	this.Y = Clamp(this.Y, min.Y, max.Y)
	this.Z = Clamp(this.Z, min.Z, max.Z)
	return this
}

func (this *Vector4) ClampLength(maxLength float64) *Vector4 {
	lenSq := this.LengthSquared()
	if lenSq > maxLength*maxLength && lenSq > 0 {
		this.Normalize()
		this.Multiply(maxLength)
	}
	return this
}

func (this *Vector4) Abs() *Vector4 {
	this.X = math.Abs(this.X)
	this.Y = math.Abs(this.Y)
	this.Z = math.Abs(this.Z)
	return this
}

func (this *Vector4) Floor() *Vector4 {
	this.X = math.Floor(this.X)
	this.Y = math.Floor(this.Y)
	this.Z = math.Floor(this.Z)
	return this
}

func (this *Vector4) Ceil() *Vector4 {
	this.X = math.Ceil(this.X)
	this.Y = math.Ceil(this.Y)
	this.Z = math.Ceil(this.Z)
	return this
}

func (this *Vector4) Round() *Vector4 {
	this.X = math.Round(this.X)
	this.Y = math.Round(this.Y)
	this.Z = math.Round(this.Z)
	return this
}

func (this *Vector4) IsZero() bool {
	return FloatEqual(this.X, 0) && FloatEqual(this.Y, 0) && FloatEqual(this.Z, 0)
}
