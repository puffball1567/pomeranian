package kir

// Staging the independent input/environment/seed completes transient borrows.
// All receiver roots are then checked together and retained for the loop.
func borrowedArrayOwnerCall(e Expression, functions map[string]Function) Expression {
	base := borrowedArrayBase(e)
	return Expression{Op: "call", Target: e.Target, Arguments: e.Arguments[base:]}
}

func validateBorrowedArrayOwnership(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for _, i := range borrowedArrayOrder(e) {
		if p, ok := borrowedArrayParameter(e, i, functions); ok && p.NoConsume {
			continue
		}
		if err := validateOwnershipExpression(e.Arguments[i], flow, functions); err != nil {
			return err
		}
	}
	return validateSnapshotNamedOwners(borrowedArrayOwnerCall(e, functions), flow, functions)
}

func borrowedArrayUses(e Expression, functions map[string]Function, visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	var values []int
	for _, i := range borrowedArrayOrder(e) {
		if p, ok := borrowedArrayParameter(e, i, functions); ok && p.NoConsume {
			continue
		}
		values = append(values, i)
	}
	combined, err := stagedValueOwnershipOrder(e, functions, values, visit)
	if err != nil {
		return nil, err
	}
	final := map[string]OwnershipMode{}
	for i, a := range e.Arguments {
		if p, ok := borrowedArrayParameter(e, i, functions); ok && p.NoConsume {
			if err := visit(a, p.Ownership, final); err != nil {
				return nil, err
			}
		}
	}
	for name, mode := range final {
		prior := combined[name]
		switch {
		case prior == OwnershipConsume || mode == OwnershipConsume:
			combined[name] = OwnershipConsume
		case prior == OwnershipBorrowMut || mode == OwnershipBorrowMut:
			combined[name] = OwnershipBorrowMut
		default:
			combined[name] = mode
		}
	}
	return combined, nil
}
