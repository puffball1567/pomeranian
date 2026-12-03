package kir

// The single-index form retains version-1 artifact identity. Longer paths
// describe addresses in the original array rather than copied subarray values.
func arrayWriteIndices(s Statement) []Expression {
	if s.Index != nil {
		return []Expression{*s.Index}
	}
	return s.Indices
}

func arrayWriteElement(s Statement) Type {
	typ := s.Type
	for range arrayWriteIndices(s) {
		_, typ, _ = ArrayInfo(typ)
	}
	return typ
}
