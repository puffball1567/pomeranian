package kir

// Mutable field borrows are anchored in an existing whole-record binding. The
// containing record stays owned by its caller; only the scalar payload changes.
// Temporary/selected bases and partial ownership transfers are not admitted.
func mutableOwnerRoot(e Expression) (Expression, bool) {
	if e.Op == "variable" && isMoveOnly(e.Type) {
		return e, true
	}
	if (isOwnedScalar(e.Type) || isOwnedArray(e.Type)) && ownerRecordProjection(e) && e.Arguments[0].Op == "variable" {
		return e.Arguments[0], true
	}
	return Expression{}, false
}

func ownerRootNamed(e Expression, name string) bool {
	root, ok := mutableOwnerRoot(e)
	return ok && root.Name == name
}
