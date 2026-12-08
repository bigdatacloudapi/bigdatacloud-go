package bigdatacloud

// Value returns the value p points at. A nil pointer returns the zero value,
// so a missing string, boolean, or number can be printed without a nil check.
func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
