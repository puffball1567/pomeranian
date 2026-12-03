package kir

// A whole-value self-assignment can reuse its owning buffer when the remaining
// operands neither observe the old binding nor execute unknown/effectful code.
// Other assignments, borrowed parameters and general expression trees retain
// independent snapshots. This is a C++ lowering optimization, not a KIR move.
func cppDynamicAssignmentBindings(s Statement, f Function, bindings map[string]string) map[string]string {
	if s.Op != "assign" || s.Value == nil || s.Value.Op != "dynamic-append" || !isDynamicArray(s.Value.Type) || len(s.Value.Arguments) < 2 {
		return bindings
	}
	return cppSelfEditBindings(s, *s.Value, f, bindings)
}
