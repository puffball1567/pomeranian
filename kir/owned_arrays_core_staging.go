package kir

// Core mutators stage their receiver and every operand once, before mutation.
// A stable receiver stays borrowed while independent payload/index snapshots
// are prepared. Transient factory borrows end between stages.
func ownedArrayCoreMutation(op string) bool {
	return ownedArrayInsert(op) || ownedArrayLayout(op) || ownedArrayExtraction(op) ||
		op == "dynamic-box-write" || op == "dynamic-box-replace" || op == "dynamic-box-reserve"
}

func validateOwnedArrayCoreFlow(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for i, a := range e.Arguments {
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
		if ownedArrayArgumentMode(e, i) == OwnershipConsume {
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
