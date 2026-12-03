package kir

// The receiver is retained before operand preparation. Stable storage may be
// observed while scalar snapshots are made, but cannot be mutated or consumed
// by a later operand. Mutation begins only after every operand has completed.
func stagedOwnedArrayRangeUses(e Expression, functions map[string]Function,
	visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	combined := map[string]OwnershipMode{}
	root, stable := mutableOwnerRoot(e.Arguments[0])
	for i, a := range e.Arguments {
		local := map[string]OwnershipMode{}
		if i > 0 && stable {
			local[root.Name] = OwnershipBorrow
		}
		if err := visit(a, OwnershipBorrow, local); err != nil {
			return nil, err
		}
		for name, mode := range local {
			prior := combined[name]
			switch {
			case prior == OwnershipConsume || mode == OwnershipConsume:
				combined[name] = OwnershipConsume
			case prior == OwnershipBorrowMut || mode == OwnershipBorrowMut:
				combined[name] = OwnershipBorrowMut
			case prior == OwnershipBorrow || mode == OwnershipBorrow:
				combined[name] = OwnershipBorrow
			}
		}
	}
	if stable {
		combined[root.Name] = OwnershipBorrowMut
	}
	return combined, nil
}

func validateOwnedArrayRangeFlow(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for _, a := range e.Arguments {
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
	}
	if root, stable := mutableOwnerRoot(e.Arguments[0]); stable {
		if err := validateOwnerNotObserved(root.Name, flow); err != nil {
			return err
		}
		return validateMutableBorrow(root.Name, flow)
	}
	return nil
}
