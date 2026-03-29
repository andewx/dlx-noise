package noise

import "math"

// Noise2D is the common interface implemented by 2D noise generators.
type Noise2D interface {
	Eval(x, y float64) float64
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}
func fade(t float64) float64 {
	// 6t^5 - 15t^4 + 10t^3
	return t * t * t * (t*(t*6-15) + 10)
}
func toUnit(v float64) float64 {
	// Map [-1,1] -> [0,1]
	return clamp((v+1)*0.5, 0, 1)
}
func fromUnit(v float64) float64 {
	// Map [0,1] -> [-1,1]
	return clamp(v*2-1, -1, 1)
}
func normalize01(values []float64) {
	if len(values) == 0 {
		return
	}
	minV := values[0]
	maxV := values[0]
	for _, v := range values[1:] {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	if math.Abs(maxV-minV) < 1e-12 {
		for i := range values {
			values[i] = 0.5
		}
		return
	}
	inv := 1 / (maxV - minV)
	for i := range values {
		values[i] = (values[i] - minV) * inv
		values[i] = clamp(values[i], 0, 1)
	}
}
