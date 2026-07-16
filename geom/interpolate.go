package geom

import "math"

// Remap 将 value 从 [inMin,inMax] 线性映射到 [outMin,outMax]。
func Remap(value, inMin, inMax, outMin, outMax float64) float64 {
	t := InverseLerp(inMin, inMax, value)
	return Lerp(outMin, outMax, t)
}

// Repeat 将 t 循环到 [0, length)。
func Repeat(t, length float64) float64 {
	if length <= 0 {
		return 0
	}
	return t - math.Floor(t/length)*length
}

// PingPong 在 [0, length] 上来回折返。
func PingPong(t, length float64) float64 {
	if length <= 0 {
		return 0
	}
	t = Repeat(t, length*2)
	if t > length {
		return 2*length - t
	}
	return t
}

// DeltaAngle 最短有符号角差（度），结果在 (-180, 180]。
func DeltaAngle(current, target float64) float64 {
	return NormalizeAngleDeg(target - current)
}

// LerpAngle 角度插值（度），沿最短弧。
func LerpAngle(a, b, t float64) float64 {
	return a + DeltaAngle(a, b)*t
}

// MoveTowards 向 target 移动，步长不超过 maxDelta。
func MoveTowards(current, target, maxDelta float64) float64 {
	if math.Abs(target-current) <= maxDelta {
		return target
	}
	return current + Sign(target-current)*maxDelta
}

// MoveTowardsAngle 角度版 MoveTowards（度）。
func MoveTowardsAngle(current, target, maxDelta float64) float64 {
	delta := DeltaAngle(current, target)
	if -maxDelta < delta && delta < maxDelta {
		return target
	}
	return MoveTowards(current, current+delta, maxDelta)
}

// Damp 指数阻尼逼近：equivalent to Lerp with t = 1-exp(-lambda*dt)。
func Damp(current, target, lambda, dt float64) float64 {
	return Lerp(current, target, 1-math.Exp(-lambda*dt))
}

// SmoothDamp 平滑阻尼（类似 Unity），currentVelocity 需跨帧保存。
func SmoothDamp(current, target float64, currentVelocity *float64, smoothTime, maxSpeed, dt float64) float64 {
	if smoothTime < SmallEpsilon {
		smoothTime = SmallEpsilon
	}
	omega := 2 / smoothTime
	x := omega * dt
	exp := 1 / (1 + x + 0.48*x*x + 0.235*x*x*x)
	change := current - target
	originalTo := target

	maxChange := maxSpeed * smoothTime
	change = Clamp(change, -maxChange, maxChange)
	target = current - change

	temp := (*currentVelocity + omega*change) * dt
	*currentVelocity = (*currentVelocity - omega*temp) * exp
	output := target + (change+temp)*exp

	if (originalTo-current > 0) == (output > originalTo) {
		output = originalTo
		*currentVelocity = (output - originalTo) / dt
	}
	return output
}

func MoveTowardsVector2(current, target *Vector2, maxDistance float64) Vector2 {
	d := Vector2{X: target.X - current.X, Y: target.Y - current.Y}
	dist := d.Length()
	if dist <= maxDistance || dist < Epsilon {
		return target.Clone()
	}
	s := maxDistance / dist
	return Vector2{X: current.X + d.X*s, Y: current.Y + d.Y*s}
}

func MoveTowardsVector4(current, target *Vector4, maxDistance float64) Vector4 {
	d := Vector4{X: target.X - current.X, Y: target.Y - current.Y, Z: target.Z - current.Z, W: 1}
	dist := d.Length()
	if dist <= maxDistance || dist < Epsilon {
		return target.Clone()
	}
	s := maxDistance / dist
	return Vector4{X: current.X + d.X*s, Y: current.Y + d.Y*s, Z: current.Z + d.Z*s, W: current.W}
}

func LerpVector2(a, b *Vector2, t float64) Vector2 {
	return Vector2Lerp(a, b, t)
}

func LerpVector4(a, b *Vector4, t float64) Vector4 {
	return Vector4Lerp(a, b, t)
}

func DampVector2(current, target *Vector2, lambda, dt float64) Vector2 {
	t := 1 - math.Exp(-lambda*dt)
	return Vector2Lerp(current, target, t)
}

func DampVector4(current, target *Vector4, lambda, dt float64) Vector4 {
	t := 1 - math.Exp(-lambda*dt)
	return Vector4Lerp(current, target, t)
}

// ---- 缓动函数 t∈[0,1] ----

func EaseLinear(t float64) float64 { return Saturate(t) }

func EaseInQuad(t float64) float64 {
	t = Saturate(t)
	return t * t
}

func EaseOutQuad(t float64) float64 {
	t = Saturate(t)
	return t * (2 - t)
}

func EaseInOutQuad(t float64) float64 {
	t = Saturate(t)
	if t < 0.5 {
		return 2 * t * t
	}
	return -1 + (4-2*t)*t
}

func EaseInCubic(t float64) float64 {
	t = Saturate(t)
	return t * t * t
}

func EaseOutCubic(t float64) float64 {
	t = Saturate(t)
	t1 := t - 1
	return t1*t1*t1 + 1
}

func EaseInOutCubic(t float64) float64 {
	t = Saturate(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	return (t-1)*(2*t-2)*(2*t-2) + 1
}

func EaseInSine(t float64) float64 {
	t = Saturate(t)
	return 1 - math.Cos(t*HalfPi)
}

func EaseOutSine(t float64) float64 {
	t = Saturate(t)
	return math.Sin(t * HalfPi)
}

func EaseInOutSine(t float64) float64 {
	t = Saturate(t)
	return -(math.Cos(Pi*t) - 1) / 2
}
