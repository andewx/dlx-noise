package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/andewx/dlx-noise/internal/noise"
	"github.com/andewx/dlx-noise/internal/render"
)

type options struct {
	Width      int
	Height     int
	Frequency  float64
	Amplitude  float64
	Octaves    int
	Lacunarity float64
	Gain       float64
	Seed       int64
	Noise      string
	Fractal    string
	Combine    string
	Seamless   bool
	Out        string
	OutputType string
	Strength   float64
	Normalize  bool
	Threads    int
}

func parseFlags() options {
	var o options

	flag.IntVar(&o.Width, "w", 512, "image width in pixels")
	flag.IntVar(&o.Height, "h", 512, "image height in pixels")
	flag.Float64Var(&o.Frequency, "frequency", 6.0, "noise frequency (cycles across image when -seamless)")
	flag.Float64Var(&o.Amplitude, "amplitude", 1.0, "overall amplitude")
	flag.IntVar(&o.Octaves, "octaves", 5, "number of octaves for fractal noise")
	flag.Float64Var(&o.Lacunarity, "lacunarity", 2.0, "frequency multiplier per octave")
	flag.Float64Var(&o.Gain, "gain", 0.5, "amplitude multiplier per octave (persistence)")
	flag.Int64Var(&o.Seed, "seed", 0, "seed for deterministic output")
	flag.StringVar(&o.Noise, "noise", "perlin", "noise type(s): perlin|simplex|worley or a '+'-separated list (e.g. perlin+worley)")
	flag.StringVar(&o.Fractal, "fractal", "fbm", "fractal mode: fbm|billow|ridged")
	flag.StringVar(&o.Combine, "combine", "add", "combination mode for multiple noise sources: add|mul|max|min")
	flag.BoolVar(&o.Seamless, "seamless", false, "generate seamless/tileable output")
	flag.StringVar(&o.OutputType, "output", "normal", "output type: normal|height|alpha")
	flag.StringVar(&o.Out, "out", "out.png", "output PNG path")
	flag.Float64Var(&o.Strength, "strength", 2.0, "normal-map strength (higher = bumpier)")
	flag.BoolVar(&o.Normalize, "normalize", true, "normalize height/alpha output to full [0..1] range")
	flag.IntVar(&o.Threads, "threads", 0, "number of worker threads (0 = NumCPU)")

	flag.Parse()
	return o
}

func validate(o options) error {
	if o.Width <= 0 || o.Height <= 0 {
		return fmt.Errorf("width/height must be > 0")
	}
	if o.Frequency <= 0 {
		return fmt.Errorf("frequency must be > 0")
	}
	if o.Octaves <= 0 {
		return fmt.Errorf("octaves must be > 0")
	}
	if o.Lacunarity <= 0 {
		return fmt.Errorf("lacunarity must be > 0")
	}
	if o.Gain <= 0 {
		return fmt.Errorf("gain must be > 0")
	}
	if o.Strength <= 0 {
		return fmt.Errorf("strength must be > 0")
	}
	if strings.TrimSpace(o.Out) == "" {
		return fmt.Errorf("out must be non-empty")
	}
	switch o.OutputType {
	case "normal", "height", "alpha":
	default:
		return fmt.Errorf("unsupported output: %q (expected normal|height|alpha)", o.OutputType)
	}
	switch o.Fractal {
	case "fbm", "billow", "ridged":
	default:
		return fmt.Errorf("unsupported fractal: %q (expected fbm|billow|ridged)", o.Fractal)
	}
	switch o.Combine {
	case "add", "mul", "max", "min":
	default:
		return fmt.Errorf("unsupported combine: %q (expected add|mul|max|min)", o.Combine)
	}
	return nil
}

func help() {
	fmt.Fprintf(os.Stderr, "Usage: %s [options]\n", os.Args[0])
	fmt.Fprintln(os.Stderr, "Options:")
	flag.PrintDefaults()
}

func main() {
	o := parseFlags()
	if err := validate(o); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		flag.Usage()
		os.Exit(2)
	}

	if len(os.Args) == 1 {
		help()
		os.Exit(0)
	}

	if o.Threads <= 0 {
		o.Threads = runtime.NumCPU()
	}

	noiseNames := strings.Split(o.Noise, "+")
	for i := range noiseNames {
		noiseNames[i] = strings.TrimSpace(noiseNames[i])
	}

	baseNoises := make([]noise.Noise2D, 0, len(noiseNames))
	for idx, name := range noiseNames {
		if name == "" {
			continue
		}
		src, err := noise.NewBaseNoise(name, o.Seed+int64(idx)*101)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		baseNoises = append(baseNoises, src)
	}
	if len(baseNoises) == 0 {
		fmt.Fprintln(os.Stderr, "error:", errors.New("no valid noise sources specified"))
		os.Exit(2)
	}

	sampler := noise.NewSampler(noise.SamplerOptions{
		Sources:    baseNoises,
		Combine:    o.Combine,
		Frequency:  o.Frequency,
		Amplitude:  o.Amplitude,
		Octaves:    o.Octaves,
		Lacunarity: o.Lacunarity,
		Gain:       o.Gain,
		Fractal:    o.Fractal,
		Seamless:   o.Seamless,
		Width:      o.Width,
		Height:     o.Height,
	})

	heights := render.ComputeHeightField(render.HeightFieldOptions{
		Sampler:   sampler,
		Width:     o.Width,
		Height:    o.Height,
		Threads:   o.Threads,
		Seamless:  o.Seamless,
		Normalize: o.Normalize && (o.OutputType == "height" || o.OutputType == "alpha"),
	})

	var imgErr error
	switch o.OutputType {
	case "normal":
		imgErr = render.SaveNormalMapPNG(o.Out, heights, o.Width, o.Height, render.NormalMapOptions{
			Strength: o.Strength,
			Seamless: o.Seamless,
			Threads:  o.Threads,
		})
	case "height":
		imgErr = render.SaveHeightMapPNG(o.Out, heights, o.Width, o.Height, render.HeightMapOptions{
			Threads: o.Threads,
		})
	case "alpha":
		imgErr = render.SaveAlphaMapPNG(o.Out, heights, o.Width, o.Height, render.AlphaMapOptions{
			Threads: o.Threads,
		})
	default:
		imgErr = fmt.Errorf("unsupported output: %q", o.OutputType)
	}
	if imgErr != nil {
		fmt.Fprintln(os.Stderr, "error:", imgErr)
		os.Exit(1)
	}

	absOut, _ := filepath.Abs(o.Out)
	fmt.Println("wrote", absOut)
}
