package physics

import "math"

// Rect is an axis-aligned bounding box in sub-pixel world coordinates.
type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }
func (r Rect) CenterX() float64 {
	return r.X + r.W*0.5
}
func (r Rect) CenterY() float64 {
	return r.Y + r.H*0.5
}

func (r Rect) Intersects(o Rect) bool {
	return r.X < o.X+o.W && r.X+r.W > o.X && r.Y < o.Y+o.H && r.Y+r.H > o.Y
}

// SlopeSurfaceY computes the ground Y coordinate on a 45-degree tile slope.
// risingRight=true means the slope goes UP from left to right (bottom-left to top-right '/').
// risingRight=false means the slope goes DOWN from left to right (top-left to bottom-right '\').
func SlopeSurfaceY(tileX, tileY, tileSize, sampleX float64, risingRight bool) float64 {
	t := (sampleX - tileX) / tileSize
	t = math.Max(0, math.Min(1, t))
	if risingRight {
		return tileY + tileSize*(1.0-t)
	}
	return tileY + tileSize*t
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func Approach(cur, target, delta float64) float64 {
	if cur < target {
		return math.Min(cur+delta, target)
	}
	return math.Max(cur-delta, target)
}
