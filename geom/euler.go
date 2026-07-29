package geom

import (
	"math"
)

// Euler 欧拉角，X/Y/Z 单位为度，Order 为内禀旋转顺序。
type Euler struct {
	X     float64
	Y     float64
	Z     float64
	Order string
}

func (this *Euler) Constructor() {
	this.X = 0
	this.Y = 0
	this.Z = 0
	this.Order = EulerOrderXYZ
}

func (this *Euler) Set(x, y, z float64, order string) *Euler {
	this.X = x
	this.Y = y
	this.Z = z
	if order == "" {
		order = EulerOrderXYZ
	}
	this.Order = order
	return this
}

func (this *Euler) SetFrom(e *Euler) *Euler {
	this.X = e.X
	this.Y = e.Y
	this.Z = e.Z
	this.Order = e.Order
	return this
}

func (this *Euler) CopyFrom(e *Euler) *Euler {
	return this.SetFrom(e)
}

func (this *Euler) Clone() Euler {
	return Euler{X: this.X, Y: this.Y, Z: this.Z, Order: this.order()}
}

func (this *Euler) Equals(e *Euler) bool {
	return FloatEqual(this.X, e.X) && FloatEqual(this.Y, e.Y) && FloatEqual(this.Z, e.Z) && this.order() == e.order()
}

func (this *Euler) order() string {
	if this.Order == "" {
		return EulerOrderXYZ
	}
	return this.Order
}

func (this *Euler) Reorder(newOrder string) *Euler {
	m := this.ToMatrix4x4()
	this.Order = newOrder
	this.FromMatrix4x4(&m)
	return this
}

func (this *Euler) ToQuaternion() Quaternion {
	var q Quaternion
	q.FromEuler(this)
	return q
}

func (this *Euler) FromQuaternion(q *Quaternion) *Euler {
	m := q.ToMatrix4x4()
	return this.FromMatrix4x4(&m)
}

func (this *Euler) ToMatrix4x4() Matrix4x4 {
	x := DegToRad(this.X)
	y := DegToRad(this.Y)
	z := DegToRad(this.Z)
	a, b := math.Cos(x), math.Sin(x)
	c, d := math.Cos(y), math.Sin(y)
	e, f := math.Cos(z), math.Sin(z)

	var m Matrix4x4
	m.Identity()
	order := this.order()

	switch order {
	case EulerOrderYXZ:
		ce, cf, de, df := c*e, c*f, d*e, d*f
		m.Raw[0] = ce + df*b
		m.Raw[4] = de*b - cf
		m.Raw[8] = a * d
		m.Raw[1] = a * f
		m.Raw[5] = a * e
		m.Raw[9] = -b
		m.Raw[2] = cf*b - de
		m.Raw[6] = df + ce*b
		m.Raw[10] = a * c
	case EulerOrderZXY:
		ce, cf, de, df := c*e, c*f, d*e, d*f
		m.Raw[0] = ce - df*b
		m.Raw[4] = -a * f
		m.Raw[8] = de + cf*b
		m.Raw[1] = cf + de*b
		m.Raw[5] = a * e
		m.Raw[9] = df - ce*b
		m.Raw[2] = -a * d
		m.Raw[6] = b
		m.Raw[10] = a * c
	case EulerOrderZYX:
		ae, af, be, bf := a*e, a*f, b*e, b*f
		m.Raw[0] = c * e
		m.Raw[4] = be*d - af
		m.Raw[8] = ae*d + bf
		m.Raw[1] = c * f
		m.Raw[5] = bf*d + ae
		m.Raw[9] = af*d - be
		m.Raw[2] = -d
		m.Raw[6] = b * c
		m.Raw[10] = a * c
	case EulerOrderYZX:
		ac, ad, bc, bd := a*c, a*d, b*c, b*d
		m.Raw[0] = c * e
		m.Raw[4] = bd - ac*f
		m.Raw[8] = bc*f + ad
		m.Raw[1] = f
		m.Raw[5] = a * e
		m.Raw[9] = -b * e
		m.Raw[2] = -d * e
		m.Raw[6] = ad*f + bc
		m.Raw[10] = ac - bd*f
	case EulerOrderXZY:
		ac, ad, bc, bd := a*c, a*d, b*c, b*d
		m.Raw[0] = c * e
		m.Raw[4] = -f
		m.Raw[8] = d * e
		m.Raw[1] = ac*f + bd
		m.Raw[5] = a * e
		m.Raw[9] = ad*f - bc
		m.Raw[2] = bc*f - ad
		m.Raw[6] = b * e
		m.Raw[10] = bd*f + ac
	default: // XYZ
		ae, af, be, bf := a*e, a*f, b*e, b*f
		m.Raw[0] = c * e
		m.Raw[4] = -c * f
		m.Raw[8] = d
		m.Raw[1] = af + be*d
		m.Raw[5] = ae - bf*d
		m.Raw[9] = -b * c
		m.Raw[2] = bf - ae*d
		m.Raw[6] = be + af*d
		m.Raw[10] = a * c
	}
	return m
}

func (this *Euler) FromMatrix4x4(mtx *Matrix4x4) *Euler {
	// 与 ToMatrix4x4 / TransformVector 列主序约定一致
	m11, m12, m13 := mtx.Raw[0], mtx.Raw[4], mtx.Raw[8]
	m21, m22, m23 := mtx.Raw[1], mtx.Raw[5], mtx.Raw[9]
	m31, m32, m33 := mtx.Raw[2], mtx.Raw[6], mtx.Raw[10]

	order := this.order()
	switch order {
	case EulerOrderYXZ:
		this.X = math.Asin(-Clamp(m23, -1, 1))
		if math.Abs(m23) < 0.9999999 {
			this.Y = math.Atan2(m13, m33)
			this.Z = math.Atan2(m21, m22)
		} else {
			this.Y = math.Atan2(-m31, m11)
			this.Z = 0
		}
	case EulerOrderZXY:
		this.X = math.Asin(Clamp(m32, -1, 1))
		if math.Abs(m32) < 0.9999999 {
			this.Y = math.Atan2(-m31, m33)
			this.Z = math.Atan2(-m12, m22)
		} else {
			this.Y = 0
			this.Z = math.Atan2(m21, m11)
		}
	case EulerOrderZYX:
		this.Y = math.Asin(-Clamp(m31, -1, 1))
		if math.Abs(m31) < 0.9999999 {
			this.X = math.Atan2(m32, m33)
			this.Z = math.Atan2(m21, m11)
		} else {
			this.X = 0
			this.Z = math.Atan2(-m12, m22)
		}
	case EulerOrderYZX:
		this.Z = math.Asin(Clamp(m21, -1, 1))
		if math.Abs(m21) < 0.9999999 {
			this.X = math.Atan2(-m23, m22)
			this.Y = math.Atan2(-m31, m11)
		} else {
			this.X = 0
			this.Y = math.Atan2(m13, m33)
		}
	case EulerOrderXZY:
		this.Z = math.Asin(-Clamp(m12, -1, 1))
		if math.Abs(m12) < 0.9999999 {
			this.X = math.Atan2(m32, m22)
			this.Y = math.Atan2(m13, m11)
		} else {
			this.X = math.Atan2(-m23, m33)
			this.Y = 0
		}
	default: // XYZ
		this.Y = math.Asin(Clamp(m13, -1, 1))
		if math.Abs(m13) < 0.9999999 {
			this.X = math.Atan2(-m23, m33)
			this.Z = math.Atan2(-m12, m11)
		} else {
			this.X = math.Atan2(m32, m22)
			this.Z = 0
		}
	}
	this.X *= RADIANS_TO_DEGREES
	this.Y *= RADIANS_TO_DEGREES
	this.Z *= RADIANS_TO_DEGREES
	this.Order = order
	return this
}

// FromEuler 按 Euler.Order 从欧拉角构造四元数（经矩阵，保证与 ToMatrix4x4 一致）。
func (this *Quaternion) FromEuler(e *Euler) {
	m := e.ToMatrix4x4()
	this.FromMatrix4x4(&m)
}
