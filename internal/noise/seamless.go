package noise

// seamless2D takes an arbitrary sampler f(x,y) and returns a tileable value over
// the rectangle [0, periodX] x [0, periodY] by blending 4 shifted samples.
// tx and ty are in [0,1] corresponding to x/periodX and y/periodY.
func seamless2D(f func(x, y float64) float64, x, y, periodX, periodY, tx, ty float64) float64 {
	a := f(x, y)
	b := f(x-periodX, y)
	c := f(x, y-periodY)
	d := f(x-periodX, y-periodY)

	x1 := lerp(a, b, tx)
	x2 := lerp(c, d, tx)
	return lerp(x1, x2, ty)
}
