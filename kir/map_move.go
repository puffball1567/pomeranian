package kir

// Reuse a whole owning table only when later operands cannot observe its old
// binding or invoke unknown code. Other destinations retain independent copies.
func cppMapAssignmentBindings(s Statement, f Function, bindings map[string]string) map[string]string {
	if s.Op != "assign" || s.Value == nil || !isMap(s.Value.Type) || len(s.Value.Arguments) < 2 {
		return bindings
	}
	switch s.Value.Op {
	case "map-set", "map-delete", "map-merge", "map-omit", "map-filter":
	default:
		return bindings
	}
	return cppSelfEditBindings(s, *s.Value, f, bindings)
}
