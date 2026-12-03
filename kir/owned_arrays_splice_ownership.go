package kir

// Splice retains its receiver first and prepares each subsequent operand in
// order. Inserted owners move during preparation, before later operands run.
func stagedOwnedArraySpliceUses(e Expression, visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	combined := map[string]OwnershipMode{}
	root, stable := mutableOwnerRoot(e.Arguments[0])
	for i, a := range e.Arguments {
		local := map[string]OwnershipMode{}
		if i > 0 && stable {
			local[root.Name] = OwnershipBorrow
		}
		mode := OwnershipBorrow
		if i >= 3 {
			mode = OwnershipConsume
		}
		if err := visit(a, mode, local); err != nil {
			return nil, err
		}
		for name, mode := range local {
			prior := combined[name]
			switch {
			case prior == OwnershipConsume || mode == OwnershipConsume:
				combined[name] = OwnershipConsume
			case prior == OwnershipBorrowMut || mode == OwnershipBorrowMut:
				combined[name] = OwnershipBorrowMut
			default:
				combined[name] = OwnershipBorrow
			}
		}
	}
	if stable {
		combined[root.Name] = OwnershipBorrowMut
	}
	return combined, nil
}

func validateOwnedArraySpliceFlow(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for i, a := range e.Arguments {
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
		if i >= 3 {
			if err := consumeOwnedArrayOperand(a, flow); err != nil {
				return err
			}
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
