package geom

// Frustum 透视/正交视锥，包含 6 个平面（法线朝内）。
type Frustum struct {
	Planes [6]Plane
}

func (this *Frustum) Constructor() {
	for i := range this.Planes {
		n := VECTOR4_Z_AXIS
		p := VECTOR4_ZERO
		this.Planes[i].Constructor(&p, &n)
	}
}

func (this *Frustum) Clone() Frustum {
	var f Frustum
	for i := range this.Planes {
		f.Planes[i] = this.Planes[i].Clone()
	}
	return f
}

func (this *Frustum) CopyFrom(f *Frustum) *Frustum {
	for i := range this.Planes {
		this.Planes[i] = f.Planes[i].Clone()
	}
	return this
}

func (this *Frustum) Equals(f *Frustum) bool {
	for i := range this.Planes {
		if !this.Planes[i].Equals(&f.Planes[i]) {
			return false
		}
	}
	return true
}

// SetFromProjectionMatrix 从裁剪矩阵（通常 Projection*View）提取平面。
// 通过 NDC 立方体八角反投影建面，适配本库透视矩阵布局。
func (this *Frustum) SetFromProjectionMatrix(m *Matrix4x4) *Frustum {
	inv := m.Clone()
	if !inv.Invert() {
		return this
	}

	ndc := [8]Vector4{
		{X: -1, Y: -1, Z: -1, W: 1},
		{X: 1, Y: -1, Z: -1, W: 1},
		{X: 1, Y: 1, Z: -1, W: 1},
		{X: -1, Y: 1, Z: -1, W: 1},
		{X: -1, Y: -1, Z: 1, W: 1},
		{X: 1, Y: -1, Z: 1, W: 1},
		{X: 1, Y: 1, Z: 1, W: 1},
		{X: -1, Y: 1, Z: 1, W: 1},
	}
	var corners [8]Vector4
	for i := range ndc {
		p := inv.TransformVector(&ndc[i])
		corners[i] = *p
	}

	// 面：近(0,1,2,3)、远(4,5,6,7)、左(0,3,7,4)、右(1,5,6,2)、下(0,4,5,1)、上(3,2,6,7)
	setFace := func(idx int, a, b, c int) {
		var plane Plane
		plane.ConstructorFromPoints(&corners[a], &corners[b], &corners[c])
		this.Planes[idx] = plane
		// 确保法线朝内：朝向视锥中心
		center := Vector4{}
		for i := range corners {
			center.X += corners[i].X
			center.Y += corners[i].Y
			center.Z += corners[i].Z
		}
		center.X *= 0.125
		center.Y *= 0.125
		center.Z *= 0.125
		if this.Planes[idx].DistanceToPoint(&center) < 0 {
			this.Planes[idx].Normal.Negate()
			// Point 不变，翻转法线后距离符号翻转
		}
	}

	setFace(FrustumNear, 0, 1, 2)
	setFace(FrustumFar, 4, 6, 5)
	setFace(FrustumLeft, 0, 3, 7)
	setFace(FrustumRight, 1, 5, 6)
	setFace(FrustumBottom, 0, 4, 5)
	setFace(FrustumTop, 3, 2, 6)
	return this
}

// SetFromMatrix 组合视图与投影后提取平面（与 TransformVector 顺序一致：先 view 再 projection）。
func (this *Frustum) SetFromMatrix(projection *Matrix4x4, view *Matrix4x4) *Frustum {
	m := projection.Clone()
	m.Prepend(view)
	return this.SetFromProjectionMatrix(&m)
}

func (this *Frustum) ContainsPoint(point *Vector4) bool {
	for i := range this.Planes {
		if this.Planes[i].DistanceToPoint(point) < -Epsilon {
			return false
		}
	}
	return true
}

func (this *Frustum) IntersectsSphere(sphere *Sphere) bool {
	for i := range this.Planes {
		if this.Planes[i].DistanceToPoint(&sphere.Center) < -sphere.Radius-Epsilon {
			return false
		}
	}
	return true
}

func (this *Frustum) IntersectsBox(box *Box) bool {
	for i := range this.Planes {
		plane := &this.Planes[i]
		p := Vector4{W: 1}
		if plane.Normal.X >= 0 {
			p.X = box.Max.X
		} else {
			p.X = box.Min.X
		}
		if plane.Normal.Y >= 0 {
			p.Y = box.Max.Y
		} else {
			p.Y = box.Min.Y
		}
		if plane.Normal.Z >= 0 {
			p.Z = box.Max.Z
		} else {
			p.Z = box.Min.Z
		}
		if plane.DistanceToPoint(&p) < -Epsilon {
			return false
		}
	}
	return true
}

func (this *Frustum) IntersectsOrientedBox(box *OrientedBox) bool {
	verts := box.GetVertex()
	for i := range this.Planes {
		plane := &this.Planes[i]
		anyInside := false
		for j := range verts {
			if plane.DistanceToPoint(&verts[j]) >= -Epsilon {
				anyInside = true
				break
			}
		}
		if !anyInside {
			return false
		}
	}
	return true
}

func (this *Frustum) ContainsSphere(sphere *Sphere) bool {
	for i := range this.Planes {
		if this.Planes[i].DistanceToPoint(&sphere.Center) < sphere.Radius-Epsilon {
			return false
		}
	}
	return true
}

func (this *Frustum) ContainsBox(box *Box) bool {
	verts := box.GetVertex()
	for i := range verts {
		if !this.ContainsPoint(verts[i]) {
			return false
		}
	}
	return true
}
