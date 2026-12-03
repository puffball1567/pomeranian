package kir

// A borrowed environment may contain several receiver roots, after immutable
// value captures. Every receiver is stable; all other operands finish before
// establishing the final compatible borrows. The one-leading-receiver profile
// remains governed by snapshotOwnerCall's existing rules.
func snapshotCapturedCall(e Expression, functions map[string]Function) bool {
	if e.Op != "call" || !e.SnapshotArguments {
		return false
	}
	f, ok := functions[e.Target]
	if !ok || len(e.Arguments) != len(f.Parameters) || !cppStableOwnerInstantiation(e, f) {
		return false
	}
	count, first := 0, -1
	for i, p := range f.Parameters {
		a := e.Arguments[i]
		if p.NoConsume {
			if !isOwnedRecord(p.Type) || a.Op != "variable" || a.Type != p.Type ||
				(p.Ownership != OwnershipBorrow && p.Ownership != OwnershipBorrowMut) {
				return false
			}
			if first < 0 {
				first = i
			}
			count++
			continue
		}
		if snapshotOwnerTemporary(a, p.Ownership) || retainedSnapshotOwner(a, p.Ownership) || materializedSnapshotField(a, p.Ownership) {
			continue
		}
		if !snapshotCopyParameter(p, len(f.TypeParameters) != 0) || !orderedOwnerCopyType(a.Type) {
			return false
		}
	}
	return count > 1 || count == 1 && first != 0
}

func capturedSnapshotValueOrder(e Expression, functions map[string]Function) []int {
	var order []int
	for i, a := range e.Arguments {
		if !retainedSnapshotOwner(a, functions[e.Target].Parameters[i].Ownership) {
			order = append(order, i)
		}
	}
	return order
}

func validateSnapshotCapturedCall(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	for _, i := range capturedSnapshotValueOrder(e, functions) {
		if err := validateOwnershipExpression(e.Arguments[i], flow, functions); err != nil {
			return err
		}
	}
	return validateSnapshotNamedOwners(e, flow, functions)
}
