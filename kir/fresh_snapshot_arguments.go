package kir

// A whole argument finishes in its own full-expression before the next operand.
// These operations produce independent owning values. Child types, aliases,
// references and transfers still pass ordinary expression/ownership validation.
// Unlike operand-tree staging, this proof never copies an intermediate owner.
func materializedSnapshotOwner(e Expression) bool {
	if !ownerSelectionType(e.Type) {
		return false
	}
	switch e.Op {
	case "owned-new":
		return isOwnedScalar(e.Type)
	case "bounded-new":
		return isBoundedBox(e.Type)
	case "dynamic-new", "dynamic-append", "dynamic-concat", "dynamic-reversed", "dynamic-slice",
		"dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-extract-if":
		return isOwnedArray(e.Type)
	case "record-new", "record-merge", "dynamic-box-splice":
		return isOwnedRecord(e.Type)
	case "call", "select":
		return true
	}
	return false
}
