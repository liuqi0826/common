package geom

// SIMD 加速采用条件编译 + 运行时 CPU 特性检测：
//
//   GOEXPERIMENT=simd go test ./...   # amd64 上若 CPU 支持 AVX2 则启用
//   go test ./...                    # 纯标量路径（默认）
//
// 公开 API 保持不变；Matrix4x4.Append/Prepend/Transform* 与部分 Vector4 运算会按条件走 SIMD。

// SIMDActive 报告当前进程是否启用了 SIMD 加速路径。
func SIMDActive() bool {
	return simdActive
}

// SIMDAvailable 报告本构建是否包含 SIMD 实现（尚需运行时 CPU 支持才会 Active）。
func SIMDAvailable() bool {
	return simdAvailable
}

var (
	simdActive    bool
	simdAvailable bool

	matrix4MulFn          = matrix4MulScalar
	matrix4TransformVecFn = matrix4TransformVecScalar
	vector4AddFn          = vector4AddScalar
	vector4SubFn          = vector4SubScalar
	vector4ScaleFn        = vector4ScaleScalar
)

// matrix4Mul：C = A * B（与 Append 相同的行主序乘法约定）。
func matrix4Mul(out, a, b *[16]float64) {
	matrix4MulFn(out, a, b)
}

func matrix4MulScalar(out, a, b *[16]float64) {
	out[0] = a[0]*b[0] + a[1]*b[4] + a[2]*b[8] + a[3]*b[12]
	out[1] = a[0]*b[1] + a[1]*b[5] + a[2]*b[9] + a[3]*b[13]
	out[2] = a[0]*b[2] + a[1]*b[6] + a[2]*b[10] + a[3]*b[14]
	out[3] = a[0]*b[3] + a[1]*b[7] + a[2]*b[11] + a[3]*b[15]
	out[4] = a[4]*b[0] + a[5]*b[4] + a[6]*b[8] + a[7]*b[12]
	out[5] = a[4]*b[1] + a[5]*b[5] + a[6]*b[9] + a[7]*b[13]
	out[6] = a[4]*b[2] + a[5]*b[6] + a[6]*b[10] + a[7]*b[14]
	out[7] = a[4]*b[3] + a[5]*b[7] + a[6]*b[11] + a[7]*b[15]
	out[8] = a[8]*b[0] + a[9]*b[4] + a[10]*b[8] + a[11]*b[12]
	out[9] = a[8]*b[1] + a[9]*b[5] + a[10]*b[9] + a[11]*b[13]
	out[10] = a[8]*b[2] + a[9]*b[6] + a[10]*b[10] + a[11]*b[14]
	out[11] = a[8]*b[3] + a[9]*b[7] + a[10]*b[11] + a[11]*b[15]
	out[12] = a[12]*b[0] + a[13]*b[4] + a[14]*b[8] + a[15]*b[12]
	out[13] = a[12]*b[1] + a[13]*b[5] + a[14]*b[9] + a[15]*b[13]
	out[14] = a[12]*b[2] + a[13]*b[6] + a[14]*b[10] + a[15]*b[14]
	out[15] = a[12]*b[3] + a[13]*b[7] + a[14]*b[11] + a[15]*b[15]
}

func matrix4TransformVecScalar(m *[16]float64, v *Vector4, out *Vector4) {
	out.X = v.X*m[0] + v.Y*m[4] + v.Z*m[8] + m[12]
	out.Y = v.X*m[1] + v.Y*m[5] + v.Z*m[9] + m[13]
	out.Z = v.X*m[2] + v.Y*m[6] + v.Z*m[10] + m[14]
	out.W = v.X*m[3] + v.Y*m[7] + v.Z*m[11] + m[15]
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

func vector4AddScalar(a, b, out *Vector4) {
	out.X = a.X + b.X
	out.Y = a.Y + b.Y
	out.Z = a.Z + b.Z
	out.W = a.W
}

func vector4SubScalar(a, b, out *Vector4) {
	out.X = a.X - b.X
	out.Y = a.Y - b.Y
	out.Z = a.Z - b.Z
	out.W = a.W
}

func vector4ScaleScalar(a *Vector4, s float64, out *Vector4) {
	out.X = a.X * s
	out.Y = a.Y * s
	out.Z = a.Z * s
	out.W = a.W
}
