package convert

// Slice2Map converts a slice to a map.
// K is the map key type, V is the map value type.
// Example:
//
//	Slice2Map(users, func(u User) int { return u.ID })   // map[int]User
//	Slice2Map(users, func(u User) string { return u.Name }) // map[string]User
func Slice2Map[K comparable, V any](s []V, f func(V) K) map[K]V {
	m := make(map[K]V)
	for _, v := range s {
		m[f(v)] = v
	}
	return m
}
