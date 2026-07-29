package geom

import "testing"

func TestSIMDScalarPath(t *testing.T) {
	var a Matrix4x4
	a.ConstructorTranslation(1, 2, 3)
	var b Matrix4x4
	b.ConstructorScale(2, 2, 2)
	a.Append(&b)
	v := Vector4{X: 1, Y: 1, Z: 1, W: 1}
	out := a.TransformVector(&v)
	// Append 约定：T.Append(S) 等价于先平移再缩放 → (2,3,4)*2
	assertNear(t, out.X, 4, 1e-9, "tx")
	assertNear(t, out.Y, 6, 1e-9, "ty")
	assertNear(t, out.Z, 8, 1e-9, "tz")

	p := Vector4{X: 1, Y: 2, Z: 3, W: 1}
	q := Vector4{X: 4, Y: 5, Z: 6, W: 1}
	p.Add(&q)
	assertNear(t, p.X, 5, 1e-12, "add")
	p.Subtract(&q)
	assertNear(t, p.X, 1, 1e-12, "sub")
	p.Multiply(2)
	assertNear(t, p.X, 2, 1e-12, "mul")
}

func TestSIMDMatrixMulMatches(t *testing.T) {
	var m1 Matrix4x4
	m1.ConstructorTranslation(1, 0, 0)
	var m2 Matrix4x4
	m2.ConstructorScale(2, 3, 4)
	left := m1.Clone()
	left.Append(&m2)

	var out [16]float64
	a := m1.Raw
	b := m2.Raw
	matrix4MulScalar(&out, &a, &b)
	for i := 0; i < 16; i++ {
		assertNear(t, left.Raw[i], out[i], 1e-12, "mul")
	}

	// 分发函数与标量一致
	var out2 [16]float64
	matrix4Mul(&out2, &a, &b)
	for i := 0; i < 16; i++ {
		assertNear(t, out[i], out2[i], 1e-12, "dispatch")
	}
}

func TestSIMDStatusAPI(t *testing.T) {
	_ = SIMDAvailable()
	_ = SIMDActive()
	t.Logf("SIMDAvailable=%v SIMDActive=%v", SIMDAvailable(), SIMDActive())
}
