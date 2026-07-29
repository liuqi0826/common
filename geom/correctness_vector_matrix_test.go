package geom

import (
	"math"
	"testing"
)

func TestVector2DistanceAndAngles(t *testing.T) {
	a := Vector2{X: 0, Y: 0}
	b := Vector2{X: 3, Y: 4}
	assertNear(t, Vector2Distance(&a, &b), 5, 1e-12, "dist")
	assertNear(t, Vector2DistanceSquared(&a, &b), 25, 1e-12, "dist2")

	u := Vector2{X: 1, Y: 0}
	assertNear(t, u.Angle(), 0, 1e-12, "angle")
	u.SetFromAngle(math.Pi / 2)
	assertNear(t, u.X, 0, 1e-12, "cos")
	assertNear(t, u.Y, 1, 1e-12, "sin")

	p := Vector2{X: 2, Y: 0}
	perp := p.Perpendicular()
	assertNear(t, perp.X, 0, 1e-12, "perp x")
	assertNear(t, perp.Y, 2, 1e-12, "perp y")
	assertNear(t, p.DotProduct(&perp), 0, 1e-12, "perp dot")
}

func TestVector2Components(t *testing.T) {
	v := Vector2{X: -1.5, Y: 2.3}
	v.Abs()
	assertVec2Near(t, &v, &Vector2{X: 1.5, Y: 2.3}, 1e-12, "abs")
	v.Set(1.2, 2.8)
	v.Floor()
	assertVec2Near(t, &v, &Vector2{X: 1, Y: 2}, 1e-12, "floor")
	v.Set(1.2, 2.8)
	v.Ceil()
	assertVec2Near(t, &v, &Vector2{X: 2, Y: 3}, 1e-12, "ceil")
	v.Set(1.4, 2.6)
	v.Round()
	assertVec2Near(t, &v, &Vector2{X: 1, Y: 3}, 1e-12, "round")

	v.Set(2, 4)
	v.MultiplyComponents(&Vector2{X: 3, Y: 0.5})
	assertVec2Near(t, &v, &Vector2{X: 6, Y: 2}, 1e-12, "mulComp")
	v.Div(2)
	assertVec2Near(t, &v, &Vector2{X: 3, Y: 1}, 1e-12, "div")
	neg := v.Negated()
	assertVec2Near(t, &neg, &Vector2{X: -3, Y: -1}, 1e-12, "negated")
}

func TestVector4Extras(t *testing.T) {
	v := Vector4{X: 1, Y: 2, Z: 2, W: 2}
	assertNear(t, v.Length4(), 3.605551275463989, 1e-9, "len4")
	v.Project()
	assertNear(t, v.X, 0.5, 1e-12, "proj x")
	assertNear(t, v.W, 1, 1e-12, "proj w")

	inc := Vector4{X: 1, Y: -1, Z: 0, W: 1}
	n := VECTOR4_Y_AXIS
	r := inc.Reflect(&n)
	assertVec4Near(t, &r, &Vector4{X: 1, Y: 1, Z: 0, W: 1}, 1e-12, "reflect")

	a := VECTOR4_X_AXIS
	b := VECTOR4_Y_AXIS
	assertNear(t, Vector4AngleBetween(&a, &b), math.Pi/2, 1e-12, "angle")
	assertNear(t, a.AngleTo(&b), math.Pi/2, 1e-12, "angleTo")

	p := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	q := Vector4{X: 3, Y: 4, Z: 0, W: 1}
	assertNear(t, Vector4DistanceQuick(&p, &q), 5, 1e-6, "quick")
	assertTrue(t, p.IsZero(), "zero")

	v.Set(-1.2, 2.7, -3.4, 1)
	v.Abs()
	assertNear(t, v.X, 1.2, 1e-12, "abs")
	v.Floor()
	assertNear(t, v.Y, 2, 1e-12, "floor")
}

func TestMatrix3x3RotationDecompose(t *testing.T) {
	var m Matrix3x3
	m.ConstructorRotation(math.Pi / 2)
	p := Vector2{X: 1, Y: 0}
	tp := m.TransformPoint(&p)
	assertNear(t, tp.X, 0, 1e-9, "rot x")
	assertNear(t, tp.Y, 1, 1e-9, "rot y")
	_, rot, _ := m.Decompose()
	assertNear(t, rot, math.Pi/2, 1e-9, "decomp rot")
	assertNear(t, m.Determinant(), 1, 1e-9, "det")

	delta := m.DeltaTransformPoint(&Vector2{X: 1, Y: 0})
	assertNear(t, delta.X, 0, 1e-9, "delta x")
	assertNear(t, delta.Y, 1, 1e-9, "delta y")
}

func TestMatrix4x4RotationAndDeterminant(t *testing.T) {
	axis := VECTOR4_Z_AXIS
	var m Matrix4x4
	m.ConstructorRotation(90, &axis)
	v := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	out := m.TransformLinearVector(&v)
	assertNear(t, out.X, 0, 1e-9, "x")
	assertNear(t, out.Y, 1, 1e-9, "y")

	id := Matrix4x4{}
	id.Identity()
	assertNear(t, id.Determinant(), 1, 1e-12, "id det")

	var s Matrix4x4
	s.ConstructorScale(2, 3, 4)
	assertNear(t, s.Determinant(), 24, 1e-9, "scale det")

	var tr Matrix4x4
	tr.ConstructorTranslation(5, 6, 7)
	tr.AppendRotation(45, &axis, &Vector4{X: 1, Y: 1, Z: 0, W: 1})
	p := Vector4{X: 1, Y: 1, Z: 0, W: 1}
	_ = tr.TransformVector(&p) // pivot rotate should keep pivot distance roughly — smoke
}

func TestMatrix4x4LinearVsFull(t *testing.T) {
	var m Matrix4x4
	m.ConstructorTranslation(10, 0, 0)
	m.AppendScale(2, 2, 2)
	v := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	full := m.TransformVector(&v)
	lin := m.TransformLinearVector(&v)
	assertNear(t, lin.X, 2, 1e-9, "lin")
	assertTrue(t, math.Abs(full.X-lin.X) > 0.5, "full includes translation vs linear")
	_ = m.DeltaTransformVector(&v)
}

func TestMatrix4x4DecomposeQuaternion(t *testing.T) {
	q := Quaternion{}
	axis := VECTOR4_Y_AXIS
	q.FromAxisAngle(&axis, math.Pi/4)
	pos := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	scale := Vector4{X: 2, Y: 2, Z: 2, W: 1}
	var m Matrix4x4
	m.ConstructorTRS(&pos, &q, &scale)
	comps := m.Decompose(QUATERNION)
	assertNear(t, comps[0].X, 1, 1e-6, "pos")
	assertNear(t, comps[2].X, 2, 1e-6, "sx")
	var out Matrix4x4
	assertTrue(t, out.Recompose(comps, QUATERNION), "recompose")
	v := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	a := m.TransformVector(&v)
	b := out.TransformVector(&v)
	assertVec4Near(t, a, b, 1e-5, "roundtrip")
}

func TestMatrix4x4OrthoOffCenterAndInterp(t *testing.T) {
	var m Matrix4x4
	m.ConstructorOrthoOffCenter(-10, 10, -5, 5, 0.1, 100)
	assertNear(t, m.Raw[0], 0.1, 1e-12, "sx")
	assertNear(t, m.Raw[5], 0.2, 1e-12, "sy")

	var a Matrix4x4
	a.ConstructorTranslation(0, 0, 0)
	var b Matrix4x4
	b.ConstructorTranslation(10, 0, 0)
	mid := InterpolateMatrix4x4(&a, &b, 0.5)
	assertNear(t, mid.Raw[12], 5, 1e-12, "interp")
}

func TestMatrix4x4TransposeMultiply(t *testing.T) {
	var m Matrix4x4
	m.ConstructorScale(2, 3, 4)
	mt := m.Clone()
	mt.Transpose()
	assertNear(t, mt.Raw[1], m.Raw[4], 1e-12, "t")
	prod := m.Multiply(&mt)
	assertNear(t, prod.Raw[0], 4, 1e-12, "m*mt")
}

func TestQuaternionEulerAnglesAndAxis(t *testing.T) {
	ea := Vector4{X: 30, Y: 0, Z: 0, W: 1}
	q := Quaternion{}
	q.FromEulerAngles(&ea)
	back := q.ToEulerAngles()
	assertNear(t, back.X, 30, 1e-5, "euler x")

	axis := Vector4{}
	angle := q.ToAxisAngle(&axis)
	assertNear(t, angle, 30, 1e-4, "axis angle deg")
	assertNear(t, axis.X, 1, 1e-6, "axis")

	a := Quaternion{}
	a.Identity()
	b := Quaternion{}
	z := VECTOR4_Z_AXIS
	b.FromAxisAngle(&z, math.Pi/2)
	assertNear(t, a.AngleTo(&b), math.Pi/2, 1e-6, "angleTo")

	mid := a.Slerp(&b, 0.5)
	v := VECTOR4_X_AXIS
	r := mid.RotateVector(&v)
	assertNear(t, r.Length(), 1, 1e-9, "unit")
	assertNear(t, math.Atan2(r.Y, r.X), math.Pi/4, 1e-5, "45deg")
}

func TestEulerQuaternionDirect(t *testing.T) {
	var e Euler
	e.Set(15, 25, 35, EulerOrderXYZ)
	q := e.ToQuaternion()
	var e2 Euler
	e2.Order = EulerOrderXYZ
	e2.FromQuaternion(&q)
	m1 := e.ToMatrix4x4()
	m2 := e2.ToMatrix4x4()
	v := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	assertVec4Near(t, m1.TransformLinearVector(&v), m2.TransformLinearVector(&v), 1e-5, "q roundtrip")
}
