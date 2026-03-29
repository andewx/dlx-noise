package noise

import (
	"math"
	"math/rand"
)

// Perlin is a seeded 2D Perlin noise generator.
type Perlin struct {
	perm [512]uint8
}

// NewPerlin constructs a Perlin generator with a deterministic permutation.
func NewPerlin(seed int64) *Perlin {
	p := &Perlin{}

	base := make([]uint8, 256)
	for i := range base {
		base[i] = uint8(i)
	}
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(base), func(i, j int) { base[i], base[j] = base[j], base[i] })

	for i := 0; i < 512; i++ {
		p.perm[i] = base[i&255]
	}
	return p
}

func grad2(hash uint8, x, y float64) float64 {
	// 8 directions
	h := hash & 7
	switch h {
	case 0:
		return x + y
	case 1:
		return -x + y
	case 2:
		return x - y
	case 3:
		return -x - y
	case 4:
		return x
	case 5:
		return -x
	case 6:
		return y
	default:
		return -y
	}
}

// Eval returns a noise value roughly in [-1,1].
func (p *Perlin) Eval(x, y float64) float64 {
	xf := x - math.Floor(x)
	yf := y - math.Floor(y)

	xi := int(math.Floor(x)) & 255
	yi := int(math.Floor(y)) & 255

	u := fade(xf)
	v := fade(yf)

	aa := p.perm[xi+int(p.perm[yi])]
	ab := p.perm[xi+int(p.perm[yi+1])]
	ba := p.perm[xi+1+int(p.perm[yi])]
	bb := p.perm[xi+1+int(p.perm[yi+1])]

	x1 := lerp(grad2(aa, xf, yf), grad2(ba, xf-1, yf), u)
	x2 := lerp(grad2(ab, xf, yf-1), grad2(bb, xf-1, yf-1), u)

	val := lerp(x1, x2, v)
	return clamp(val, -1, 1)
}
