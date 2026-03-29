package noise

import "math"

func fractal2D(src Noise2D, x, y float64, octaves int, lacunarity, gain float64, mode string) float64 {
	if octaves <= 1 {
		return src.Eval(x, y)
	}

	freq := 1.0
	amp := 1.0
	acc := 0.0
	ampSum := 0.0

	for i := 0; i < octaves; i++ {
		v := src.Eval(x*freq, y*freq)

		switch mode {
		case "billow":
			v = math.Abs(v)*2 - 1
		case "ridged":
			v = 1 - math.Abs(v)
			v = v * v
			v = fromUnit(clamp(v, 0, 1))
		default: // fbm
		}

		acc += v * amp
		ampSum += amp
		freq *= lacunarity
		amp *= gain
	}

	if ampSum <= 0 {
		return 0
	}
	return clamp(acc/ampSum, -1, 1)
}

func combine(values []float64, mode string) float64 {
	if len(values) == 0 {
		return 0
	}
	if len(values) == 1 {
		return clamp(values[0], -1, 1)
	}

	switch mode {
	case "mul":
		acc := 1.0
		for _, v := range values {
			acc *= toUnit(v)
		}
		return fromUnit(acc)
	case "max":
		m := values[0]
		for _, v := range values[1:] {
			if v > m {
				m = v
			}
		}
		return clamp(m, -1, 1)
	case "min":
		m := values[0]
		for _, v := range values[1:] {
			if v < m {
				m = v
			}
		}
		return clamp(m, -1, 1)
	default: // add
		s := 0.0
		for _, v := range values {
			s += v
		}
		return clamp(s/float64(len(values)), -1, 1)
	}
}
