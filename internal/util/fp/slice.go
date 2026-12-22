package fp

// Adds elements to a slice, returning a new slice.
func Extend[T any](s []T, v ...T) []T {
	next := make([]T, len(s)+len(v))
	copy(next, s)
	copy(next[len(s):], v)
	return next
}
