package geom

import (
	"math"
)

var VECTOR2_ZERO = Vector2{X: 0.0, Y: 0.0}
var VECTOR2_ONE = Vector2{X: 1.0, Y: 1.0}
var VECTOR2_X_AXIS = Vector2{X: 1.0, Y: 0.0}
var VECTOR2_Y_AXIS = Vector2{X: 0.0, Y: 1.0}

func Vector2Distance(a *Vector2, b *Vector2) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}

func Vector2DistanceSquared(a *Vector2, b *Vector2) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

func Vector2AngleBetween(a *Vector2, b *Vector2) float64 {
	la := a.Length()
	lb := b.Length()
	if la == 0 || lb == 0 {
		return 0
	}
	dot := Clamp(a.DotProduct(b)/(la*lb), -1.0, 1.0)
	return math.Acos(dot)
}

func Vector2Lerp(a *Vector2, b *Vector2, t float64) Vector2 {
	return Vector2{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
	}
}

func Vector2Equals(a *Vector2, b *Vector2) bool {
	return FloatEqual(a.X, b.X) && FloatEqual(a.Y, b.Y)
}

type Vector2 struct {
	X float64
	Y float64
}

func (this *Vector2) Constructor() {
	this.X = 0.0
	this.Y = 0.0
}

func (this *Vector2) Set(x float64, y float64) *Vector2 {
	this.X = x
	this.Y = y
	return this
}

func (this *Vector2) SetFrom(v *Vector2) *Vector2 {
	this.X = v.X
	this.Y = v.Y
	return this
}

func (this *Vector2) Zero() *Vector2 {
	this.X = 0.0
	this.Y = 0.0
	return this
}

func (this *Vector2) CopyFrom(v *Vector2) *Vector2 {
	return this.SetFrom(v)
}

func (this *Vector2) Clone() Vector2 {
	return Vector2{X: this.X, Y: this.Y}
}

func (this *Vector2) Equals(v *Vector2) bool {
	return FloatEqual(this.X, v.X) && FloatEqual(this.Y, v.Y)
}

func (this *Vector2) Length() float64 {
	return math.Sqrt(this.LengthSquared())
}

func (this *Vector2) LengthSquared() float64 {
	return this.X*this.X + this.Y*this.Y
}

func (this *Vector2) Normalize() *Vector2 {
	magSQ := this.LengthSquared()
	if magSQ > 0.0 {
		oneOverMag := 1.0 / math.Sqrt(magSQ)
		this.X *= oneOverMag
		this.Y *= oneOverMag
	}
	return this
}

func (this *Vector2) Normalized() Vector2 {
	v := this.Clone()
	v.Normalize()
	return v
}

func (this *Vector2) Add(v *Vector2) *Vector2 {
	this.X += v.X
	this.Y += v.Y
	return this
}

func (this *Vector2) Sub(v *Vector2) *Vector2 {
	this.X -= v.X
	this.Y -= v.Y
	return this
}

func (this *Vector2) Subtract(v *Vector2) *Vector2 {
	return this.Sub(v)
}

func (this *Vector2) Multiply(value float64) *Vector2 {
	this.X *= value
	this.Y *= value
	return this
}

func (this *Vector2) Scale(value float64) *Vector2 {
	return this.Multiply(value)
}

func (this *Vector2) MultiplyComponents(v *Vector2) *Vector2 {
	this.X *= v.X
	this.Y *= v.Y
	return this
}

func (this *Vector2) Div(value float64) *Vector2 {
	n := 1.0 / value
	this.X *= n
	this.Y *= n
	return this
}

func (this *Vector2) Negate() *Vector2 {
	this.X = -this.X
	this.Y = -this.Y
	return this
}

func (this *Vector2) Negated() Vector2 {
	return Vector2{X: -this.X, Y: -this.Y}
}

func (this *Vector2) DotProduct(v *Vector2) float64 {
	return this.X*v.X + this.Y*v.Y
}

// CrossProduct 二维叉积，返回标量（等价于 Z 分量）。
func (this *Vector2) CrossProduct(v *Vector2) float64 {
	return this.X*v.Y - this.Y*v.X
}

func (this *Vector2) Angle() float64 {
	return math.Atan2(this.Y, this.X)
}

func (this *Vector2) SetFromAngle(radians float64) *Vector2 {
	this.X = math.Cos(radians)
	this.Y = math.Sin(radians)
	return this
}

func (this *Vector2) Rotate(radians float64) *Vector2 {
	c := math.Cos(radians)
	s := math.Sin(radians)
	x := this.X*c - this.Y*s
	y := this.X*s + this.Y*c
	this.X = x
	this.Y = y
	return this
}

func (this *Vector2) Perpendicular() Vector2 {
	return Vector2{X: -this.Y, Y: this.X}
}

func (this *Vector2) Lerp(v *Vector2, t float64) *Vector2 {
	this.X += (v.X - this.X) * t
	this.Y += (v.Y - this.Y) * t
	return this
}

func (this *Vector2) ProjectOn(v *Vector2) Vector2 {
	denom := v.LengthSquared()
	if denom == 0 {
		return Vector2{}
	}
	s := this.DotProduct(v) / denom
	return Vector2{X: v.X * s, Y: v.Y * s}
}

func (this *Vector2) Reflect(normal *Vector2) Vector2 {
	d := 2.0 * this.DotProduct(normal)
	return Vector2{X: this.X - normal.X*d, Y: this.Y - normal.Y*d}
}

func (this *Vector2) Min(v *Vector2) *Vector2 {
	this.X = Min(this.X, v.X)
	this.Y = Min(this.Y, v.Y)
	return this
}

func (this *Vector2) Max(v *Vector2) *Vector2 {
	this.X = Max(this.X, v.X)
	this.Y = Max(this.Y, v.Y)
	return this
}

func (this *Vector2) Clamp(min *Vector2, max *Vector2) *Vector2 {
	this.X = Clamp(this.X, min.X, max.X)
	this.Y = Clamp(this.Y, min.Y, max.Y)
	return this
}

func (this *Vector2) Abs() *Vector2 {
	this.X = math.Abs(this.X)
	this.Y = math.Abs(this.Y)
	return this
}

func (this *Vector2) Floor() *Vector2 {
	this.X = math.Floor(this.X)
	this.Y = math.Floor(this.Y)
	return this
}

func (this *Vector2) Ceil() *Vector2 {
	this.X = math.Ceil(this.X)
	this.Y = math.Ceil(this.Y)
	return this
}

func (this *Vector2) Round() *Vector2 {
	this.X = math.Round(this.X)
	this.Y = math.Round(this.Y)
	return this
}
