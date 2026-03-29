package noise

// Normalize01 scales a slice of [0,1]-ish values to full [0,1] range.
// Intended for height/alpha outputs.
func Normalize01(values []float64) {
	normalize01(values)
}
