package geom

import (
	"math"
	"testing"
)

func TestTransform2DUpdate(t *testing.T) {
	var tr Transform2D
	tr.Constructor()
	tr.SetPosition(10, 20)
	tr.SetRotation(math.Pi / 2)
	tr.SetScale(2, 2)
	tr.Update(nil)

	local := tr.GetLocalTransform()
	p := Vector2{X: 1, Y: 0}
	out := local.TransformPoint(&p)
	// scale then rotate 90° then translate: (2,0)->(0,2)->(10,22)
	assertNear(t, out.X, 10, 1e-9, "x")
	assertNear(t, out.Y, 22, 1e-9, "y")

	gpos := tr.GetGlobalPosition()
	assertNear(t, gpos.X, 10, 1e-9, "gpos x")
	assertNear(t, gpos.Y, 20, 1e-9, "gpos y")
}

func TestTransform2DParent(t *testing.T) {
	var child Transform2D
	child.Constructor()
	child.SetPosition(1, 0)
	child.Update(nil)

	var parent Matrix3x3
	parent.ConstructorTranslation(5, 5)
	child.Update(&parent)
	gp := child.GetGlobalPosition()
	assertNear(t, gp.X, 6, 1e-9, "parented x")
	assertNear(t, gp.Y, 5, 1e-9, "parented y")
}

func TestTransform2DIdentity(t *testing.T) {
	var tr Transform2D
	tr.Constructor()
	tr.SetPosition(3, 4)
	tr.Identity()
	tr.Update(nil)
	assertNear(t, tr.X, 0, 0, "reset x")
	assertNear(t, tr.ScaleX, 1, 0, "reset sx")
}

func TestTransform3DUpdateEuler(t *testing.T) {
	var tr Transform3D
	tr.Constructor()
	tr.SetPosition(1, 2, 3)
	tr.SetScale(2, 2, 2)
	tr.SetEulerAngles(0, 0, 0)
	tr.Update(nil)

	p := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	out := tr.GetLocalTransform().TransformVector(&p)
	assertNear(t, out.X, 3, 1e-9, "scaled+translated x")
	assertNear(t, out.Y, 2, 1e-9, "y")
	assertNear(t, out.Z, 3, 1e-9, "z")
}

func TestTransform3DQuaternion(t *testing.T) {
	var tr Transform3D
	tr.Constructor()
	q := Quaternion{}
	axis := VECTOR4_Y_AXIS
	q.FromAxisAngle(&axis, math.Pi/2)
	tr.SetQuaternion(q.X, q.Y, q.Z, q.W)
	tr.SetScale(1, 1, 1)
	tr.Update(nil)

	p := Vector4{X: 1, Y: 0, Z: 0, W: 1}
	out := tr.TransformPoint(&p)
	assertNear(t, out.X, 0, 1e-9, "rot x")
	assertNear(t, out.Z, -1, 1e-9, "rot z")
}

func TestTransform3DTranslateIdentity(t *testing.T) {
	var tr Transform3D
	tr.Constructor()
	tr.Translate(1, 2, 3)
	assertNear(t, tr.X, 1, 0, "tx")
	tr.Identity()
	assertNear(t, tr.X, 0, 0, "id x")
	assertNear(t, tr.ScaleY, 1, 0, "id sy")
}
