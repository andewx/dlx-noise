package render

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

// NormalMapOptions controls normal-map generation.
type NormalMapOptions struct {
	Strength float64
	Seamless bool
	Threads  int
}

// SaveNormalMapPNG writes an RGB normal map with Z in the blue channel.
func SaveNormalMapPNG(path string, heights []float64, width, height int, opts NormalMapOptions) error {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	if opts.Threads <= 0 {
		opts.Threads = runtime.NumCPU()
	}
	if opts.Strength <= 0 {
		opts.Strength = 1
	}

	sample := func(x, y int) float64 {
		if opts.Seamless {
			x = (x%width + width) % width
			y = (y%height + height) % height
		} else {
			if x < 0 {
				x = 0
			}
			if x >= width {
				x = width - 1
			}
			if y < 0 {
				y = 0
			}
			if y >= height {
				y = height - 1
			}
		}
		return heights[y*width+x]
	}

	rowCh := make(chan int, opts.Threads*2)
	var wg sync.WaitGroup
	wg.Add(opts.Threads)
	for i := 0; i < opts.Threads; i++ {
		go func() {
			defer wg.Done()
			for y := range rowCh {
				for x := 0; x < width; x++ {
					hL := sample(x-1, y)
					hR := sample(x+1, y)
					hD := sample(x, y-1)
					hU := sample(x, y+1)

					dx := (hR - hL) * 0.5
					dy := (hU - hD) * 0.5

					nx := -dx * opts.Strength
					ny := -dy * opts.Strength
					nz := 1.0
					invLen := 1.0 / math.Sqrt(nx*nx+ny*ny+nz*nz)
					nx *= invLen
					ny *= invLen
					nz *= invLen

					r := uint8(clamp01(nx*0.5+0.5) * 255)
					g := uint8(clamp01(ny*0.5+0.5) * 255)
					b := uint8(clamp01(nz*0.5+0.5) * 255)

					img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
				}
			}
		}()
	}

	for y := 0; y < height; y++ {
		rowCh <- y
	}
	close(rowCh)
	wg.Wait()

	return savePNG(path, img)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
