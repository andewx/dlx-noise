package render

import (
	"runtime"
	"sync"

	"github.com/andewx/dlx-noise/internal/noise"
)

// HeightFieldOptions controls height-field computation.
type HeightFieldOptions struct {
	Sampler   *noise.Sampler
	Width     int
	Height    int
	Threads   int
	Seamless  bool
	Normalize bool
}

// ComputeHeightField returns a height field in [0,1] (after optional normalization).
func ComputeHeightField(opts HeightFieldOptions) []float64 {
	if opts.Threads <= 0 {
		opts.Threads = runtime.NumCPU()
	}
	values := make([]float64, opts.Width*opts.Height)

	rowCh := make(chan int, opts.Threads*2)
	var wg sync.WaitGroup
	wg.Add(opts.Threads)
	for i := 0; i < opts.Threads; i++ {
		go func() {
			defer wg.Done()
			for y := range rowCh {
				base := y * opts.Width
				for x := 0; x < opts.Width; x++ {
					v := opts.Sampler.EvalAtPixel(x, y)
					values[base+x] = (v + 1) * 0.5
				}
			}
		}()
	}

	for y := 0; y < opts.Height; y++ {
		rowCh <- y
	}
	close(rowCh)
	wg.Wait()

	if opts.Normalize {
		noise.Normalize01(values)
	}
	return values
}
