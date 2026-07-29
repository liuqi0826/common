package geom

import "math"

// Line3 三维线段（有限），与 LineSegment 为同一类型别名。
type Line3 struct {
	Start Vector4
	End   Vector4
}

// LineSegment 线段别名。
type LineSegment = Line3

func (this *Line3) Constructor(start, end *Vector4) {
	this.Start = start.Clone()
	this.End = end.Clone()
}

func (this *Line3) Set(start, end *Vector4) *Line3 {
	this.Start = start.Clone()
	this.End = end.Clone()
	return this
}

func (this *Line3) Clone() Line3 {
	return Line3{Start: this.Start.Clone(), End: this.End.Clone()}
}

func (this *Line3) CopyFrom(line *Line3) *Line3 {
	this.Start = line.Start.Clone()
	this.End = line.End.Clone()
	return this
}

func (this *Line3) Equals(line *Line3) bool {
	return this.Start.Equals(&line.Start) && this.End.Equals(&line.End)
}

func (this *Line3) Delta() Vector4 {
	return Vector4{
		X: this.End.X - this.Start.X,
		Y: this.End.Y - this.Start.Y,
		Z: this.End.Z - this.Start.Z,
		W: 1,
	}
}

func (this *Line3) Length() float64 {
	return Vector4Distance(&this.Start, &this.End)
}

func (this *Line3) LengthSquared() float64 {
	return Vector4DistanceSquared(&this.Start, &this.End)
}

func (this *Line3) GetCenter() Vector4 {
	return Vector4{
		X: (this.Start.X + this.End.X) * 0.5,
		Y: (this.Start.Y + this.End.Y) * 0.5,
		Z: (this.Start.Z + this.End.Z) * 0.5,
		W: 1,
	}
}

// At 参数 t 得到线段上的点（t=0 为 Start，t=1 为 End）。
func (this *Line3) At(t float64) Vector4 {
	d := this.Delta()
	return Vector4{
		X: this.Start.X + d.X*t,
		Y: this.Start.Y + d.Y*t,
		Z: this.Start.Z + d.Z*t,
		W: 1,
	}
}

// ClosestPointToPointParameter 返回最近点参数；clampToLine 为 true 时钳到 [0,1]。
func (this *Line3) ClosestPointToPointParameter(point *Vector4, clampToLine bool) float64 {
	startP := Vector4{
		X: point.X - this.Start.X,
		Y: point.Y - this.Start.Y,
		Z: point.Z - this.Start.Z,
		W: 1,
	}
	d := this.Delta()
	denom := d.LengthSquared()
	if denom == 0 {
		return 0
	}
	t := startP.DotProduct(&d) / denom
	if clampToLine {
		t = Clamp(t, 0, 1)
	}
	return t
}

func (this *Line3) ClosestPointToPoint(point *Vector4, clampToLine bool) Vector4 {
	t := this.ClosestPointToPointParameter(point, clampToLine)
	return this.At(t)
}

func (this *Line3) DistanceToPoint(point *Vector4) float64 {
	closest := this.ClosestPointToPoint(point, true)
	return Vector4Distance(&closest, point)
}

func (this *Line3) DistanceSquaredToPoint(point *Vector4) float64 {
	closest := this.ClosestPointToPoint(point, true)
	return Vector4DistanceSquared(&closest, point)
}

func (this *Line3) DistanceToLine(other *Line3) float64 {
	return math.Sqrt(this.DistanceSquaredToLine(other))
}

func (this *Line3) DistanceSquaredToLine(other *Line3) float64 {
	return segmentSegmentDistanceSquared(&this.Start, &this.End, &other.Start, &other.End)
}

func (this *Line3) ApplyMatrix4(mtx *Matrix4x4) *Line3 {
	this.Start = *mtx.TransformVector(&this.Start)
	this.End = *mtx.TransformVector(&this.End)
	return this
}
