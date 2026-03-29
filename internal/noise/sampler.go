package noise

import (
	"fmt"
	"strings"
)

// SamplerOptions controls fractal sampling, source combination, and tiling.
type SamplerOptions struct {
	Sources    []Noise2D
	Combine    string
	Frequency  float64
	Amplitude  float64
	Octaves    int
	Lacunarity float64
	Gain       float64
	Fractal    string
	Seamless   bool
	Width      int
	Height     int
}

// Sampler evaluates combined noise with optional fractal shaping.
type Sampler struct {
	opts SamplerOptions
}

// NewBaseNoise instantiates one of the supported base generators.
func NewBaseNoise(name string, seed int64) (Noise2D, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "perlin":
		return NewPerlin(seed), nil
	case "simplex":
		return NewSimplex(seed), nil
	case "worley":
		return NewWorley(seed), nil
	default:
		return nil, fmt.Errorf("unsupported noise type: %q (expected perlin|simplex|worley)", name)
	}
}

// NewSampler creates a sampler with defaults applied.
func NewSampler(opts SamplerOptions) *Sampler {
	if opts.Octaves <= 0 {
		opts.Octaves = 1
	}
	if opts.Frequency <= 0 {
		opts.Frequency = 1
	}
	if opts.Amplitude == 0 {
		opts.Amplitude = 1
	}
	if opts.Lacunarity <= 0 {
		opts.Lacunarity = 2
	}
	if opts.Gain <= 0 {
		opts.Gain = 0.5
	}
	if opts.Fractal == "" {
		opts.Fractal = "fbm"
	}
	if opts.Combine == "" {
		opts.Combine = "add"
	}
	return &Sampler{opts: opts}
}

// EvalAtPixel evaluates the combined noise at integer pixel coordinates.
func (s *Sampler) EvalAtPixel(px, py int) float64 {
	// Map pixel coordinates to [0,1].
	// For seamless output we use (N-1) so the last pixel hits exactly 1.0.
	denomX := float64(s.opts.Width)
	denomY := float64(s.opts.Height)
	if s.opts.Seamless {
		if s.opts.Width > 1 {
			denomX = float64(s.opts.Width - 1)
		}
		if s.opts.Height > 1 {
			denomY = float64(s.opts.Height - 1)
		}
	}
	u := float64(px) / denomX
	v := float64(py) / denomY

	// Base coordinates in noise space.
	x := u * s.opts.Frequency
	y := v * s.opts.Frequency

	value := s.evalCombined(x, y)
	if s.opts.Seamless {
		// Make the final output tileable over [0,Frequency] in each axis.
		value = seamless2D(s.evalCombined, x, y, s.opts.Frequency, s.opts.Frequency, u, v)
	}
	return clamp(value*s.opts.Amplitude, -1, 1)
}

func (s *Sampler) evalCombined(x, y float64) float64 {
	// Evaluate each source with fractal shaping, then combine.
	vals := make([]float64, 0, len(s.opts.Sources))
	for _, src := range s.opts.Sources {
		vals = append(vals, fractal2D(src, x, y, s.opts.Octaves, s.opts.Lacunarity, s.opts.Gain, s.opts.Fractal))
	}
	return combine(vals, s.opts.Combine)
}
