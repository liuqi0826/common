package geom

import (
	"math"
	"testing"
)

func TestMatrix3x3IdentityTransform(t *testing.T) {
	var m Matrix3x3
	m.ConstructorIdentity()
	p := Vector2{X: 2, Y: 3}
	tp := m.TransformPoint(&p)
	assertTrue(t, tp.Equals(&p), "identity transform")
}

func TestMatrix3x3TRS(t *testing.T) {
	var m Matrix3x3
	m.ConstructorScale(2, 3)
	m.Translate(10, 20)
	p := Vector2{X: 1, Y: 1}
	tp := m.TransformPoint(&p)
	assertNear(t, tp.X, 12, 1e-12, "tx")
	assertNear(t, tp.Y, 23, 1e-12, "ty")

	pos, rot, scale := m.Decompose()
	assertNear(t, pos.X, 10, 1e-12, "decomp pos x")
	assertNear(t, pos.Y, 20, 1e-12, "decomp pos y")
	assertNear(t, scale.X, 2, 1e-12, "decomp sx")
	assertNear(t, scale.Y, 3, 1e-12, "decomp sy")
	_ = rot
}

func TestMatrix3x3Invert(t *testing.T) {
	var m Matrix3x3
	m.ConstructorTranslation(5, -2)
	m.Rotate(math.Pi / 4)
	inv := m.Clone()
	assertTrue(t, inv.Invert(), "invert ok")
	p := Vector2{X: 3, Y: 7}
	round := inv.TransformPoint(m.TransformPoint(&p))
	assertNear(t, round.X, p.X, 1e-9, "roundtrip x")
	assertNear(t, round.Y, p.Y, 1e-9, "roundtrip y")
}

func TestMatrix3x3AppendPrepend(t *testing.T) {
	var a Matrix3x3
	a.ConstructorTranslation(1, 0)
	var b Matrix3x3
	b.ConstructorTranslation(0, 2)
	c := a.Clone()
	c.Append(&b)
	p := Vector2{}
	tp := c.TransformPoint(&p)
	assertNear(t, tp.X, 1, 1e-12, "append x")
	assertNear(t, tp.Y, 2, 1e-12, "append y")
}

func TestMatrix4x4IdentityAndTRS(t *testing.T) {
	m := Matrix4x4{}
	m.Identity()
	v := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	tv := m.TransformVector(&v)
	assertTrue(t, tv.Equals(&v), "identity")

	pos := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	q := Quaternion{}
	q.Identity()
	s := Vector4{X: 2, Y: 2, Z: 2, W: 1}
	var trs Matrix4x4
	trs.ConstructorTRS(&pos, &q, &s)
	p := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	out := trs.TransformVector(&p)
	assertNear(t, out.X, 3, 1e-9, "trs x")
	assertNear(t, out.Y, 2, 1e-9, "trs y")
	assertNear(t, out.Z, 3, 1e-9, "trs z")
}

func TestMatrix4x4Invert(t *testing.T) {
	var m Matrix4x4
	m.ConstructorTranslation(1, 2, 3)
	m.AppendScale(2, 2, 2)
	inv := m.Clone()
	assertTrue(t, inv.Invert(), "invert")
	v := Vector4{X: 4, Y: 5, Z: 6, W: 1}
	round := inv.TransformVector(m.TransformVector(&v))
	assertNear(t, round.X, v.X, 1e-9, "x")
	assertNear(t, round.Y, v.Y, 1e-9, "y")
	assertNear(t, round.Z, v.Z, 1e-9, "z")
}

func TestMatrix4x4LookAt(t *testing.T) {
	eye := Vector4{X: 0, Y: 0, Z: 5, W: 1}
	target := Vector4{X: 0, Y: 0, Z: 0, W: 1}
	up := VECTOR4_Y_AXIS
	var m Matrix4x4
	m.ConstructorLookAt(&eye, &target, &up)
	p := m.Position()
	assertNear(t, p.X, 0, 1e-6, "lookat pos stays via transform check")
	// eye should map near origin in view space
	view := m.TransformVector(&eye)
	assertNear(t, view.X, 0, 1e-6, "view x")
	assertNear(t, view.Y, 0, 1e-6, "view y")
	assertNear(t, view.Z, 0, 1e-6, "view z")
}

func TestMatrix4x4PerspectiveOrtho(t *testing.T) {
	var p Matrix4x4
	p.ConstructorPerspective(2, 2, 1, 100)
	assertTrue(t, !FloatEqual(p.Raw[0], 0), "perspective")
	var o Matrix4x4
	o.ConstructorOrtho(10, 10, 0.1, 100)
	assertNear(t, o.Raw[0], 0.2, 1e-12, "ortho sx")
	var fov Matrix4x4
	fov.ConstructorPerspectiveFOV(90, 1, 1, 100)
	assertTrue(t, !FloatEqual(fov.Raw[5], 0), "fov")
}

func TestMatrix4x4DecomposeRecompose(t *testing.T) {
	pos := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	q := Quaternion{}
	q.Identity()
	scale := Vector4{X: 2, Y: 3, Z: 4, W: 1}
	var m Matrix4x4
	m.ConstructorTRS(&pos, &q, &scale)
	comps := m.Decompose(EULER_ANGLES)
	assertNear(t, comps[0].X, 1, 1e-9, "pos x")
	assertNear(t, comps[0].Y, 2, 1e-9, "pos y")
	assertNear(t, comps[0].Z, 3, 1e-9, "pos z")
	assertNear(t, comps[2].X, 2, 1e-9, "sx")
	assertNear(t, comps[2].Y, 3, 1e-9, "sy")
	assertNear(t, comps[2].Z, 4, 1e-9, "sz")

	var out Matrix4x4
	assertTrue(t, out.Recompose(comps, EULER_ANGLES), "recompose")
	assertNear(t, out.Raw[12], 1, 1e-9, "re tx")
	assertNear(t, out.GetScale().X, 2, 1e-9, "re sx")
}

func TestQuaternionAxisAngle(t *testing.T) {
	q := Quaternion{}
	axis := VECTOR4_Y_AXIS
	q.FromAxisAngle(&axis, math.Pi/2)
	v := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	r := q.RotateVector(&v)
	assertNear(t, r.X, 0, 1e-9, "rot x")
	assertNear(t, r.Y, 0, 1e-9, "rot y")
	assertNear(t, r.Z, -1, 1e-9, "rot z") // may be +1 or -1 depending on convention
}

func TestQuaternionSlerpLerp(t *testing.T) {
	a := Quaternion{}
	a.Identity()
	b := Quaternion{}
	axis := VECTOR4_Z_AXIS
	b.FromAxisAngle(&axis, math.Pi)
	mid := a.Slerp(&b, 0.5)
	assertNear(t, mid.Magnitude(), 1, 1e-9, "slerp unit")
	l := a.Lerp(&b, 0.5)
	assertNear(t, l.Magnitude(), 1, 1e-9, "lerp unit")
}

func TestQuaternionMatrixRoundtrip(t *testing.T) {
	q := Quaternion{}
	axis := VECTOR4_X_AXIS
	q.FromAxisAngle(&axis, 0.7)
	m := q.ToMatrix4x4()
	var q2 Quaternion
	q2.FromMatrix4x4(&m)
	// quaternions q and -q represent same rotation
	same := q.Equals(&q2) || (FloatEqual(q.X, -q2.X) && FloatEqual(q.Y, -q2.Y) && FloatEqual(q.Z, -q2.Z) && FloatEqual(q.W, -q2.W))
	assertTrue(t, same, "quat matrix roundtrip")
}

func TestQuaternionFromTo(t *testing.T) {
	from := VECTOR4_X_AXIS
	to := VECTOR4_Y_AXIS
	q := Quaternion{}
	q.FromToRotation(&from, &to)
	r := q.RotateVector(&from)
	assertNear(t, r.X, to.X, 1e-9, "fromto x")
	assertNear(t, r.Y, to.Y, 1e-9, "fromto y")
	assertNear(t, r.Z, to.Z, 1e-9, "fromto z")
}

func TestQuaternionInvert(t *testing.T) {
	q := Quaternion{}
	axis := VECTOR4_Y_AXIS
	q.FromAxisAngle(&axis, 1.2)
	inv := q.Inverted()
	id := q.Multiply(&inv)
	assertNear(t, id.X, 0, 1e-9, "inv x")
	assertNear(t, id.Y, 0, 1e-9, "inv y")
	assertNear(t, id.Z, 0, 1e-9, "inv z")
	assertNear(t, id.W, 1, 1e-9, "inv w")
}
