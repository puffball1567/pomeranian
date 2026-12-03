package kir

// Checked value operations and independent collection operations stage each
// operand in its own full-expression and cannot return a borrowed reference.
// Its temporary borrows end before the next operand; transfers still update
// the ordinary moved-state walk, and the strongest use remains visible to
// enclosing expressions that do not provide the same staging guarantee.
func stagedValueOwnership(e Expression, functions map[string]Function, visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	order := make([]int, len(e.Arguments))
	for i := range order {
		order[i] = i
	}
	return stagedValueOwnershipOrder(e, functions, order, visit)
}

func stagedValueOwnershipOrder(e Expression, functions map[string]Function, order []int, visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	combined := map[string]OwnershipMode{}
	for _, i := range order {
		argument := e.Arguments[i]
		local := map[string]OwnershipMode{}
		if err := visit(argument, ownershipArgumentMode(e, i, functions), local); err != nil {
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
			default:
				combined[name] = mode
			}
		}
	}
	return combined, nil
}
