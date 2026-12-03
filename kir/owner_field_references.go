package kir

// Reference origins must outlive a descriptor's lexical scope. Admission is
// structural: const roots may be observed too. Exclusive uses separately check
// the root's mutability, moved state and outstanding observations.
func scalarReferenceOwnerRoot(e Expression) (Expression, bool) {
	if !isOwnedScalar(e.Type) {
		return Expression{}, false
	}
	return mutableOwnerRoot(e)
}
