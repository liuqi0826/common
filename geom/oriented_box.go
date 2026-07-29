package geom

import "math"

// OrientedBox 有向包围盒（OBB）：中心、半尺寸、朝向。
type OrientedBox struct {
	Center   Vector4
	HalfSize Vector4
	Rotation Quaternion
}

func (this *OrientedBox) Constructor() {
	this.Center.Constructor()
	this.HalfSize.Set(0.5, 0.5, 0.5, 1)
	this.Rotation.Identity()
}

func (this *OrientedBox) Set(center *Vector4, halfSize *Vector4, rotation *Quaternion) *OrientedBox {
	this.Center = center.Clone()
	this.HalfSize = halfSize.Clone()
	if rotation != nil {
		this.Rotation = rotation.Clone()
	} else {
		this.Rotation.Identity()
	}
	return this
}

func (this *OrientedBox) SetFromAABB(box *Box) *OrientedBox {
	this.Center = box.GetCenter().Clone()
	ext := box.GetExtent()
	this.HalfSize = ext
	this.Rotation.Identity()
	return this
}

func (this *OrientedBox) SetFromCenterAndSize(center *Vector4, size *Vector4, rotation *Quaternion) *OrientedBox {
	half := Vector4{X: size.X * 0.5, Y: size.Y * 0.5, Z: size.Z * 0.5, W: 1}
	return this.Set(center, &half, rotation)
}

func (this *OrientedBox) Clone() OrientedBox {
	return OrientedBox{
		Center:   this.Center.Clone(),
		HalfSize: this.HalfSize.Clone(),
		Rotation: this.Rotation.Clone(),
	}
}

func (this *OrientedBox) CopyFrom(box *OrientedBox) *OrientedBox {
	this.Center = box.Center.Clone()
	this.HalfSize = box.HalfSize.Clone()
	this.Rotation = box.Rotation.Clone()
	return this
}

func (this *OrientedBox) Equals(box *OrientedBox) bool {
	return this.Center.Equals(&box.Center) &&
		this.HalfSize.Equals(&box.HalfSize) &&
		this.Rotation.Equals(&box.Rotation)
}

// GetAxes 返回局部 X/Y/Z 轴（世界空间单位向量）。
func (this *OrientedBox) GetAxes() (x, y, z Vector4) {
	x = this.Rotation.RotateVector(&VECTOR4_X_AXIS)
	y = this.Rotation.RotateVector(&VECTOR4_Y_AXIS)
	z = this.Rotation.RotateVector(&VECTOR4_Z_AXIS)
	return
}

func (this *OrientedBox) GetSize() Vector4 {
	return Vector4{
		X: this.HalfSize.X * 2,
		Y: this.HalfSize.Y * 2,
		Z: this.HalfSize.Z * 2,
		W: 1,
	}
}

func (this *OrientedBox) GetVertex() [8]Vector4 {
	ax, ay, az := this.GetAxes()
	hx, hy, hz := this.HalfSize.X, this.HalfSize.Y, this.HalfSize.Z
	var verts [8]Vector4
	signs := [8][3]float64{
		{-1, -1, -1}, {1, -1, -1}, {1, 1, -1}, {-1, 1, -1},
		{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1},
	}
	for i, s := range signs {
		verts[i] = Vector4{
			X: this.Center.X + ax.X*s[0]*hx + ay.X*s[1]*hy + az.X*s[2]*hz,
			Y: this.Center.Y + ax.Y*s[0]*hx + ay.Y*s[1]*hy + az.Y*s[2]*hz,
			Z: this.Center.Z + ax.Z*s[0]*hx + ay.Z*s[1]*hy + az.Z*s[2]*hz,
			W: 1,
		}
	}
	return verts
}

func (this *OrientedBox) worldToLocal(point *Vector4) Vector4 {
	d := Vector4{
		X: point.X - this.Center.X,
		Y: point.Y - this.Center.Y,
		Z: point.Z - this.Center.Z,
		W: 1,
	}
	inv := this.Rotation.Inverted()
	return inv.RotateVector(&d)
}

func (this *OrientedBox) ContainsPoint(point *Vector4) bool {
	local := this.worldToLocal(point)
	return math.Abs(local.X) <= this.HalfSize.X+Epsilon &&
		math.Abs(local.Y) <= this.HalfSize.Y+Epsilon &&
		math.Abs(local.Z) <= this.HalfSize.Z+Epsilon
}

func (this *OrientedBox) ClosestPoint(point *Vector4) Vector4 {
	local := this.worldToLocal(point)
	local.X = Clamp(local.X, -this.HalfSize.X, this.HalfSize.X)
	local.Y = Clamp(local.Y, -this.HalfSize.Y, this.HalfSize.Y)
	local.Z = Clamp(local.Z, -this.HalfSize.Z, this.HalfSize.Z)
	world := this.Rotation.RotateVector(&local)
	world.X += this.Center.X
	world.Y += this.Center.Y
	world.Z += this.Center.Z
	return world
}

func (this *OrientedBox) DistanceToPoint(point *Vector4) float64 {
	closest := this.ClosestPoint(point)
	return Vector4Distance(&closest, point)
}

func (this *OrientedBox) IntersectsSphere(sphere *Sphere) bool {
	closest := this.ClosestPoint(&sphere.Center)
	return Vector4DistanceSquared(&closest, &sphere.Center) <= sphere.Radius*sphere.Radius
}

func (this *OrientedBox) IntersectsBox(box *Box) bool {
	var obb OrientedBox
	obb.SetFromAABB(box)
	return this.IntersectsOrientedBox(&obb)
}

func (this *OrientedBox) IntersectsOrientedBox(other *OrientedBox) bool {
	// 分离轴定理：两盒各自 3 轴 + 9 个叉积轴
	a0, a1, a2 := this.GetAxes()
	b0, b1, b2 := other.GetAxes()
	axes := [15]Vector4{
		a0, a1, a2, b0, b1, b2,
		*a0.CrossProduct(&b0), *a0.CrossProduct(&b1), *a0.CrossProduct(&b2),
		*a1.CrossProduct(&b0), *a1.CrossProduct(&b1), *a1.CrossProduct(&b2),
		*a2.CrossProduct(&b0), *a2.CrossProduct(&b1), *a2.CrossProduct(&b2),
	}
	t := Vector4{
		X: other.Center.X - this.Center.X,
		Y: other.Center.Y - this.Center.Y,
		Z: other.Center.Z - this.Center.Z,
		W: 1,
	}
	for i := range axes {
		axis := axes[i]
		if axis.LengthSquared() < Epsilon {
			continue
		}
		axis.Normalize()
		ra := this.projectedRadius(&axis, &a0, &a1, &a2)
		rb := other.projectedRadius(&axis, &b0, &b1, &b2)
		if math.Abs(t.DotProduct(&axis)) > ra+rb+Epsilon {
			return false
		}
	}
	return true
}

func (this *OrientedBox) projectedRadius(axis, a0, a1, a2 *Vector4) float64 {
	return this.HalfSize.X*math.Abs(axis.DotProduct(a0)) +
		this.HalfSize.Y*math.Abs(axis.DotProduct(a1)) +
		this.HalfSize.Z*math.Abs(axis.DotProduct(a2))
}

func (this *OrientedBox) GetAABB() Box {
	verts := this.GetVertex()
	ptrs := make([]*Vector4, 8)
	for i := range verts {
		ptrs[i] = &verts[i]
	}
	var box Box
	box.SetFromPoints(ptrs)
	return box
}

func (this *OrientedBox) ApplyMatrix4(mtx *Matrix4x4) *OrientedBox {
	this.Center = *mtx.TransformVector(&this.Center)
	scale := mtx.GetScale()
	this.HalfSize.X *= math.Abs(scale.X)
	this.HalfSize.Y *= math.Abs(scale.Y)
	this.HalfSize.Z *= math.Abs(scale.Z)
	var rot Matrix4x4
	rot.CopyFrom(mtx)
	// 去掉平移后提取旋转（近似：按列归一化）
	sx := math.Sqrt(rot.Raw[0]*rot.Raw[0] + rot.Raw[1]*rot.Raw[1] + rot.Raw[2]*rot.Raw[2])
	sy := math.Sqrt(rot.Raw[4]*rot.Raw[4] + rot.Raw[5]*rot.Raw[5] + rot.Raw[6]*rot.Raw[6])
	sz := math.Sqrt(rot.Raw[8]*rot.Raw[8] + rot.Raw[9]*rot.Raw[9] + rot.Raw[10]*rot.Raw[10])
	if sx > 0 {
		rot.Raw[0] /= sx
		rot.Raw[1] /= sx
		rot.Raw[2] /= sx
	}
	if sy > 0 {
		rot.Raw[4] /= sy
		rot.Raw[5] /= sy
		rot.Raw[6] /= sy
	}
	if sz > 0 {
		rot.Raw[8] /= sz
		rot.Raw[9] /= sz
		rot.Raw[10] /= sz
	}
	rot.Raw[12], rot.Raw[13], rot.Raw[14] = 0, 0, 0
	var q Quaternion
	q.FromMatrix4x4(&rot)
	this.Rotation.Append(&q)
	this.Rotation.Normalize()
	return this
}

func (this *OrientedBox) ToMatrix4x4() Matrix4x4 {
	size := this.GetSize()
	var m Matrix4x4
	m.ConstructorTRS(&this.Center, &this.Rotation, &size)
	return m
}
