package geom

import "math"

// ---- 自由函数：Bezier / Hermite / Catmull-Rom ----

func BezierQuadratic2(p0, p1, p2 *Vector2, t float64) Vector2 {
	u := 1 - t
	return Vector2{
		X: u*u*p0.X + 2*u*t*p1.X + t*t*p2.X,
		Y: u*u*p0.Y + 2*u*t*p1.Y + t*t*p2.Y,
	}
}

func BezierCubic2(p0, p1, p2, p3 *Vector2, t float64) Vector2 {
	u := 1 - t
	uu, tt := u*u, t*t
	return Vector2{
		X: uu*u*p0.X + 3*uu*t*p1.X + 3*u*tt*p2.X + tt*t*p3.X,
		Y: uu*u*p0.Y + 3*uu*t*p1.Y + 3*u*tt*p2.Y + tt*t*p3.Y,
	}
}

func BezierQuadratic3(p0, p1, p2 *Vector4, t float64) Vector4 {
	u := 1 - t
	return Vector4{
		X: u*u*p0.X + 2*u*t*p1.X + t*t*p2.X,
		Y: u*u*p0.Y + 2*u*t*p1.Y + t*t*p2.Y,
		Z: u*u*p0.Z + 2*u*t*p1.Z + t*t*p2.Z,
		W: 1,
	}
}

func BezierCubic3(p0, p1, p2, p3 *Vector4, t float64) Vector4 {
	u := 1 - t
	uu, tt := u*u, t*t
	return Vector4{
		X: uu*u*p0.X + 3*uu*t*p1.X + 3*u*tt*p2.X + tt*t*p3.X,
		Y: uu*u*p0.Y + 3*uu*t*p1.Y + 3*u*tt*p2.Y + tt*t*p3.Y,
		Z: uu*u*p0.Z + 3*uu*t*p1.Z + 3*u*tt*p2.Z + tt*t*p3.Z,
		W: 1,
	}
}

func Hermite2(p0, m0, p1, m1 *Vector2, t float64) Vector2 {
	t2 := t * t
	t3 := t2 * t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	return Vector2{
		X: h00*p0.X + h10*m0.X + h01*p1.X + h11*m1.X,
		Y: h00*p0.Y + h10*m0.Y + h01*p1.Y + h11*m1.Y,
	}
}

func Hermite3(p0, m0, p1, m1 *Vector4, t float64) Vector4 {
	t2 := t * t
	t3 := t2 * t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	return Vector4{
		X: h00*p0.X + h10*m0.X + h01*p1.X + h11*m1.X,
		Y: h00*p0.Y + h10*m0.Y + h01*p1.Y + h11*m1.Y,
		Z: h00*p0.Z + h10*m0.Z + h01*p1.Z + h11*m1.Z,
		W: 1,
	}
}

func CatmullRom2(p0, p1, p2, p3 *Vector2, t float64) Vector2 {
	t2 := t * t
	t3 := t2 * t
	return Vector2{
		X: 0.5 * ((2 * p1.X) + (-p0.X+p2.X)*t + (2*p0.X-5*p1.X+4*p2.X-p3.X)*t2 + (-p0.X+3*p1.X-3*p2.X+p3.X)*t3),
		Y: 0.5 * ((2 * p1.Y) + (-p0.Y+p2.Y)*t + (2*p0.Y-5*p1.Y+4*p2.Y-p3.Y)*t2 + (-p0.Y+3*p1.Y-3*p2.Y+p3.Y)*t3),
	}
}

func CatmullRom3(p0, p1, p2, p3 *Vector4, t float64) Vector4 {
	t2 := t * t
	t3 := t2 * t
	return Vector4{
		X: 0.5 * ((2 * p1.X) + (-p0.X+p2.X)*t + (2*p0.X-5*p1.X+4*p2.X-p3.X)*t2 + (-p0.X+3*p1.X-3*p2.X+p3.X)*t3),
		Y: 0.5 * ((2 * p1.Y) + (-p0.Y+p2.Y)*t + (2*p0.Y-5*p1.Y+4*p2.Y-p3.Y)*t2 + (-p0.Y+3*p1.Y-3*p2.Y+p3.Y)*t3),
		Z: 0.5 * ((2 * p1.Z) + (-p0.Z+p2.Z)*t + (2*p0.Z-5*p1.Z+4*p2.Z-p3.Z)*t2 + (-p0.Z+3*p1.Z-3*p2.Z+p3.Z)*t3),
		W: 1,
	}
}

// ---- 曲线对象 ----

type BezierCubic2D struct {
	P0, P1, P2, P3 Vector2
}

func (this *BezierCubic2D) Set(p0, p1, p2, p3 *Vector2) *BezierCubic2D {
	this.P0, this.P1, this.P2, this.P3 = p0.Clone(), p1.Clone(), p2.Clone(), p3.Clone()
	return this
}

func (this *BezierCubic2D) Evaluate(t float64) Vector2 {
	return BezierCubic2(&this.P0, &this.P1, &this.P2, &this.P3, t)
}

func (this *BezierCubic2D) Derivative(t float64) Vector2 {
	u := 1 - t
	return Vector2{
		X: 3*u*u*(this.P1.X-this.P0.X) + 6*u*t*(this.P2.X-this.P1.X) + 3*t*t*(this.P3.X-this.P2.X),
		Y: 3*u*u*(this.P1.Y-this.P0.Y) + 6*u*t*(this.P2.Y-this.P1.Y) + 3*t*t*(this.P3.Y-this.P2.Y),
	}
}

func (this *BezierCubic2D) ApproximateLength(segments int) float64 {
	if segments < 1 {
		segments = 1
	}
	sum := 0.0
	prev := this.Evaluate(0)
	for i := 1; i <= segments; i++ {
		p := this.Evaluate(float64(i) / float64(segments))
		sum += Vector2Distance(&prev, &p)
		prev = p
	}
	return sum
}

type BezierCubic3D struct {
	P0, P1, P2, P3 Vector4
}

func (this *BezierCubic3D) Set(p0, p1, p2, p3 *Vector4) *BezierCubic3D {
	this.P0, this.P1, this.P2, this.P3 = p0.Clone(), p1.Clone(), p2.Clone(), p3.Clone()
	return this
}

func (this *BezierCubic3D) Evaluate(t float64) Vector4 {
	return BezierCubic3(&this.P0, &this.P1, &this.P2, &this.P3, t)
}

func (this *BezierCubic3D) Derivative(t float64) Vector4 {
	u := 1 - t
	return Vector4{
		X: 3*u*u*(this.P1.X-this.P0.X) + 6*u*t*(this.P2.X-this.P1.X) + 3*t*t*(this.P3.X-this.P2.X),
		Y: 3*u*u*(this.P1.Y-this.P0.Y) + 6*u*t*(this.P2.Y-this.P1.Y) + 3*t*t*(this.P3.Y-this.P2.Y),
		Z: 3*u*u*(this.P1.Z-this.P0.Z) + 6*u*t*(this.P2.Z-this.P1.Z) + 3*t*t*(this.P3.Z-this.P2.Z),
		W: 1,
	}
}

func (this *BezierCubic3D) ApproximateLength(segments int) float64 {
	if segments < 1 {
		segments = 1
	}
	sum := 0.0
	prev := this.Evaluate(0)
	for i := 1; i <= segments; i++ {
		p := this.Evaluate(float64(i) / float64(segments))
		sum += Vector4Distance(&prev, &p)
		prev = p
	}
	return sum
}

// CatmullRomSpline2D 过点样条；t∈[0,1] 映射整条曲线。Closed 时首尾衔接。
type CatmullRomSpline2D struct {
	Points []Vector2
	Closed bool
}

func (this *CatmullRomSpline2D) Set(points []Vector2, closed bool) *CatmullRomSpline2D {
	this.Points = make([]Vector2, len(points))
	for i := range points {
		this.Points[i] = points[i].Clone()
	}
	this.Closed = closed
	return this
}

func (this *CatmullRomSpline2D) Count() int {
	return len(this.Points)
}

func (this *CatmullRomSpline2D) Evaluate(t float64) Vector2 {
	n := len(this.Points)
	if n == 0 {
		return Vector2{}
	}
	if n == 1 {
		return this.Points[0].Clone()
	}
	t = Saturate(t)
	segments := n - 1
	if this.Closed {
		segments = n
	}
	ft := t * float64(segments)
	i := int(math.Floor(ft))
	if i >= segments {
		i = segments - 1
	}
	localT := ft - float64(i)
	p0 := this.splinePoint2(i - 1)
	p1 := this.splinePoint2(i)
	p2 := this.splinePoint2(i + 1)
	p3 := this.splinePoint2(i + 2)
	return CatmullRom2(&p0, &p1, &p2, &p3, localT)
}

func (this *CatmullRomSpline2D) splinePoint2(i int) Vector2 {
	n := len(this.Points)
	if this.Closed {
		i = ((i % n) + n) % n
		return this.Points[i]
	}
	if i < 0 {
		return this.Points[0]
	}
	if i >= n {
		return this.Points[n-1]
	}
	return this.Points[i]
}

func (this *CatmullRomSpline2D) ApproximateLength(segments int) float64 {
	if segments < 1 {
		segments = 1
	}
	sum := 0.0
	prev := this.Evaluate(0)
	for i := 1; i <= segments; i++ {
		p := this.Evaluate(float64(i) / float64(segments))
		sum += Vector2Distance(&prev, &p)
		prev = p
	}
	return sum
}

type CatmullRomSpline3D struct {
	Points []Vector4
	Closed bool
}

func (this *CatmullRomSpline3D) Set(points []Vector4, closed bool) *CatmullRomSpline3D {
	this.Points = make([]Vector4, len(points))
	for i := range points {
		this.Points[i] = points[i].Clone()
	}
	this.Closed = closed
	return this
}

func (this *CatmullRomSpline3D) Count() int {
	return len(this.Points)
}

func (this *CatmullRomSpline3D) Evaluate(t float64) Vector4 {
	n := len(this.Points)
	if n == 0 {
		return Vector4{W: 1}
	}
	if n == 1 {
		return this.Points[0].Clone()
	}
	t = Saturate(t)
	segments := n - 1
	if this.Closed {
		segments = n
	}
	ft := t * float64(segments)
	i := int(math.Floor(ft))
	if i >= segments {
		i = segments - 1
	}
	localT := ft - float64(i)
	p0 := this.splinePoint3(i - 1)
	p1 := this.splinePoint3(i)
	p2 := this.splinePoint3(i + 1)
	p3 := this.splinePoint3(i + 2)
	return CatmullRom3(&p0, &p1, &p2, &p3, localT)
}

func (this *CatmullRomSpline3D) splinePoint3(i int) Vector4 {
	n := len(this.Points)
	if this.Closed {
		i = ((i % n) + n) % n
		return this.Points[i]
	}
	if i < 0 {
		return this.Points[0]
	}
	if i >= n {
		return this.Points[n-1]
	}
	return this.Points[i]
}

func (this *CatmullRomSpline3D) ApproximateLength(segments int) float64 {
	if segments < 1 {
		segments = 1
	}
	sum := 0.0
	prev := this.Evaluate(0)
	for i := 1; i <= segments; i++ {
		p := this.Evaluate(float64(i) / float64(segments))
		sum += Vector4Distance(&prev, &p)
		prev = p
	}
	return sum
}
