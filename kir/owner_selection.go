package kir

import "fmt"

func ownerSelectionType(t Type) bool {
	return isOwnedArray(t) || isOwnedScalar(t) || isBoundedBox(t) || isOwnedRecord(t) || isNativeObject(t)
}

// Owner selection creates an independent destination owner. Only the reached
// branch transfers or constructs it; references and named-record field moves are
// deliberately excluded. General expression validation checks every child.
func ownerSelectionBranch(e Expression) bool {
	if !ownerSelectionType(e.Type) {
		return false
	}
	switch e.Op {
	case "dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-extract-if":
		return isOwnedArray(e.Type)
	case "dynamic-box-splice":
		return ownerCallRValue(e)
	case "record-field":
		return temporaryOwnerFieldArgument(e)
	case "variable":
		return true
	case "owned-new", "bounded-new":
		return len(e.Arguments) == 1 && conditionalBoxArgument(e.Arguments[0])
	case "select":
		return len(e.Arguments) == 3 && conditionalBoxArgument(e.Arguments[0]) &&
			ownerSelectionBranch(e.Arguments[1]) && ownerSelectionBranch(e.Arguments[2])
	case "dynamic-new", "dynamic-append", "dynamic-concat", "dynamic-reversed", "dynamic-slice", "record-new", "record-merge", "call":
		for _, a := range e.Arguments {
			if isMoveOnly(a.Type) {
				// A stable native input uses the source factory's inferred mode;
				// independent rvalues have their own staged call lifetime.
				if isNativeObject(a.Type) {
					if e.Op != "call" || !nativeOwnerArgument(a) {
						return false
					}
					continue
				}
				if e.Op == "call" && isOwnedScalar(a.Type) && ownerRecordProjection(a) {
					continue
				}
				if !ownerSelectionBranch(a) {
					return false
				}
			} else if !conditionalBoxArgument(a) {
				return false
			}
		}
		return true
	}
	return false
}

func validateSelectedOwner(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	if err := validateOwnershipExpression(e, flow, functions); err != nil {
		return err
	}
	if e.Op == "variable" {
		if err := validateOwnerNotObserved(e.Name, flow); err != nil {
			return err
		}
		if flow.modes[e.Name] == OwnershipBorrow || flow.modes[e.Name] == OwnershipBorrowMut {
			return fmt.Errorf("borrowed value %s cannot be selected as an owner", e.Name)
		}
		flow.moved[e.Name] = true
	}
	return nil
}
