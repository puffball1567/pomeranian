package kir

// A checked observation copies only a bool or {ok, value}. Temporary owners end
// with the staged full expression; existing bindings retain their borrow. No
// reference or slot token escapes in the snapshot.
func stableBoundedSnapshotOperand(e Expression) bool {
	return (e.Op == "bounded-has" || e.Op == "bounded-read") &&
		len(e.Arguments) == 1 && stableBoundedSnapshotOwner(e.Arguments[0])
}

func stableBoundedSnapshotOwner(e Expression) bool {
	if !isBoundedBox(e.Type) || !ownerSelectionBranch(e) {
		return false
	}
	return e.Op == "variable" || ownerCallRValue(e)
}
