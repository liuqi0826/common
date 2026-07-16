//go:build goexperiment.simd && amd64

package geom

import "simd/archsimd"

func init() {
	simdAvailable = true
	if archsimd.X86.AVX2() {
		simdActive = true
		matrix4MulFn = matrix4MulAVX2
		matrix4TransformVecFn = matrix4TransformVecAVX2
		vector4AddFn = vector4AddAVX2
		vector4SubFn = vector4SubAVX2
		vector4ScaleFn = vector4ScaleAVX2
	}
}

func matrix4MulAVX2(out, a, b *[16]float64) {
	b0 := archsimd.LoadFloat64x4Slice(b[0:4])
	b1 := archsimd.LoadFloat64x4Slice(b[4:8])
	b2 := archsimd.LoadFloat64x4Slice(b[8:12])
	b3 := archsimd.LoadFloat64x4Slice(b[12:16])
	for i := 0; i < 4; i++ {
		base := i * 4
		r := archsimd.BroadcastFloat64x4(a[base]).Mul(b0).
			Add(archsimd.BroadcastFloat64x4(a[base+1]).Mul(b1)).
			Add(archsimd.BroadcastFloat64x4(a[base+2]).Mul(b2)).
			Add(archsimd.BroadcastFloat64x4(a[base+3]).Mul(b3))
		r.StoreSlice(out[base : base+4])
	}
}

func matrix4TransformVecAVX2(m *[16]float64, v *Vector4, out *Vector4) {
	c0 := archsimd.LoadFloat64x4Slice(m[0:4])
	c1 := archsimd.LoadFloat64x4Slice(m[4:8])
	c2 := archsimd.LoadFloat64x4Slice(m[8:12])
	c3 := archsimd.LoadFloat64x4Slice(m[12:16])
	r := archsimd.BroadcastFloat64x4(v.X).Mul(c0).
		Add(archsimd.BroadcastFloat64x4(v.Y).Mul(c1)).
		Add(archsimd.BroadcastFloat64x4(v.Z).Mul(c2)).
		Add(c3)
	var tmp [4]float64
	r.Store(&tmp)
	out.X, out.Y, out.Z, out.W = tmp[0], tmp[1], tmp[2], tmp[3]
	if out.W != 1 {
		if out.W != 0 {
			inv := 1.0 / out.W
			out.X *= inv
			out.Y *= inv
			out.Z *= inv
			out.W = 1.0
		} else {
			out.W = 1.0
		}
	}
}

func vector4AddAVX2(a, b, out *Vector4) {
	tmpA := [4]float64{a.X, a.Y, a.Z, a.W}
	va := archsimd.LoadFloat64x4(&tmpA)
	tmpB := [4]float64{b.X, b.Y, b.Z, 0}
	vb := archsimd.LoadFloat64x4(&tmpB)
	r := va.Add(vb)
	var tmp [4]float64
	r.Store(&tmp)
	out.X, out.Y, out.Z, out.W = tmp[0], tmp[1], tmp[2], a.W
}

func vector4SubAVX2(a, b, out *Vector4) {
	tmpA := [4]float64{a.X, a.Y, a.Z, a.W}
	va := archsimd.LoadFloat64x4(&tmpA)
	tmpB := [4]float64{b.X, b.Y, b.Z, 0}
	vb := archsimd.LoadFloat64x4(&tmpB)
	r := va.Sub(vb)
	var tmp [4]float64
	r.Store(&tmp)
	out.X, out.Y, out.Z, out.W = tmp[0], tmp[1], tmp[2], a.W
}

func vector4ScaleAVX2(a *Vector4, s float64, out *Vector4) {
	tmpA := [4]float64{a.X, a.Y, a.Z, 0}
	va := archsimd.LoadFloat64x4(&tmpA)
	r := va.Mul(archsimd.BroadcastFloat64x4(s))
	var tmp [4]float64
	r.Store(&tmp)
	out.X, out.Y, out.Z, out.W = tmp[0], tmp[1], tmp[2], a.W
}
