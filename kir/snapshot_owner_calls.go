package kir

// A named receiver is stable; a fresh receiver is materialized first. Every
// other operand finishes before the final receiver borrow. Named owner
// arguments retain their identity through the final call. References retain
// separate rules. Generic value arguments
// require closed copyable instantiations and concrete resource slots.
func snapshotOwnerCall(e Expression, functions map[string]Function) bool {
	if snapshotCapturedCall(e, functions) {
		return true
	}
	if e.Op != "call" || len(e.Arguments) == 0 {
		return false
	}
	f, ok := functions[e.Target]
	if !ok || len(f.Parameters) != len(e.Arguments) || !cppStableOwnerInstantiation(e, f) {
		return false
	}
	p := f.Parameters[0]
	receiver := e.Arguments[0]
	if !p.NoConsume || !isOwnedRecord(p.Type) || receiver.Type != p.Type ||
		(p.Ownership != OwnershipBorrow && p.Ownership != OwnershipBorrowMut) {
		return false
	}
	if receiver.Op == "variable" {
		if len(e.Arguments) < 2 {
			return false
		}
	} else if !materializedSnapshotOwner(receiver) {
		return false
	}
	for i, a := range e.Arguments[1:] {
		if snapshotOwnerTemporary(a, f.Parameters[i+1].Ownership) || retainedSnapshotOwner(a, f.Parameters[i+1].Ownership) || materializedSnapshotField(a, f.Parameters[i+1].Ownership) {
			continue
		}
		if !snapshotCopyParameter(f.Parameters[i+1], len(f.TypeParameters) != 0) || !validValueType(a.Type, nil) ||
			isOwnershipBearing(a.Type) || isScalarRef(a.Type) || synchronizedCapability(a.Type) {
			return false
		}
	}
	return true
}

// A generic T is read-borrowed or consumed in the generic body. Its concrete
// instantiation here is copyable, and the staged local owns that copy. An
// exclusive generic reference cannot bind to the moved value snapshot.
func snapshotCopyParameter(p Value, generic bool) bool {
	if p.Ownership == OwnershipValue {
		return true
	}
	_, parameter := parameterTypeName(p.Type)
	return generic && parameter && (p.Ownership == OwnershipBorrow || p.Ownership == OwnershipConsume)
}

// The argument must own independent storage. A named owner is deliberately not
// materialized: doing so would consume a source binding even for a borrow.
func snapshotOwnerTemporary(e Expression, mode OwnershipMode) bool {
	if mode != OwnershipBorrow && mode != OwnershipBorrowMut && mode != OwnershipConsume {
		return false
	}
	return materializedSnapshotOwner(e)
}

func snapshotOwnerCallOrder(e Expression) []int {
	order := make([]int, 0, len(e.Arguments))
	if e.Arguments[0].Op != "variable" {
		order = append(order, 0)
	}
	for i := 1; i < len(e.Arguments); i++ {
		order = append(order, i)
	}
	if e.Arguments[0].Op == "variable" {
		order = append(order, 0)
	}
	return order
}

func validateSnapshotOwnerCall(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	if snapshotCapturedCall(e, functions) {
		return validateSnapshotCapturedCall(e, flow, functions)
	}
	receiver := e.Arguments[0]
	if receiver.Op != "variable" {
		// Creating the retained temporary can consume source bindings. Its
		// transfers must precede validation of later argument expressions.
		if err := validateOwnershipExpression(receiver, flow, functions); err != nil {
			return err
		}
	}
	for _, a := range e.Arguments[1:] {
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
	}
	// Recheck every retained name after argument evaluation, then establish
	// compatible final borrows and transfers in one invocation.
	return validateSnapshotNamedOwners(e, flow, functions)
}
