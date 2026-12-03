package kir

// A field projection borrows an existing whole record or observes a temporary
// whole-record value. Fields of independent temporaries may transfer into a
// destination owner; named-record partial moves remain rejected.
func ownerRecordProjection(e Expression) bool {
	if e.Op != "record-field" || len(e.Arguments) != 1 || !isOwnedRecord(e.Arguments[0].Type) {
		return false
	}
	_, field, ok := RecordFieldInfo(e.Arguments[0].Type, e.Name)
	return ok && field == e.Type && ownerSelectionBranch(e.Arguments[0])
}

func readOnlyOwnerProjectionArgument(parent Expression, index int, argument Expression) bool {
	if parent.Op == "ref-new" && index == 0 {
		_, stable := scalarReferenceOwnerRoot(argument)
		return stable
	}
	if parent.Op == "record-field" && index == 0 {
		return ownerRecordProjection(parent)
	}
	return (parent.Op == "call" || parent.Op == "owned-read" && index == 0) &&
		isOwnedScalar(argument.Type) && ownerRecordProjection(argument)
}
