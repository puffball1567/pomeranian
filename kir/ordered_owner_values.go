package kir

// Only independent results may end transient receiver borrows per operand.
// References, ownership transfers and nested capabilities cannot become value
// snapshots merely because their enclosing operation has a concrete type.
func orderedOwnerCopyType(typ Type) bool {
	return validValueType(typ, nil) && !typeUses(typ, func(t Type) bool {
		return isOwnershipBearing(t) || isScalarRef(t) || synchronizedCapability(t)
	})
}

func containsNoConsumeCall(e Expression, functions map[string]Function) bool {
	if borrowedArrayAlgorithm(e.Op) {
		return true
	}
	if e.Op == "call" {
		for _, p := range functions[e.Target].Parameters {
			if p.NoConsume {
				return true
			}
		}
	}
	for _, a := range e.Arguments {
		if containsNoConsumeCall(a, functions) {
			return true
		}
	}
	return false
}

func orderedOwnerValue(e Expression, functions map[string]Function) bool {
	if e.Op != "array-new" && e.Op != "dynamic-new" && (e.Op != "binary" || e.Operator == "&&" || e.Operator == "||") {
		return false
	}
	if !orderedOwnerCopyType(e.Type) {
		return false
	}
	for _, a := range e.Arguments {
		if !orderedOwnerCopyType(a.Type) {
			return false
		}
	}
	return containsNoConsumeCall(e, functions)
}
