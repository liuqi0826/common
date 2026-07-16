package geom

import (
	"math"
)

// 弧度至角度
const RADIANS_TO_DEGREES float64 = float64(180 / math.Pi)

// 角度至弧度
const DEGREES_TO_RADIANS float64 = float64(math.Pi / 180)

const CONST_2_PI float64 = math.Pi * 2.0
const CONST_PI_Over_2 float64 = math.Pi / 2.0
const CONST_1_Over_PI float64 = 1.0 / math.Pi
const CONST_PI_Over_180 float64 = math.Pi / 180.0
const CONST_180_Over_PI float64 = 180.0 / math.Pi

// ---- 数学常量表 ----

const Pi float64 = math.Pi
const Tau float64 = math.Pi * 2.0
const HalfPi float64 = math.Pi / 2.0
const QuarterPi float64 = math.Pi / 4.0
const E float64 = math.E
const Ln2 float64 = math.Ln2
const Ln10 float64 = math.Ln10
const Sqrt2 float64 = math.Sqrt2
const Sqrt3 float64 = 1.7320508075688772
const SqrtHalf float64 = math.Sqrt2 / 2.0
const GoldenRatio float64 = 1.618033988749895
const Deg2Rad float64 = math.Pi / 180.0
const Rad2Deg float64 = 180.0 / math.Pi

const Epsilon float64 = 1e-8
const EpsilonSqr float64 = 1e-16
const LargeEpsilon float64 = 1e-4
const SmallEpsilon float64 = 1e-12

var Infinity = math.Inf(1)
var NegativeInfinity = math.Inf(-1)
var NaN = math.NaN()

const AXIS_ANGLE string = "axisAngle"
const QUATERNION string = "quaternion"
const EULER_ANGLES string = "eulerAngles"

const ALIGN_ANY string = "alignAny"
const ALIGN_XY_AXIS string = "alignXYAxis"
const ALIGN_YZ_AXIS string = "alignYZAxis"
const ALIGN_XZ_AXIS string = "alignXZAxis"

const FRONT string = "front"
const BACK string = "back"
const INTERSECT string = "intersect"

// 欧拉角旋转顺序（intrinsic / 与 three.js 一致）
const EulerOrderXYZ string = "XYZ"
const EulerOrderYXZ string = "YXZ"
const EulerOrderZXY string = "ZXY"
const EulerOrderZYX string = "ZYX"
const EulerOrderYZX string = "YZX"
const EulerOrderXZY string = "XZY"

// 视锥体面索引
const FrustumLeft int = 0
const FrustumRight int = 1
const FrustumBottom int = 2
const FrustumTop int = 3
const FrustumNear int = 4
const FrustumFar int = 5

func FloatEqual(f0 float64, f1 float64) bool {
	return math.Abs(f0-f1) < Epsilon
}

func FloatEqualEpsilon(f0 float64, f1 float64, epsilon float64) bool {
	return math.Abs(f0-f1) < epsilon
}

func AlmostZero(v float64) bool {
	return math.Abs(v) < Epsilon
}

func AlmostEqual(a, b float64) bool {
	return FloatEqual(a, b)
}

func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func Clamp(value float64, min_inclusive float64, max_inclusive float64) float64 {
	if min_inclusive > max_inclusive {
		min_inclusive, max_inclusive = max_inclusive, min_inclusive
	}
	if value < min_inclusive {
		return min_inclusive
	}
	if value > max_inclusive {
		return max_inclusive
	}
	return value
}

func Lerp(a float64, b float64, t float64) float64 {
	return a + (b-a)*t
}

func InverseLerp(a float64, b float64, value float64) float64 {
	if FloatEqual(a, b) {
		return 0
	}
	return (value - a) / (b - a)
}

func SmoothStep(edge0 float64, edge1 float64, x float64) float64 {
	t := Clamp((x-edge0)/(edge1-edge0), 0.0, 1.0)
	return t * t * (3.0 - 2.0*t)
}

func Min(a float64, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func Max(a float64, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func Abs(v float64) float64 {
	return math.Abs(v)
}

func Sign(v float64) float64 {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func Saturate(v float64) float64 {
	return Clamp(v, 0.0, 1.0)
}

func DegToRad(degrees float64) float64 {
	return degrees * DEGREES_TO_RADIANS
}

func RadToDeg(radians float64) float64 {
	return radians * RADIANS_TO_DEGREES
}

// NormalizeAngleDeg 将角度归一化到 (-180, 180]。
func NormalizeAngleDeg(degrees float64) float64 {
	degrees = math.Mod(degrees+180, 360)
	if degrees < 0 {
		degrees += 360
	}
	return degrees - 180
}

// NormalizeAngleRad 将弧度归一化到 (-π, π]。
func NormalizeAngleRad(radians float64) float64 {
	radians = math.Mod(radians+Pi, Tau)
	if radians < 0 {
		radians += Tau
	}
	return radians - Pi
}

func Sqrt(x float64) float64 {
	var z float64 = 1.0
	for {
		var tmp float64 = z - (z*z-x)/(2*z)
		if tmp == z || math.Abs(tmp-z) < 0.000000000001 {
			break
		}
		z = tmp
	}
	return z
}
