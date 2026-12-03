package kir

// Queries borrow the owner vector read-only and pass independent payload values
// to their predicate. No element owner or reference enters the callback.
func ownedArrayQuery(op string) bool {
	return op == "dynamic-box-find-index" || op == "dynamic-box-find-last-index" || op == "dynamic-box-some" || op == "dynamic-box-every"
}

func ownedArrayQueryResult(op string) Type {
	if op == "dynamic-box-some" || op == "dynamic-box-every" {
		return TypeBool
	}
	return TypeI64
}
