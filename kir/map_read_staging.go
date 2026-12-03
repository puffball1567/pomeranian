package kir

// Borrow a stable string key through lookup or erase. A fallback expression
// can run before lookup, so only a read-only fallback leaves the key borrowable.
func cppBorrowMapReadKey(e Expression, index int) bool {
	if index != 1 || e.Arguments[index].Type != TypeString {
		return false
	}
	switch e.Op {
	case "map-get", "map-has", "map-delete", "map-take":
		return cppStableValueOperand(e.Arguments[index])
	case "map-get-or":
		return cppStableValueOperand(e.Arguments[index]) && cppReadOnlyOperand(e.Arguments[2])
	}
	return false
}
