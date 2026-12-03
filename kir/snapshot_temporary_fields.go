package kir

// Retain the whole independent record, not an extracted field temporary. This
// keeps its other fields live through argument evaluation and invocation.
func materializedSnapshotField(e Expression, mode OwnershipMode) bool {
	return (mode == OwnershipBorrow || mode == OwnershipBorrowMut || mode == OwnershipConsume) &&
		temporaryOwnerFieldArgument(e)
}
