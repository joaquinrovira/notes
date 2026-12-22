package mapsets

func FromSlice[K comparable, V any](v []V, index func(v V) K) map[K]V {
	m := map[K]V{}
	for i := range v {
		m[index(v[i])] = v[i]
	}
	return m
}
