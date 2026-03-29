package render

import (
	"image"
	"image/color"
	"runtime"
	"sync"
)

// HeightMapOptions controls height-map rendering.
type HeightMapOptions struct {
	Threads int
}

// SaveHeightMapPNG writes a grayscale PNG height map.
func SaveHeightMapPNG(path string, heights []float64, width, height int, opts HeightMapOptions) error {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	if opts.Threads <= 0 {
		opts.Threads = runtime.NumCPU()
	}

	rowCh := make(chan int, opts.Threads*2)
	var wg sync.WaitGroup
	wg.Add(opts.Threads)
	for i := 0; i < opts.Threads; i++ {
		go func() {
			defer wg.Done()
			for y := range rowCh {
				base := y * width
				for x := 0; x < width; x++ {
					v := uint8(clamp01(heights[base+x]) * 255)
					img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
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
