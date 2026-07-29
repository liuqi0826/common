package geom

import "math"

// Polygon 二维多边形（默认闭合），顶点按顺序存储。
type Polygon struct {
	Points []Vector2
}

func (this *Polygon) Constructor(points []Vector2) {
	this.Set(points)
}

func (this *Polygon) Set(points []Vector2) *Polygon {
	this.Points = make([]Vector2, len(points))
	for i := range points {
		this.Points[i] = points[i].Clone()
	}
	return this
}

func (this *Polygon) Clone() Polygon {
	var p Polygon
	p.Set(this.Points)
	return p
}

func (this *Polygon) CopyFrom(p *Polygon) *Polygon {
	return this.Set(p.Points)
}

func (this *Polygon) Equals(p *Polygon) bool {
	if len(this.Points) != len(p.Points) {
		return false
	}
	for i := range this.Points {
		if !this.Points[i].Equals(&p.Points[i]) {
			return false
		}
	}
	return true
}

func (this *Polygon) Count() int {
	return len(this.Points)
}

func (this *Polygon) IsEmpty() bool {
	return len(this.Points) < 3
}

func (this *Polygon) AddPoint(p *Vector2) *Polygon {
	this.Points = append(this.Points, p.Clone())
	return this
}

func (this *Polygon) Clear() *Polygon {
	this.Points = this.Points[:0]
	return this
}

func (this *Polygon) GetPerimeter() float64 {
	n := len(this.Points)
	if n < 2 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		a := &this.Points[i]
		b := &this.Points[(i+1)%n]
		sum += Vector2Distance(a, b)
	}
	return sum
}

func (this *Polygon) GetArea() float64 {
	n := len(this.Points)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		sum += this.Points[i].X*this.Points[j].Y - this.Points[j].X*this.Points[i].Y
	}
	return math.Abs(sum) * 0.5
}

func (this *Polygon) GetCentroid() Vector2 {
	n := len(this.Points)
	if n == 0 {
		return Vector2{}
	}
	if n < 3 {
		c := Vector2{}
		for i := range this.Points {
			c.X += this.Points[i].X
			c.Y += this.Points[i].Y
		}
		c.X /= float64(n)
		c.Y /= float64(n)
		return c
	}
	var cx, cy, a float64
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		cross := this.Points[i].X*this.Points[j].Y - this.Points[j].X*this.Points[i].Y
		cx += (this.Points[i].X + this.Points[j].X) * cross
		cy += (this.Points[i].Y + this.Points[j].Y) * cross
		a += cross
	}
	a *= 0.5
	if math.Abs(a) < Epsilon {
		c := Vector2{}
		for i := range this.Points {
			c.X += this.Points[i].X
			c.Y += this.Points[i].Y
		}
		c.X /= float64(n)
		c.Y /= float64(n)
		return c
	}
	cx /= 6 * a
	cy /= 6 * a
	return Vector2{X: cx, Y: cy}
}

// ContainsPoint 射线法（含边界）。
func (this *Polygon) ContainsPoint(point *Vector2) bool {
	n := len(this.Points)
	if n < 3 {
		return false
	}
	if this.pointOnBoundary(point) {
		return true
	}
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := this.Points[i].X, this.Points[i].Y
		xj, yj := this.Points[j].X, this.Points[j].Y
		if ((yi > point.Y) != (yj > point.Y)) &&
			(point.X < (xj-xi)*(point.Y-yi)/(yj-yi+1e-30)+xi) {
			inside = !inside
		}
		j = i
	}
	return inside
}

func (this *Polygon) pointOnBoundary(point *Vector2) bool {
	n := len(this.Points)
	for i := 0; i < n; i++ {
		a := &this.Points[i]
		b := &this.Points[(i+1)%n]
		if pointToSegmentDistanceSquared(point, a, b) <= Epsilon*Epsilon {
			return true
		}
	}
	return false
}

func (this *Polygon) DistanceToPoint(point *Vector2) float64 {
	if this.ContainsPoint(point) {
		return 0
	}
	closest := this.ClosestPoint(point)
	return Vector2Distance(&closest, point)
}

func (this *Polygon) ClosestPoint(point *Vector2) Vector2 {
	n := len(this.Points)
	if n == 0 {
		return Vector2{}
	}
	if n == 1 {
		return this.Points[0].Clone()
	}
	best := this.Points[0].Clone()
	bestDist := math.Inf(1)
	for i := 0; i < n; i++ {
		a := &this.Points[i]
		b := &this.Points[(i+1)%n]
		c := closestPointOnSegment2D(point, a, b)
		d := Vector2DistanceSquared(&c, point)
		if d < bestDist {
			bestDist = d
			best = c
		}
	}
	return best
}

func (this *Polygon) IsConvex() bool {
	n := len(this.Points)
	if n < 3 {
		return false
	}
	sign := 0
	for i := 0; i < n; i++ {
		a := &this.Points[i]
		b := &this.Points[(i+1)%n]
		c := &this.Points[(i+2)%n]
		cross := (b.X-a.X)*(c.Y-b.Y) - (b.Y-a.Y)*(c.X-b.X)
		if math.Abs(cross) < Epsilon {
			continue
		}
		s := 1
		if cross < 0 {
			s = -1
		}
		if sign == 0 {
			sign = s
		} else if sign != s {
			return false
		}
	}
	return true
}

func (this *Polygon) GetBoundingRect() Rectangle {
	if len(this.Points) == 0 {
		return Rectangle{}
	}
	minX, minY := this.Points[0].X, this.Points[0].Y
	maxX, maxY := minX, minY
	for i := 1; i < len(this.Points); i++ {
		minX = Min(minX, this.Points[i].X)
		minY = Min(minY, this.Points[i].Y)
		maxX = Max(maxX, this.Points[i].X)
		maxY = Max(maxY, this.Points[i].Y)
	}
	return Rectangle{X: minX, Y: minY, Width: maxX - minX, Height: maxY - minY}
}

func (this *Polygon) IntersectsRectangle(rect *Rectangle) bool {
	if this.IsEmpty() {
		return false
	}
	b := this.GetBoundingRect()
	if !b.Intersects(rect) {
		return false
	}
	c := rect.GetCenter()
	if this.ContainsPoint(&c) {
		return true
	}
	corners := [4]Vector2{
		{X: rect.X, Y: rect.Y},
		{X: rect.Right(), Y: rect.Y},
		{X: rect.Right(), Y: rect.Bottom()},
		{X: rect.X, Y: rect.Bottom()},
	}
	for i := range corners {
		if this.ContainsPoint(&corners[i]) {
			return true
		}
	}
	for i := range this.Points {
		if rect.ContainsPoint(&this.Points[i]) {
			return true
		}
	}
	return false
}

func (this *Polygon) IntersectsDisk(disk *Disk) bool {
	if this.ContainsPoint(&disk.Center) {
		return true
	}
	closest := this.ClosestPoint(&disk.Center)
	return Vector2DistanceSquared(&closest, &disk.Center) <= disk.Radius*disk.Radius+Epsilon
}

func (this *Polygon) Translate(offset *Vector2) *Polygon {
	for i := range this.Points {
		this.Points[i].Add(offset)
	}
	return this
}

func (this *Polygon) ToPolyline() Polyline {
	pts := make([]Vector2, len(this.Points))
	copy(pts, this.Points)
	if len(pts) > 1 {
		first := pts[0]
		last := pts[len(pts)-1]
		if !first.Equals(&last) {
			pts = append(pts, first.Clone())
		}
	}
	var line Polyline
	line.Set(pts)
	return line
}

// Polyline 二维折线（默认不闭合）。
type Polyline struct {
	Points []Vector2
}

func (this *Polyline) Constructor(points []Vector2) {
	this.Set(points)
}

func (this *Polyline) Set(points []Vector2) *Polyline {
	this.Points = make([]Vector2, len(points))
	for i := range points {
		this.Points[i] = points[i].Clone()
	}
	return this
}

func (this *Polyline) Clone() Polyline {
	var p Polyline
	p.Set(this.Points)
	return p
}

func (this *Polyline) CopyFrom(p *Polyline) *Polyline {
	return this.Set(p.Points)
}

func (this *Polyline) Equals(p *Polyline) bool {
	if len(this.Points) != len(p.Points) {
		return false
	}
	for i := range this.Points {
		if !this.Points[i].Equals(&p.Points[i]) {
			return false
		}
	}
	return true
}

func (this *Polyline) Count() int {
	return len(this.Points)
}

func (this *Polyline) IsEmpty() bool {
	return len(this.Points) < 2
}

func (this *Polyline) AddPoint(p *Vector2) *Polyline {
	this.Points = append(this.Points, p.Clone())
	return this
}

func (this *Polyline) Clear() *Polyline {
	this.Points = this.Points[:0]
	return this
}

func (this *Polyline) GetLength() float64 {
	n := len(this.Points)
	if n < 2 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n-1; i++ {
		sum += Vector2Distance(&this.Points[i], &this.Points[i+1])
	}
	return sum
}

func (this *Polyline) At(t float64) Vector2 {
	n := len(this.Points)
	if n == 0 {
		return Vector2{}
	}
	if n == 1 {
		return this.Points[0].Clone()
	}
	total := this.GetLength()
	if total < Epsilon {
		return this.Points[0].Clone()
	}
	target := Clamp(t, 0, 1) * total
	acc := 0.0
	for i := 0; i < n-1; i++ {
		seg := Vector2Distance(&this.Points[i], &this.Points[i+1])
		if acc+seg >= target {
			local := 0.0
			if seg > Epsilon {
				local = (target - acc) / seg
			}
			return Vector2{
				X: this.Points[i].X + (this.Points[i+1].X-this.Points[i].X)*local,
				Y: this.Points[i].Y + (this.Points[i+1].Y-this.Points[i].Y)*local,
			}
		}
		acc += seg
	}
	return this.Points[n-1].Clone()
}

func (this *Polyline) ClosestPoint(point *Vector2) Vector2 {
	n := len(this.Points)
	if n == 0 {
		return Vector2{}
	}
	if n == 1 {
		return this.Points[0].Clone()
	}
	best := this.Points[0].Clone()
	bestDist := math.Inf(1)
	for i := 0; i < n-1; i++ {
		c := closestPointOnSegment2D(point, &this.Points[i], &this.Points[i+1])
		d := Vector2DistanceSquared(&c, point)
		if d < bestDist {
			bestDist = d
			best = c
		}
	}
	return best
}

func (this *Polyline) DistanceToPoint(point *Vector2) float64 {
	closest := this.ClosestPoint(point)
	return Vector2Distance(&closest, point)
}

func (this *Polyline) GetBoundingRect() Rectangle {
	if len(this.Points) == 0 {
		return Rectangle{}
	}
	minX, minY := this.Points[0].X, this.Points[0].Y
	maxX, maxY := minX, minY
	for i := 1; i < len(this.Points); i++ {
		minX = Min(minX, this.Points[i].X)
		minY = Min(minY, this.Points[i].Y)
		maxX = Max(maxX, this.Points[i].X)
		maxY = Max(maxY, this.Points[i].Y)
	}
	return Rectangle{X: minX, Y: minY, Width: maxX - minX, Height: maxY - minY}
}

func (this *Polyline) IsClosed() bool {
	n := len(this.Points)
	if n < 3 {
		return false
	}
	return this.Points[0].Equals(&this.Points[n-1])
}

func (this *Polyline) Close() *Polyline {
	if len(this.Points) == 0 {
		return this
	}
	if !this.IsClosed() {
		this.Points = append(this.Points, this.Points[0].Clone())
	}
	return this
}

func (this *Polyline) ToPolygon() Polygon {
	pts := this.Points
	if this.IsClosed() && len(pts) > 1 {
		pts = pts[:len(pts)-1]
	}
	var poly Polygon
	poly.Set(pts)
	return poly
}

func (this *Polyline) Translate(offset *Vector2) *Polyline {
	for i := range this.Points {
		this.Points[i].Add(offset)
	}
	return this
}

func (this *Polyline) IntersectsDisk(disk *Disk) bool {
	return this.DistanceToPoint(&disk.Center) <= disk.Radius+Epsilon
}

func closestPointOnSegment2D(p, a, b *Vector2) Vector2 {
	abx := b.X - a.X
	aby := b.Y - a.Y
	denom := abx*abx + aby*aby
	if denom < Epsilon {
		return a.Clone()
	}
	t := ((p.X-a.X)*abx + (p.Y-a.Y)*aby) / denom
	t = Clamp(t, 0, 1)
	return Vector2{X: a.X + abx*t, Y: a.Y + aby*t}
}

func pointToSegmentDistanceSquared(p, a, b *Vector2) float64 {
	c := closestPointOnSegment2D(p, a, b)
	return Vector2DistanceSquared(&c, p)
}
