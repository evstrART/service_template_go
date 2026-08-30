package attributeutils

// AddAttributePair adds a pair of attributes to attribute slice.g
func AddAttributePair(s []any, key string, value any) []any {
	s = append(s, key, value)

	return s
}
