package noise

import "math"

// Worley implements seeded 2D cellular noise (F1 distance).
// Output is in [-1,1] where 1 is near a feature point.
type Worley struct {
	seed uint64
}

// NewWorley constructs a deterministic Worley generator.
func NewWorley(seed int64) *Worley {
	return &Worley{seed: uint64(seed)}
}

func mix64(x uint64) uint64 {
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	x *= 0xc4ceb9fe1a85ec53
	x ^= x >> 33
	return x
}

func hash2(seed uint64, x, y int64) uint64 {
	// Deterministic hash of integer coordinates.
	h := seed ^ uint64(x)*0x9e3779b97f4a7c15 ^ uint64(y)*0xbf58476d1ce4e5b9
	return mix64(h)
}

func rand01(seed uint64, x, y int64, stream uint64) float64 {
	h := hash2(seed^stream, x, y)
	// 53-bit mantissa
	return float64(h>>11) * (1.0 / (1 << 53))
}

func (w *Worley) Eval(x, y float64) float64 {
	cx := int64(math.Floor(x))
	cy := int64(math.Floor(y))

	minDist2 := math.MaxFloat64

	for oy := int64(-1); oy <= 1; oy++ {
		for ox := int64(-1); ox <= 1; ox++ {
			nx := cx + ox
			ny := cy + oy
			rx := rand01(w.seed, nx, ny, 0)
			ry := rand01(w.seed, nx, ny, 1)

			fx := float64(nx) + rx
			fy := float64(ny) + ry
			dx := fx - x
			dy := fy - y
			d2 := dx*dx + dy*dy
			if d2 < minDist2 {
				minDist2 = d2
			}
		}
	}

	// Normalize using max distance within a cell neighborhood.
	d := math.Sqrt(minDist2)
	maxD := math.Sqrt2
	unit := 1.0 - clamp(d/maxD, 0, 1) // [0,1] where 1 is closest
	return fromUnit(unit)
}
