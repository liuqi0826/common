package geom

type Rectangle struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

func (this *Rectangle) Constructor(x, y, width, height float64) {
	this.X = x
	this.Y = y
	this.Width = width
	this.Height = height
}

func (this *Rectangle) Set(x, y, width, height float64) *Rectangle {
	this.X = x
	this.Y = y
	this.Width = width
	this.Height = height
	return this
}

func (this *Rectangle) Clone() Rectangle {
	return Rectangle{X: this.X, Y: this.Y, Width: this.Width, Height: this.Height}
}

func (this *Rectangle) CopyFrom(r *Rectangle) *Rectangle {
	this.X = r.X
	this.Y = r.Y
	this.Width = r.Width
	this.Height = r.Height
	return this
}

func (this *Rectangle) Equals(r *Rectangle) bool {
	return FloatEqual(this.X, r.X) && FloatEqual(this.Y, r.Y) &&
		FloatEqual(this.Width, r.Width) && FloatEqual(this.Height, r.Height)
}

func (this *Rectangle) IsEmpty() bool {
	return this.Width <= 0 || this.Height <= 0
}

func (this *Rectangle) Left() float64   { return this.X }
func (this *Rectangle) Right() float64  { return this.X + this.Width }
func (this *Rectangle) Top() float64    { return this.Y }
func (this *Rectangle) Bottom() float64 { return this.Y + this.Height }

func (this *Rectangle) GetCenter() Vector2 {
	return Vector2{X: this.X + this.Width*0.5, Y: this.Y + this.Height*0.5}
}

func (this *Rectangle) GetArea() float64 {
	if this.IsEmpty() {
		return 0
	}
	return this.Width * this.Height
}

func (this *Rectangle) IntersectPoint(p *Vector2) bool {
	return this.ContainsPoint(p)
}

func (this *Rectangle) ContainsPoint(p *Vector2) bool {
	return p.X >= this.X && p.X <= this.X+this.Width &&
		p.Y >= this.Y && p.Y <= this.Y+this.Height
}

func (this *Rectangle) ContainsRect(r *Rectangle) bool {
	return r.X >= this.X && r.Y >= this.Y &&
		r.Right() <= this.Right() && r.Bottom() <= this.Bottom()
}

func (this *Rectangle) Intersects(r *Rectangle) bool {
	return !(r.Right() < this.X || r.X > this.Right() ||
		r.Bottom() < this.Y || r.Y > this.Bottom())
}

func (this *Rectangle) Intersection(r *Rectangle) Rectangle {
	x1 := Max(this.X, r.X)
	y1 := Max(this.Y, r.Y)
	x2 := Min(this.Right(), r.Right())
	y2 := Min(this.Bottom(), r.Bottom())
	if x2 < x1 || y2 < y1 {
		return Rectangle{}
	}
	return Rectangle{X: x1, Y: y1, Width: x2 - x1, Height: y2 - y1}
}

func (this *Rectangle) Union(r *Rectangle) Rectangle {
	if this.IsEmpty() {
		return r.Clone()
	}
	if r.IsEmpty() {
		return this.Clone()
	}
	x1 := Min(this.X, r.X)
	y1 := Min(this.Y, r.Y)
	x2 := Max(this.Right(), r.Right())
	y2 := Max(this.Bottom(), r.Bottom())
	return Rectangle{X: x1, Y: y1, Width: x2 - x1, Height: y2 - y1}
}

func (this *Rectangle) Inflate(dx, dy float64) *Rectangle {
	this.X -= dx
	this.Y -= dy
	this.Width += dx * 2
	this.Height += dy * 2
	return this
}

func (this *Rectangle) Offset(dx, dy float64) *Rectangle {
	this.X += dx
	this.Y += dy
	return this
}

func (this *Rectangle) ExpandByPoint(p *Vector2) *Rectangle {
	if this.IsEmpty() {
		this.X = p.X
		this.Y = p.Y
		this.Width = 0
		this.Height = 0
		return this
	}
	x2 := this.Right()
	y2 := this.Bottom()
	this.X = Min(this.X, p.X)
	this.Y = Min(this.Y, p.Y)
	this.Width = Max(x2, p.X) - this.X
	this.Height = Max(y2, p.Y) - this.Y
	return this
}

func (this *Rectangle) ClampPoint(p *Vector2) Vector2 {
	return Vector2{
		X: Clamp(p.X, this.X, this.Right()),
		Y: Clamp(p.Y, this.Y, this.Bottom()),
	}
}
