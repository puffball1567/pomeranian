package kir

func ownedArrayPredicatePartition(op string) bool {
	return op == "dynamic-box-extract-if" || op == "dynamic-box-remove-if"
}

// Receiver, callable and value captures are fully prepared in source order.
// The source is retained while captures are prepared; no view may span mutation.
func validateOwnedArrayPredicatePartitionFlow(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for _, i := range arrayCallbackOrder(e) {
		if err := validateOwnershipExpression(e.Arguments[i], flow, functions); err != nil {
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
