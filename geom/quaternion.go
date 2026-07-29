package geom

import (
	"fmt"
	"math"
)

var QUATERNION_IDENTITY = Quaternion{X: 0.0, Y: 0.0, Z: 0.0, W: 1.0}

type Quaternion struct {
	X float64
	Y float64
	Z float64
	W float64
}

func (this *Quaternion) Constructor() {
	this.X = 0.0
	this.Y = 0.0
	this.Z = 0.0
	this.W = 1.0
}

func (this *Quaternion) Set(x float64, y float64, z float64, w float64) *Quaternion {
	this.X = x
	this.Y = y
	this.Z = z
	this.W = w
	return this
}

func (this *Quaternion) SetFrom(q *Quaternion) *Quaternion {
	this.X = q.X
	this.Y = q.Y
	this.Z = q.Z
	this.W = q.W
	return this
}

func (this *Quaternion) CopyFrom(q *Quaternion) *Quaternion {
	return this.SetFrom(q)
}

func (this *Quaternion) Identity() *Quaternion {
	this.X = 0.0
	this.Y = 0.0
	this.Z = 0.0
	this.W = 1.0
	return this
}

func (this *Quaternion) Magnitude() float64 {
	return math.Sqrt(this.MagnitudeSquared())
}

func (this *Quaternion) MagnitudeSquared() float64 {
	return this.X*this.X + this.Y*this.Y + this.Z*this.Z + this.W*this.W
}

func (this *Quaternion) Normalize() *Quaternion {
	mag := this.Magnitude()
	if mag > 0 {
		inv := 1.0 / mag
		this.X *= inv
		this.Y *= inv
		this.Z *= inv
		this.W *= inv
	}
	return this
}

func (this *Quaternion) Conjugate() *Quaternion {
	this.X = -this.X
	this.Y = -this.Y
	this.Z = -this.Z
	return this
}

func (this *Quaternion) Conjugated() Quaternion {
	return Quaternion{X: -this.X, Y: -this.Y, Z: -this.Z, W: this.W}
}

func (this *Quaternion) Invert() *Quaternion {
	magSq := this.MagnitudeSquared()
	if magSq > 0 {
		inv := 1.0 / magSq
		this.X = -this.X * inv
		this.Y = -this.Y * inv
		this.Z = -this.Z * inv
		this.W = this.W * inv
	}
	return this
}

func (this *Quaternion) Inverted() Quaternion {
	q := this.Clone()
	q.Invert()
	return q
}

func (this *Quaternion) Append(q *Quaternion) {
	x1, y1, z1, w1 := this.X, this.Y, this.Z, this.W
	x2, y2, z2, w2 := q.X, q.Y, q.Z, q.W
	this.W = w1*w2 - x1*x2 - y1*y2 - z1*z2
	this.X = w1*x2 + x1*w2 + y1*z2 - z1*y2
	this.Y = w1*y2 - x1*z2 + y1*w2 + z1*x2
	this.Z = w1*z2 + x1*y2 - y1*x2 + z1*w2
}

func (this *Quaternion) Prepend(q *Quaternion) {
	x1, y1, z1, w1 := q.X, q.Y, q.Z, q.W
	x2, y2, z2, w2 := this.X, this.Y, this.Z, this.W
	this.W = w1*w2 - x1*x2 - y1*y2 - z1*z2
	this.X = w1*x2 + x1*w2 + y1*z2 - z1*y2
	this.Y = w1*y2 - x1*z2 + y1*w2 + z1*x2
	this.Z = w1*z2 + x1*y2 - y1*x2 + z1*w2
}

func (this *Quaternion) Multiply(q *Quaternion) Quaternion {
	result := this.Clone()
	result.Append(q)
	return result
}

func (this *Quaternion) MultiplyVector(v *Vector4) Quaternion {
	target := Quaternion{}
	vx, vy, vz := v.X, v.Y, v.Z
	target.W = -this.X*vx - this.Y*vy - this.Z*vz
	target.X = this.W*vx + this.Y*vz - this.Z*vy
	target.Y = this.W*vy - this.X*vz + this.Z*vx
	target.Z = this.W*vz + this.X*vy - this.Y*vx
	return target
}

func (this *Quaternion) RotateVector(v *Vector4) Vector4 {
	qvec := this.MultiplyVector(v)
	conj := this.Conjugated()
	result := qvec
	result.Append(&conj)
	return Vector4{X: result.X, Y: result.Y, Z: result.Z, W: 1.0}
}

func (this *Quaternion) FromAxisAngle(axis *Vector4, angle float64) {
	sinA := math.Sin(angle * .5)
	cosA := math.Cos(angle * .5)
	this.X = axis.X * sinA
	this.Y = axis.Y * sinA
	this.Z = axis.Z * sinA
	this.W = cosA
	this.Normalize()
}

func (this *Quaternion) ToAxisAngle(axis *Vector4) float64 {
	sqrLength := this.X*this.X + this.Y*this.Y + this.Z*this.Z
	angle := 0.0
	if sqrLength > 0.0 {
		angle = 2.0 * math.Acos(Clamp(this.W, -1.0, 1.0))
		sqrLength = 1.0 / math.Sqrt(sqrLength)
		axis.X = this.X * sqrLength
		axis.Y = this.Y * sqrLength
		axis.Z = this.Z * sqrLength
	} else {
		angle = 0
		axis.X = 1.0
		axis.Y = 0.0
		axis.Z = 0.0
	}
	return angle / CONST_PI_Over_180
}

func (this *Quaternion) FromEulerAngles(ea *Vector4) {
	eulerAngles := Vector4{X: ea.X, Y: ea.Y, Z: ea.Z, W: ea.W}
	eulerAngles.X *= DEGREES_TO_RADIANS
	eulerAngles.Y *= DEGREES_TO_RADIANS
	eulerAngles.Z *= DEGREES_TO_RADIANS
	halfX := eulerAngles.X * .5
	halfY := eulerAngles.Y * .5
	halfZ := eulerAngles.Z * .5
	cosX := math.Cos(halfX)
	sinX := math.Sin(halfX)
	cosY := math.Cos(halfY)
	sinY := math.Sin(halfY)
	cosZ := math.Cos(halfZ)
	sinZ := math.Sin(halfZ)
	this.W = cosX*cosY*cosZ + sinX*sinY*sinZ
	this.X = sinX*cosY*cosZ - cosX*sinY*sinZ
	this.Y = cosX*sinY*cosZ + sinX*cosY*sinZ
	this.Z = cosX*cosY*sinZ - sinX*sinY*cosZ
}

func (this *Quaternion) ToEulerAngles() Vector4 {
	target := Vector4{}
	target.X = math.Atan2(2.0*(this.W*this.X+this.Y*this.Z), 1.0-2.0*(this.X*this.X+this.Y*this.Y))
	temp := 2.0 * (this.W*this.Y - this.Z*this.X)
	temp = Clamp(temp, -1.0, 1.0)
	target.Y = math.Asin(temp)
	target.Z = math.Atan2(2.0*(this.W*this.Z+this.X*this.Y), 1.0-2.0*(this.Y*this.Y+this.Z*this.Z))
	target.X *= CONST_180_Over_PI
	target.Y *= CONST_180_Over_PI
	target.Z *= CONST_180_Over_PI
	return target
}

func (this *Quaternion) FromToRotation(from *Vector4, to *Vector4) {
	v0 := from.Normalized()
	v1 := to.Normalized()
	d := v0.DotProduct(&v1)
	if d >= 1.0-Epsilon {
		this.Identity()
		return
	}
	if d <= -1.0+Epsilon {
		axis := VECTOR4_X_AXIS.CrossProduct(&v0)
		if axis.LengthSquared() < Epsilon {
			axis = VECTOR4_Y_AXIS.CrossProduct(&v0)
		}
		axis.Normalize()
		this.FromAxisAngle(axis, math.Pi)
		return
	}
	axis := v0.CrossProduct(&v1)
	this.X = axis.X
	this.Y = axis.Y
	this.Z = axis.Z
	this.W = 1.0 + d
	this.Normalize()
}

func (this *Quaternion) AngleTo(q *Quaternion) float64 {
	dot := Clamp(math.Abs(this.DotProduct(q)), 0.0, 1.0)
	return 2.0 * math.Acos(dot)
}

func (this *Quaternion) Clone() Quaternion {
	return Quaternion{X: this.X, Y: this.Y, Z: this.Z, W: this.W}
}

func (this *Quaternion) Equals(q *Quaternion) bool {
	return FloatEqual(this.X, q.X) && FloatEqual(this.Y, q.Y) && FloatEqual(this.Z, q.Z) && FloatEqual(this.W, q.W)
}

func (this *Quaternion) DotProduct(q *Quaternion) float64 {
	return this.X*q.X + this.Y*q.Y + this.Z*q.Z + this.W*q.W
}

func (this *Quaternion) Slerp(q *Quaternion, t float64) Quaternion {
	if t <= 0.0 {
		return this.Clone()
	}
	if t >= 1.0 {
		return q.Clone()
	}
	var result Quaternion
	dot := this.DotProduct(q)
	qx, qy, qz, qw := q.X, q.Y, q.Z, q.W
	if dot < 0.0 {
		qx, qy, qz, qw = -qx, -qy, -qz, -qw
		dot = -dot
	}
	if dot > 0.9995 {
		result.X = this.X + (qx-this.X)*t
		result.Y = this.Y + (qy-this.Y)*t
		result.Z = this.Z + (qz-this.Z)*t
		result.W = this.W + (qw-this.W)*t
		result.Normalize()
		return result
	}
	theta := math.Acos(Clamp(dot, -1.0, 1.0))
	sinTheta := math.Sin(theta)
	invSinTheta := 1.0 / sinTheta
	coefficient1 := math.Sin((1.0-t)*theta) * invSinTheta
	coefficient2 := math.Sin(t*theta) * invSinTheta
	result.X = coefficient1*this.X + coefficient2*qx
	result.Y = coefficient1*this.Y + coefficient2*qy
	result.Z = coefficient1*this.Z + coefficient2*qz
	result.W = coefficient1*this.W + coefficient2*qw
	return result
}

func (this *Quaternion) Lerp(q *Quaternion, t float64) Quaternion {
	if t <= 0.0 {
		return this.Clone()
	}
	if t >= 1.0 {
		return q.Clone()
	}
	result := Quaternion{
		X: this.X + (q.X-this.X)*t,
		Y: this.Y + (q.Y-this.Y)*t,
		Z: this.Z + (q.Z-this.Z)*t,
		W: this.W + (q.W-this.W)*t,
	}
	result.Normalize()
	return result
}

func (this *Quaternion) ToMatrix4x4() Matrix4x4 {
	var mtx Matrix4x4
	x2 := this.X + this.X
	y2 := this.Y + this.Y
	z2 := this.Z + this.Z
	xx := this.X * x2
	xy := this.X * y2
	xz := this.X * z2
	yy := this.Y * y2
	yz := this.Y * z2
	zz := this.Z * z2
	wx := this.W * x2
	wy := this.W * y2
	wz := this.W * z2
	mtx.Raw[0] = 1.0 - (yy + zz)
	mtx.Raw[1] = xy - wz
	mtx.Raw[2] = xz + wy
	mtx.Raw[3] = 0.0
	mtx.Raw[4] = xy + wz
	mtx.Raw[5] = 1.0 - (xx + zz)
	mtx.Raw[6] = yz - wx
	mtx.Raw[7] = 0.0
	mtx.Raw[8] = xz - wy
	mtx.Raw[9] = yz + wx
	mtx.Raw[10] = 1.0 - (xx + yy)
	mtx.Raw[11] = 0.0
	mtx.Raw[12] = 0.0
	mtx.Raw[13] = 0.0
	mtx.Raw[14] = 0.0
	mtx.Raw[15] = 1.0
	return mtx
}

func (this *Quaternion) FromMatrix4x4(mtx *Matrix4x4) {
	trace := mtx.Raw[0] + mtx.Raw[5] + mtx.Raw[10]
	if trace > 0.0 {
		s := math.Sqrt(trace+1.0) * 2.0
		this.W = 0.25 * s
		this.X = (mtx.Raw[9] - mtx.Raw[6]) / s
		this.Y = (mtx.Raw[2] - mtx.Raw[8]) / s
		this.Z = (mtx.Raw[4] - mtx.Raw[1]) / s
	} else if mtx.Raw[0] > mtx.Raw[5] && mtx.Raw[0] > mtx.Raw[10] {
		s := math.Sqrt(1.0+mtx.Raw[0]-mtx.Raw[5]-mtx.Raw[10]) * 2.0
		this.W = (mtx.Raw[9] - mtx.Raw[6]) / s
		this.X = 0.25 * s
		this.Y = (mtx.Raw[1] + mtx.Raw[4]) / s
		this.Z = (mtx.Raw[2] + mtx.Raw[8]) / s
	} else if mtx.Raw[5] > mtx.Raw[10] {
		s := math.Sqrt(1.0+mtx.Raw[5]-mtx.Raw[0]-mtx.Raw[10]) * 2.0
		this.W = (mtx.Raw[2] - mtx.Raw[8]) / s
		this.X = (mtx.Raw[1] + mtx.Raw[4]) / s
		this.Y = 0.25 * s
		this.Z = (mtx.Raw[6] + mtx.Raw[9]) / s
	} else {
		s := math.Sqrt(1.0+mtx.Raw[10]-mtx.Raw[0]-mtx.Raw[5]) * 2.0
		this.W = (mtx.Raw[4] - mtx.Raw[1]) / s
		this.X = (mtx.Raw[2] + mtx.Raw[8]) / s
		this.Y = (mtx.Raw[6] + mtx.Raw[9]) / s
		this.Z = 0.25 * s
	}
}

func (this *Quaternion) ToString() string {
	return fmt.Sprintf("Quaternion[X:%f, Y:%f, Z:%f, W:%f]", this.X, this.Y, this.Z, this.W)
}
