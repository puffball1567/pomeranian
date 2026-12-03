package kir

// Only direct Box/owning-array fields of a stable whole record may be retained.
// Their storage is borrowed; moving a field out of that record is not allowed.
func projectedSnapshotOwner(e Expression, mode OwnershipMode) bool {
	if mode != OwnershipBorrow && mode != OwnershipBorrowMut {
		return false
	}
	return (isOwnedScalar(e.Type) || isOwnedArray(e.Type)) && ownerRecordProjection(e) && e.Arguments[0].Op == "variable"
}

func retainedSnapshotOwner(e Expression, mode OwnershipMode) bool {
	return namedSnapshotOwner(e, mode) || projectedSnapshotOwner(e, mode)
}

func retainedSnapshotRoot(e Expression) Expression {
	if e.Op == "record-field" {
		return e.Arguments[0]
	}
	return e
}
