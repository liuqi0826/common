package geom

// Transform3D 三维变换（位移、旋转、缩放）。
type Transform3D struct {
	X         float64
	Y         float64
	Z         float64
	RotationX float64
	RotationY float64
	RotationZ float64
	RotationW float64
	ScaleX    float64
	ScaleY    float64
	ScaleZ    float64

	position   *Vector4
	rotation   *Vector4
	scale      *Vector4
	components [3]*Vector4

	local  *Matrix4x4
	global *Matrix4x4

	changed bool
}

func (this *Transform3D) Constructor() {
	this.ScaleX = 1.0
	this.ScaleY = 1.0
	this.ScaleZ = 1.0

	this.local = &Matrix4x4{}
	this.local.Constructor(nil)
	this.global = &Matrix4x4{}
	this.global.Constructor(nil)
	this.position = &Vector4{}
	this.position.Constructor()
	this.rotation = &Vector4{}
	this.rotation.Constructor()
	this.scale = &Vector4{}
	this.scale.Constructor()
	this.components = [3]*Vector4{}
	this.components[0] = this.position
	this.components[1] = this.rotation
	this.components[2] = this.scale
}

func (this *Transform3D) Dispose() {
	this.position = nil
	this.rotation = nil
	this.scale = nil
	this.local = nil
	this.global = nil
}

func (this *Transform3D) Update(transform *Matrix4x4) {
	if this.position.X != this.X {
		this.position.X = this.X
		this.changed = true
	}
	if this.position.Y != this.Y {
		this.position.Y = this.Y
		this.changed = true
	}
	if this.position.Z != this.Z {
		this.position.Z = this.Z
		this.changed = true
	}
	if this.rotation.X != this.RotationX {
		this.rotation.X = this.RotationX
		this.changed = true
	}
	if this.rotation.Y != this.RotationY {
		this.rotation.Y = this.RotationY
		this.changed = true
	}
	if this.rotation.Z != this.RotationZ {
		this.rotation.Z = this.RotationZ
		this.changed = true
	}
	if this.rotation.W != this.RotationW {
		this.rotation.W = this.RotationW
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
	if this.scale.Z != this.ScaleZ {
		if this.ScaleZ == 0 {
			this.ScaleZ = 1e-15
		}
		this.scale.Z = this.ScaleZ
		this.changed = true
	}
	if this.changed {
		if this.rotation.W == 0.0 {
			this.local.Recompose(this.components, EULER_ANGLES)
		} else {
			this.local.Recompose(this.components, QUATERNION)
		}
		this.changed = false
	}
	this.global.CopyFrom(this.local)
	if transform != nil {
		this.global.Append(transform)
	}
}

func (this *Transform3D) GetPosition() *Vector4 {
	return this.position
}

func (this *Transform3D) GetRotation() *Vector4 {
	return this.rotation
}

func (this *Transform3D) GetScale() *Vector4 {
	return this.scale
}

func (this *Transform3D) GetTransform2D() *Matrix4x4 {
	return this.local
}

func (this *Transform3D) GetLocalTransformInverse() *Matrix4x4 {
	mtx := new(Matrix4x4)
	mtx.CopyFrom(this.local)
	if mtx.Invert() {
		return mtx
	}
	return nil
}

func (this *Transform3D) GetGlobalTransform() *Matrix4x4 {
	return this.global
}

func (this *Transform3D) GetGlobalTransformInverse() *Matrix4x4 {
	mtx := new(Matrix4x4)
	mtx.CopyFrom(this.global)
	if mtx.Invert() {
		return mtx
	}
	return nil
}

func (this *Transform3D) SetPosition(x, y, z float64) *Transform3D {
	this.X, this.Y, this.Z = x, y, z
	this.changed = true
	return this
}

func (this *Transform3D) SetEulerAngles(x, y, z float64) *Transform3D {
	this.RotationX, this.RotationY, this.RotationZ = x, y, z
	this.RotationW = 0
	this.changed = true
	return this
}

func (this *Transform3D) SetQuaternion(x, y, z, w float64) *Transform3D {
	this.RotationX, this.RotationY, this.RotationZ, this.RotationW = x, y, z, w
	this.changed = true
	return this
}

func (this *Transform3D) SetScale(x, y, z float64) *Transform3D {
	this.ScaleX, this.ScaleY, this.ScaleZ = x, y, z
	this.changed = true
	return this
}

func (this *Transform3D) Translate(x, y, z float64) *Transform3D {
	this.X += x
	this.Y += y
	this.Z += z
	this.changed = true
	return this
}

func (this *Transform3D) Identity() *Transform3D {
	this.X, this.Y, this.Z = 0, 0, 0
	this.RotationX, this.RotationY, this.RotationZ, this.RotationW = 0, 0, 0, 0
	this.ScaleX, this.ScaleY, this.ScaleZ = 1, 1, 1
	this.changed = true
	return this
}

func (this *Transform3D) GetLocalTransform() *Matrix4x4 {
	return this.local
}

func (this *Transform3D) LookAt(target *Vector4, up *Vector4) *Transform3D {
	eye := &Vector4{X: this.X, Y: this.Y, Z: this.Z, W: 1}
	if up == nil {
		upCopy := VECTOR4_Y_AXIS
		up = &upCopy
	}
	var m Matrix4x4
	m.ConstructorLookAt(eye, target, up)
	comps := m.Decompose(QUATERNION)
	this.X = comps[0].X
	this.Y = comps[0].Y
	this.Z = comps[0].Z
	this.RotationX = comps[1].X
	this.RotationY = comps[1].Y
	this.RotationZ = comps[1].Z
	this.RotationW = comps[1].W
	this.changed = true
	return this
}

func (this *Transform3D) TransformPoint(point *Vector4) *Vector4 {
	return this.global.TransformVector(point)
}

func (this *Transform3D) TransformDirection(dir *Vector4) *Vector4 {
	return this.global.TransformLinearVector(dir)
}
