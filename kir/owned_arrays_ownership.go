package kir

import "fmt"

func consumeOwnedArrayOperand(e Expression, flow *ownershipFlow) error {
	if e.Op != "variable" {
		return nil
	}
	if err := validateOwnerNotObserved(e.Name, flow); err != nil {
		return err
	}
	if flow.modes[e.Name] == OwnershipBorrow || flow.modes[e.Name] == OwnershipBorrowMut {
		return fmt.Errorf("borrowed value %s cannot be moved into an owning array operation", e.Name)
	}
	flow.moved[e.Name] = true
	return nil
}
func validateOwnedArrayExpression(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	if ownedArrayCoreMutation(e.Op) {
		return validateOwnedArrayCoreFlow(e, flow, functions)
	}
	if ownedArrayPredicatePartition(e.Op) {
		return validateOwnedArrayPredicatePartitionFlow(e, flow, functions)
	}
	if ownedArraySplice(e.Op) {
		return validateOwnedArraySpliceFlow(e, flow, functions)
	}
	if ownedArrayTransfer(e.Op) {
		return validateOwnedArrayTransferFlow(e, flow, functions)
	}
	if ownedArrayRangeMutation(e.Op) {
		return validateOwnedArrayRangeFlow(e, flow, functions)
	}
	if ownedArrayMutation(e.Op) {
		for i, a := range e.Arguments[1:] {
			if err := validateOwnershipExpression(a, flow, functions); err != nil {
				return err
			}
			if ownedArrayArgumentMode(e, i+1) == OwnershipConsume {
				if err := consumeOwnedArrayOperand(a, flow); err != nil {
					return err
				}
			}
		}
		receiver := e.Arguments[0]
		if err := validateOwnershipExpression(receiver, flow, functions); err != nil {
			return err
		}
		if root, stable := mutableOwnerRoot(receiver); stable {
			return validateMutableBorrow(root.Name, flow)
		}
		return nil // An independent temporary remains alive throughout the operation.
	}
	if stagedReadOnlyOwnedArray(e) {
		for _, i := range arrayCallbackOrder(e) {
			if err := validateOwnershipExpression(e.Arguments[i], flow, functions); err != nil {
				return err
			}
		}
		return nil
	}
	for i, a := range e.Arguments {
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
		if ownedArrayArgumentMode(e, i) == OwnershipConsume {
			if err := consumeOwnedArrayOperand(a, flow); err != nil {
				return err
			}
		}
	}
	return nil
}
