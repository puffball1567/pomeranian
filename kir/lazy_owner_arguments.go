package kir

// Temporary owners live through the observation or checked call that uses them.
// A selected owner retains its own branch-aware move join; this admission does
// not turn a borrowed result or partial field into an independent owner.
func conditionalOwnerArgument(parent Expression, index int, argument Expression) bool {
	if readOnlyOwnerProjectionArgument(parent, index, argument) {
		return true
	}
	if parent.Op == "record-merge" && isOwnedRecord(argument.Type) {
		return ownerSelectionBranch(argument)
	}
	if parent.Op == "call" {
		// A concrete native binding remains anchored through a checked direct
		// call. Lazy control changes which call runs, not its inferred mode.
		if isNativeObject(argument.Type) {
			return nativeOwnerArgument(argument)
		}
		return ownerSelectionBranch(argument)
	}
	if index != 0 {
		return false
	}
	if parent.Op == "owned-read" && isOwnedScalar(argument.Type) ||
		(parent.Op == "bounded-has" || parent.Op == "bounded-read") && isBoundedBox(argument.Type) {
		return ownerSelectionBranch(argument)
	}
	// Mutation retains a stable binding; observations return independent values.
	return argument.Op == "variable" && isBoundedBox(argument.Type) &&
		parent.Op == "bounded-write"
}
