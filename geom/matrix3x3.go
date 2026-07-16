package geom

import (
	"fmt"
	"math"
)

type Matrix3x3 struct {
	A  float64
	B  float64
	C  float64
	D  float64
	TX float64
	TY float64
}

func CreateMatrix3x3Identity() Matrix3x3 {
	var m Matrix3x3
	m.Identity()
	return m
}

func CreateMatrix3x3Rotation(theta float64) Matrix3x3 {
	var m Matrix3x3
	m.Identity()
	m.Rotate(theta)
	return m
}

func CreateMatrix3x3Scale(sx float64, sy float64) Matrix3x3 {
	var m Matrix3x3
	m.Identity()
	m.Scale(sx, sy)
	return m
}

func CreateMatrix3x3Translation(dx float64, dy float64) Matrix3x3 {
	var m Matrix3x3
	m.Identity()
	m.Translate(dx, dy)
	return m
}

func (this *Matrix3x3) Matrix3x3() {
	this.Identity()
}

func (this *Matrix3x3) Set(a, b, c, d, tx, ty float64) *Matrix3x3 {
	this.A, this.B, this.C, this.D, this.TX, this.TY = a, b, c, d, tx, ty
	return this
}

func (this *Matrix3x3) Identity() {
	this.A = 1.0
	this.B = 0.0
	this.C = 0.0
	this.D = 1.0
	this.TX = 0.0
	this.TY = 0.0
}

func (this *Matrix3x3) Determinant() float64 {
	return this.A*this.D - this.B*this.C
}

func (this *Matrix3x3) Invert() bool {
	norm := this.Determinant()
	if FloatEqual(norm, 0) {
		return false
	}
	norm = 1.0 / norm
	a1 := this.D * norm
	this.D = this.A * norm
	this.A = a1
	this.B *= -norm
	this.C *= -norm
	tx1 := -this.A*this.TX - this.C*this.TY
	this.TY = -this.B*this.TX - this.D*this.TY
	this.TX = tx1
	return true
}

func (this *Matrix3x3) Rotate(theta float64) {
	cos := math.Cos(theta)
	sin := math.Sin(theta)

	a1 := this.A*cos - this.B*sin
	this.B = this.A*sin + this.B*cos
	this.A = a1

	c1 := this.C*cos - this.D*sin
	this.D = this.C*sin + this.D*cos
	this.C = c1

	tx1 := this.TX*cos - this.TY*sin
	this.TY = this.TX*sin + this.TY*cos
	this.TX = tx1
}

func (this *Matrix3x3) Scale(sx, sy float64) {
	this.A *= sx
	this.B *= sx
	this.C *= sy
	this.D *= sy
	this.TX *= sx
	this.TY *= sy
}

func (this *Matrix3x3) Translate(dx, dy float64) {
	this.TX += dx
	this.TY += dy
}

func (this *Matrix3x3) TransformPoint(point *Vector2) *Vector2 {
	return &Vector2{
		X: point.X*this.A + point.Y*this.C + this.TX,
		Y: point.X*this.B + point.Y*this.D + this.TY,
	}
}

func (this *Matrix3x3) DeltaTransformPoint(point *Vector2) *Vector2 {
	return &Vector2{
		X: point.X*this.A + point.Y*this.C,
		Y: point.X*this.B + point.Y*this.D,
	}
}

func (this *Matrix3x3) Append(lhs *Matrix3x3) {
	a1 := this.A*lhs.A + this.B*lhs.C
	this.B = this.A*lhs.B + this.B*lhs.D
	this.A = a1

	c1 := this.C*lhs.A + this.D*lhs.C
	this.D = this.C*lhs.B + this.D*lhs.D
	this.C = c1

	tx1 := this.TX*lhs.A + this.TY*lhs.C + lhs.TX
	this.TY = this.TX*lhs.B + this.TY*lhs.D + lhs.TY
	this.TX = tx1
}

func (this *Matrix3x3) Prepend(rhs *Matrix3x3) {
	a1 := rhs.A*this.A + rhs.B*this.C
	b1 := rhs.A*this.B + rhs.B*this.D
	c1 := rhs.C*this.A + rhs.D*this.C
	d1 := rhs.C*this.B + rhs.D*this.D
	tx1 := rhs.TX*this.A + rhs.TY*this.C + this.TX
	ty1 := rhs.TX*this.B + rhs.TY*this.D + this.TY
	this.A, this.B, this.C, this.D, this.TX, this.TY = a1, b1, c1, d1, tx1, ty1
}

func (this *Matrix3x3) Multiply(rhs *Matrix3x3) Matrix3x3 {
	m := this.Clone()
	m.Append(rhs)
	return m
}

func (this *Matrix3x3) Equals(other *Matrix3x3) bool {
	return FloatEqual(this.A, other.A) &&
		FloatEqual(this.B, other.B) &&
		FloatEqual(this.C, other.C) &&
		FloatEqual(this.D, other.D) &&
		FloatEqual(this.TX, other.TX) &&
		FloatEqual(this.TY, other.TY)
}

func (this *Matrix3x3) Decompose() (position Vector2, rotation float64, scale Vector2) {
	position = Vector2{X: this.TX, Y: this.TY}
	scale = Vector2{
		X: math.Sqrt(this.A*this.A + this.B*this.B),
		Y: math.Sqrt(this.C*this.C + this.D*this.D),
	}
	rotation = math.Atan2(this.B, this.A)
	return
}

func (this *Matrix3x3) Clone() Matrix3x3 {
	return Matrix3x3{
		A: this.A, B: this.B, C: this.C, D: this.D, TX: this.TX, TY: this.TY,
	}
}

func (this *Matrix3x3) CopyFrom(source *Matrix3x3) {
	if source != nil {
		this.A = source.A
		this.B = source.B
		this.C = source.C
		this.D = source.D
		this.TX = source.TX
		this.TY = source.TY
	}
}

func (this *Matrix3x3) CopyTo(target *Matrix3x3) {
	if target != nil {
		target.CopyFrom(this)
	}
}

func (this *Matrix3x3) ToArray() []float64 {
	return []float64{this.A, this.B, this.C, this.D, this.TX, this.TY}
}

func (this *Matrix3x3) ToBinary() []byte {
	return make([]byte, 0)
}

func (this *Matrix3x3) ToString() string {
	return fmt.Sprintf("Matrix3x3[A:%v,B:%v,C:%v,D:%v,TX:%v,TY:%v]", this.A, this.B, this.C, this.D, this.TX, this.TY)
}
