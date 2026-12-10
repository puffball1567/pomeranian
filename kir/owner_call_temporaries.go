package kir

// An independent owner can be materialized before later call operands and
// retained through the callee. References, shared handles and named-record partial transfers
// need different lifetime rules and are deliberately excluded from this proof.
// Type checking, inferred parameter modes and ordinary ownership flow still
// validate the call and every transfer.
func ownerCallRValue(e Expression) bool {
	if !ownerSelectionType(e.Type) || e.Op == "variable" {
		return false
	}
	switch e.Op {
	case "dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-extract-if":
		return isOwnedArray(e.Type)
	case "dynamic-box-splice":
		// The checked result owns detached storage. Borrowing the receiver
		// does not tie the result's lifetime to it; splice validates and
		// stages every receiver, position and transferred insertion itself.
		return isOwnedRecord(e.Type)
	case "owned-new", "bounded-new":
		return len(e.Arguments) == 1 && independentOwnerCallValue(e.Arguments[0])
	case "select":
		return len(e.Arguments) == 3 && independentOwnerCallValue(e.Arguments[0]) &&
			e.Arguments[1].Type == e.Type && e.Arguments[2].Type == e.Type &&
			wholeOwnerCallArgument(e.Arguments[1]) && wholeOwnerCallArgument(e.Arguments[2])
	case "dynamic-new", "dynamic-append", "dynamic-concat", "dynamic-reversed", "dynamic-slice":
		if !isOwnedArray(e.Type) {
			return false
		}
	case "record-new", "record-merge":
		if !isOwnedRecord(e.Type) {
			return false
		}
	case "call":
		for _, typ := range e.TypeArguments {
			if !genericFunctionValueArgument(typ) {
				return false
			}
		}
	default:
		return false
	}
	for _, a := range e.Arguments {
		if wholeOwnerCallArgument(a) || e.Op == "call" && (stableOwnerFieldArgument(a) || temporaryOwnerFieldArgument(a)) {
			continue
		}
		if !independentOwnerCallValue(a) {
			return false
		}
	}
	return true
}

func wholeOwnerCallArgument(e Expression) bool {
	return ownerSelectionType(e.Type) && (e.Op == "variable" || ownerCallRValue(e) || temporaryOwnerFieldArgument(e))
}

func independentOwnerCallValue(e Expression) bool {
	return !isOwnershipBearing(e.Type) && !isScalarRef(e.Type) && !synchronizedCapability(e.Type) &&
		conditionalBoxArgument(e) && stableOwnerValueOperand(e)
}

// Reading a scalar makes an independent snapshot. Staging the observation,
// rather than its owner, destroys temporary storage before the next operand.
func scalarBoxSnapshotOperand(e Expression) bool {
	return e.Op == "owned-read" && len(e.Arguments) == 1 &&
		isOwnedScalar(e.Arguments[0].Type) &&
		(wholeOwnerCallArgument(e.Arguments[0]) || ownerRecordProjection(e.Arguments[0]) &&
			wholeOwnerCallArgument(e.Arguments[0].Arguments[0]))
}
