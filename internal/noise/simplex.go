package noise

import (
	"math"
	"math/rand"
)

// Simplex implements seeded 2D simplex noise.
// Output is approximately in [-1,1].
type Simplex struct {
	perm [512]uint8
}

// NewSimplex constructs a deterministic simplex generator.
func NewSimplex(seed int64) *Simplex {
	s := &Simplex{}
	base := make([]uint8, 256)
	for i := range base {
		base[i] = uint8(i)
	}
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(base), func(i, j int) { base[i], base[j] = base[j], base[i] })
	for i := 0; i < 512; i++ {
		s.perm[i] = base[i&255]
	}
	return s
}

var grad2Table = [12][2]float64{
	{1, 1}, {-1, 1}, {1, -1}, {-1, -1},
	{1, 0}, {-1, 0}, {1, 0}, {-1, 0},
	{0, 1}, {0, -1}, {0, 1}, {0, -1},
}

func (s *Simplex) gradIndex(ii, jj int) int {
	return int(s.perm[ii+int(s.perm[jj])]) % 12
}

func (s *Simplex) Eval(x, y float64) float64 {
	const (
		F2 = 0.36602540378443864676372317075294 // (sqrt(3)-1)/2
		G2 = 0.21132486540518711774542560974902 // (3-sqrt(3))/6
	)

	skew := (x + y) * F2
	i := int(math.Floor(x + skew))
	j := int(math.Floor(y + skew))

	t := float64(i+j) * G2
	X0 := float64(i) - t
	Y0 := float64(j) - t
	x0 := x - X0
	y0 := y - Y0

	var i1, j1 int
	if x0 > y0 {
		i1, j1 = 1, 0
	} else {
		i1, j1 = 0, 1
	}

	x1 := x0 - float64(i1) + G2
	y1 := y0 - float64(j1) + G2
	x2 := x0 - 1 + 2*G2
	y2 := y0 - 1 + 2*G2

	ii := i & 255
	jj := j & 255

	n0 := 0.0
	t0 := 0.5 - x0*x0 - y0*y0
	if t0 > 0 {
		g := grad2Table[s.gradIndex(ii, jj)]
		t0 *= t0
		n0 = t0 * t0 * (g[0]*x0 + g[1]*y0)
	}

	n1 := 0.0
	t1 := 0.5 - x1*x1 - y1*y1
	if t1 > 0 {
		g := grad2Table[s.gradIndex(ii+i1, jj+j1)]
		t1 *= t1
		n1 = t1 * t1 * (g[0]*x1 + g[1]*y1)
	}

	n2 := 0.0
	t2 := 0.5 - x2*x2 - y2*y2
	if t2 > 0 {
		g := grad2Table[s.gradIndex(ii+1, jj+1)]
		t2 *= t2
		n2 = t2 * t2 * (g[0]*x2 + g[1]*y2)
	}

	// Scale to roughly [-1,1]
	return clamp(70.0*(n0+n1+n2), -1, 1)
}
