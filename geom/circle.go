package geom

import "math"

// Circle 二维圆（圆周），中心 + 半径。
type Circle struct {
	Center Vector2
	Radius float64
}

func (this *Circle) Constructor(center *Vector2, radius float64) {
	this.Center = center.Clone()
	this.Radius = radius
}

func (this *Circle) Set(center *Vector2, radius float64) *Circle {
	this.Center = center.Clone()
	this.Radius = radius
	return this
}

func (this *Circle) Clone() Circle {
	return Circle{Center: this.Center.Clone(), Radius: this.Radius}
}

func (this *Circle) CopyFrom(c *Circle) *Circle {
	this.Center = c.Center.Clone()
	this.Radius = c.Radius
	return this
}

func (this *Circle) Equals(c *Circle) bool {
	return this.Center.Equals(&c.Center) && FloatEqual(this.Radius, c.Radius)
}

func (this *Circle) Circumference() float64 {
	return 2 * math.Pi * this.Radius
}

func (this *Circle) Area() float64 {
	return math.Pi * this.Radius * this.Radius
}

// ContainsPoint 点是否在圆周上（容差 Epsilon）。
func (this *Circle) ContainsPoint(point *Vector2) bool {
	d := Vector2Distance(&this.Center, point)
	return math.Abs(d-this.Radius) <= Epsilon
}

func (this *Circle) DistanceToPoint(point *Vector2) float64 {
	return math.Abs(Vector2Distance(&this.Center, point) - this.Radius)
}

func (this *Circle) ClosestPoint(point *Vector2) Vector2 {
	dx := point.X - this.Center.X
	dy := point.Y - this.Center.Y
	len := math.Sqrt(dx*dx + dy*dy)
	if len < Epsilon {
		return Vector2{X: this.Center.X + this.Radius, Y: this.Center.Y}
	}
	s := this.Radius / len
	return Vector2{X: this.Center.X + dx*s, Y: this.Center.Y + dy*s}
}

func (this *Circle) PointAtAngle(radians float64) Vector2 {
	return Vector2{
		X: this.Center.X + this.Radius*math.Cos(radians),
		Y: this.Center.Y + this.Radius*math.Sin(radians),
	}
}

func (this *Circle) IntersectsCircle(other *Circle) bool {
	d := Vector2Distance(&this.Center, &other.Center)
	return d <= this.Radius+other.Radius+Epsilon && d >= math.Abs(this.Radius-other.Radius)-Epsilon
}

func (this *Circle) IntersectsDisk(disk *Disk) bool {
	d := Vector2Distance(&this.Center, &disk.Center)
	return math.Abs(d-this.Radius) <= disk.Radius+Epsilon
}

func (this *Circle) GetBoundingRect() Rectangle {
	r := this.Radius
	return Rectangle{
		X: this.Center.X - r, Y: this.Center.Y - r,
		Width: 2 * r, Height: 2 * r,
	}
}

func (this *Circle) Translate(offset *Vector2) *Circle {
	this.Center.Add(offset)
	return this
}

// Disk 二维圆盘（实心圆）。
type Disk struct {
	Center Vector2
	Radius float64
}

func (this *Disk) Constructor(center *Vector2, radius float64) {
	this.Center = center.Clone()
	this.Radius = radius
}

func (this *Disk) Set(center *Vector2, radius float64) *Disk {
	this.Center = center.Clone()
	this.Radius = radius
	return this
}

func (this *Disk) Clone() Disk {
	return Disk{Center: this.Center.Clone(), Radius: this.Radius}
}

func (this *Disk) CopyFrom(d *Disk) *Disk {
	this.Center = d.Center.Clone()
	this.Radius = d.Radius
	return this
}

func (this *Disk) Equals(d *Disk) bool {
	return this.Center.Equals(&d.Center) && FloatEqual(this.Radius, d.Radius)
}

func (this *Disk) Area() float64 {
	return math.Pi * this.Radius * this.Radius
}

func (this *Disk) Circumference() float64 {
	return 2 * math.Pi * this.Radius
}

func (this *Disk) ContainsPoint(point *Vector2) bool {
	return Vector2DistanceSquared(&this.Center, point) <= this.Radius*this.Radius+Epsilon
}

func (this *Disk) DistanceToPoint(point *Vector2) float64 {
	return Vector2Distance(&this.Center, point) - this.Radius
}

func (this *Disk) ClosestPoint(point *Vector2) Vector2 {
	dx := point.X - this.Center.X
	dy := point.Y - this.Center.Y
	lenSq := dx*dx + dy*dy
	r2 := this.Radius * this.Radius
	if lenSq <= r2 {
		return point.Clone()
	}
	len := math.Sqrt(lenSq)
	s := this.Radius / len
	return Vector2{X: this.Center.X + dx*s, Y: this.Center.Y + dy*s}
}

func (this *Disk) IntersectsDisk(other *Disk) bool {
	r := this.Radius + other.Radius
	return Vector2DistanceSquared(&this.Center, &other.Center) <= r*r+Epsilon
}

func (this *Disk) IntersectsCircle(circle *Circle) bool {
	return circle.IntersectsDisk(this)
}

func (this *Disk) IntersectsRectangle(rect *Rectangle) bool {
	closest := rect.ClampPoint(&this.Center)
	return Vector2DistanceSquared(&closest, &this.Center) <= this.Radius*this.Radius+Epsilon
}

func (this *Disk) ContainsDisk(other *Disk) bool {
	return Vector2Distance(&this.Center, &other.Center)+other.Radius <= this.Radius+Epsilon
}

func (this *Disk) GetBoundingRect() Rectangle {
	r := this.Radius
	return Rectangle{
		X: this.Center.X - r, Y: this.Center.Y - r,
		Width: 2 * r, Height: 2 * r,
	}
}

func (this *Disk) ToCircle() Circle {
	return Circle{Center: this.Center.Clone(), Radius: this.Radius}
}

func (this *Circle) ToDisk() Disk {
	return Disk{Center: this.Center.Clone(), Radius: this.Radius}
}

func (this *Disk) Translate(offset *Vector2) *Disk {
	this.Center.Add(offset)
	return this
}
