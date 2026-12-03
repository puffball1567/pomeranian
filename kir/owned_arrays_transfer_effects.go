package kir

// Only these checked intrinsics admit overlapping stable receivers. Transfers
// reject identical vector addresses before mutation; exchange safely swaps
// existing owners even in one vector. This is not an alias contract for calls
// to arbitrary user or foreign functions. Receiver construction and index
// effects retain the ordinary exclusive-use checks.
func ownedArrayTransferUses(e Expression, flow *ownershipFlow,
	visit func(Expression, OwnershipMode, map[string]OwnershipMode) error,
	merge func(map[string]OwnershipMode, string, OwnershipMode) error,
) (map[string]OwnershipMode, error) {
	local := map[string]OwnershipMode{}
	stable := map[string]bool{}
	for _, receiver := range e.Arguments[:2] {
		if root, ok := mutableOwnerRoot(receiver); ok {
			if err := validateOwnerNotObserved(root.Name, flow); err != nil {
				return nil, err
			}
			stable[root.Name] = true
		} else if err := visit(receiver, OwnershipBorrowMut, local); err != nil {
			return nil, err
		}
	}
	for root := range stable {
		if err := merge(local, root, OwnershipBorrowMut); err != nil {
			return nil, err
		}
	}
	indices := map[string]OwnershipMode{}
	for _, index := range e.Arguments[2:] {
		if err := visit(index, OwnershipBorrow, indices); err != nil {
			return nil, err
		}
	}
	for name, mode := range indices {
		if stable[name] && mode == OwnershipBorrow {
			continue // An independent index observation ends before mutation.
		}
		if err := merge(local, name, mode); err != nil {
			return nil, err
		}
	}
	return local, nil
}
