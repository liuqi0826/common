package geom

import (
	"math"
	"testing"
)

func assertNear(t *testing.T, got, want, eps float64, name string) {
	t.Helper()
	if math.Abs(got-want) > eps {
		t.Fatalf("%s: got %v, want %v (eps=%v)", name, got, want, eps)
	}
}

func assertTrue(t *testing.T, cond bool, msg string) {
	t.Helper()
	if !cond {
		t.Fatal(msg)
	}
}

func assertFalse(t *testing.T, cond bool, msg string) {
	t.Helper()
	if cond {
		t.Fatal(msg)
	}
}

func assertVec4Near(t *testing.T, got, want *Vector4, eps float64, name string) {
	t.Helper()
	assertNear(t, got.X, want.X, eps, name+".X")
	assertNear(t, got.Y, want.Y, eps, name+".Y")
	assertNear(t, got.Z, want.Z, eps, name+".Z")
}

func assertVec2Near(t *testing.T, got, want *Vector2, eps float64, name string) {
	t.Helper()
	assertNear(t, got.X, want.X, eps, name+".X")
	assertNear(t, got.Y, want.Y, eps, name+".Y")
}

func TestFloatEqual(t *testing.T) {
	assertTrue(t, FloatEqual(1.0, 1.0+1e-10), "should be equal within epsilon")
	assertTrue(t, !FloatEqual(1.0, 1.1), "should not be equal")
	assertTrue(t, FloatEqualEpsilon(1, 1.001, 0.01), "eps")
	assertTrue(t, AlmostEqual(1, 1+1e-10), "almost equal")
}

func TestClampLerpSmoothStep(t *testing.T) {
	assertNear(t, Clamp(5, 0, 3), 3, 1e-12, "clamp high")
	assertNear(t, Clamp(-1, 0, 3), 0, 1e-12, "clamp low")
	assertNear(t, Clamp(2, 3, 0), 2, 1e-12, "clamp swapped bounds")
	assertNear(t, Lerp(0, 10, 0.5), 5, 1e-12, "lerp")
	assertNear(t, InverseLerp(0, 10, 5), 0.5, 1e-12, "inverse lerp")
	assertNear(t, SmoothStep(0, 1, 0), 0, 1e-12, "smooth 0")
	assertNear(t, SmoothStep(0, 1, 1), 1, 1e-12, "smooth 1")
	assertNear(t, SmoothStep(0, 1, 0.5), 0.5, 1e-12, "smoothstep mid")
	assertNear(t, Saturate(1.5), 1, 1e-12, "saturate")
	assertNear(t, Sign(-3), -1, 1e-12, "sign")
	assertNear(t, Abs(-2.5), 2.5, 1e-12, "abs")
	assertNear(t, Sqrt(9), 3, 1e-9, "sqrt")
}

func TestDegRad(t *testing.T) {
	assertNear(t, DegToRad(180), math.Pi, 1e-12, "deg2rad")
	assertNear(t, RadToDeg(math.Pi), 180, 1e-12, "rad2deg")
}

func TestMinMax(t *testing.T) {
	assertNear(t, Min(2, 5), 2, 0, "min")
	assertNear(t, Max(2, 5), 5, 0, "max")
}
