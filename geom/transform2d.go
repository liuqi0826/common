package geom

import (
	"math"
)

// Transform2D 二维变换（位移、旋转、缩放）。
type Transform2D struct {
	X        float64
	Y        float64
	Rotation float64
	ScaleX   float64
	ScaleY   float64

	position   *Vector2
	rotation   float64
	scale      *Vector2
	components [3]interface{}

	local  *Matrix3x3
	global *Matrix3x3

	changed bool
}

func (this *Transform2D) Constructor() {
	this.ScaleX = 1.0
	this.ScaleY = 1.0

	this.local = &Matrix3x3{}
	this.local.Constructor()
	this.global = &Matrix3x3{}
	this.global.Constructor()
	this.position = &Vector2{}
	this.position.Constructor()
	this.scale = &Vector2{}
	this.scale.Constructor()
	this.components = [3]interface{}{}
	this.components[0] = this.position
	this.components[1] = &this.rotation
	this.components[2] = this.scale
}

func (this *Transform2D) Dispose() {
	this.position = nil
	this.scale = nil
	this.local = nil
	this.global = nil
}

func (this *Transform2D) Update(transform *Matrix3x3) {
	if this.position.X != this.X {
		this.position.X = this.X
		this.changed = true
	}
	if this.position.Y != this.Y {
		this.position.Y = this.Y
		this.changed = true
	}
	if this.rotation != this.Rotation {
		this.rotation = this.Rotation
		this.changed = true
	}
	if this.scale.X != this.ScaleX {
		if this.ScaleX == 0 {
			this.ScaleX = 1e-15
		}
		this.scale.X = this.ScaleX
		this.changed = true
	}
	if this.scale.Y != this.ScaleY {
		if this.ScaleY == 0 {
			this.ScaleY = 1e-15
		}
		this.scale.Y = this.ScaleY
		this.changed = true
	}
	if this.changed {
		this.recompose()
		this.changed = false
	}
	this.global.CopyFrom(this.local)
	if transform != nil {
		this.global.Append(transform)
	}
}

func (this *Transform2D) recompose() {
	this.local.Identity()
	this.local.Scale(this.scale.X, this.scale.Y)
	this.local.Rotate(this.rotation)
	this.local.Translate(this.position.X, this.position.Y)
}

func (this *Transform2D) GetPosition() *Vector2 {
	return this.position
}

func (this *Transform2D) GetRotation() float64 {
	return this.rotation
}

func (this *Transform2D) GetScale() *Vector2 {
	return this.scale
}

func (this *Transform2D) GetTransform2D() *Matrix3x3 {
	return this.local
}

func (this *Transform2D) GetLocalTransformInverse() *Matrix3x3 {
	mtx := new(Matrix3x3)
	mtx.CopyFrom(this.local)
	mtx.Invert()
	return mtx
}

func (this *Transform2D) GetGlobalTransform() *Matrix3x3 {
	return this.global
}

func (this *Transform2D) GetGlobalTransformInverse() *Matrix3x3 {
	mtx := new(Matrix3x3)
	mtx.CopyFrom(this.global)
	mtx.Invert()
	return mtx
}

func (this *Transform2D) GetGlobalPosition() *Vector2 {
	return &Vector2{X: this.global.TX, Y: this.global.TY}
}

func (this *Transform2D) GetGlobalRotation() float64 {
	return math.Atan2(this.global.B, this.global.A)
}

func (this *Transform2D) GetGlobalScale() *Vector2 {
	scaleX := math.Sqrt(this.global.A*this.global.A + this.global.B*this.global.B)
	scaleY := math.Sqrt(this.global.C*this.global.C + this.global.D*this.global.D)
	return &Vector2{X: scaleX, Y: scaleY}
}

func (this *Transform2D) SetPosition(x, y float64) *Transform2D {
	this.X = x
	this.Y = y
	this.changed = true
	return this
}

func (this *Transform2D) SetRotation(radians float64) *Transform2D {
	this.Rotation = radians
	this.changed = true
	return this
}

func (this *Transform2D) SetScale(sx, sy float64) *Transform2D {
	this.ScaleX = sx
	this.ScaleY = sy
	this.changed = true
	return this
}

func (this *Transform2D) Translate(dx, dy float64) *Transform2D {
	this.X += dx
	this.Y += dy
	this.changed = true
	return this
}

func (this *Transform2D) Rotate(radians float64) *Transform2D {
	this.Rotation += radians
	this.changed = true
	return this
}

func (this *Transform2D) Identity() *Transform2D {
	this.X, this.Y = 0, 0
	this.Rotation = 0
	this.ScaleX, this.ScaleY = 1, 1
	this.changed = true
	return this
}

func (this *Transform2D) GetLocalTransform() *Matrix3x3 {
	return this.local
}

func (this *Transform2D) TransformPoint(point *Vector2) *Vector2 {
	return this.global.TransformPoint(point)
}
