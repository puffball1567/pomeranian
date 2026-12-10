package kir

import "fmt"

// C++ argument/operand evaluation order must not decide an owner's lifetime.
// Conservatively reject an expression containing both an exclusive use and
// another use of the same owner, including nested calls and explicit moves.
// Explicitly staged scalar operations end their transient borrows per operand;
// other operations can be sequenced by front ends in separate statements.
func validateOwnershipValue(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	uses := map[string]OwnershipMode{}
	merge := func(uses map[string]OwnershipMode, name string, mode OwnershipMode) error {
		if prior, ok := uses[name]; ok && (exclusiveOwnership(prior) || exclusiveOwnership(mode)) {
			return fmt.Errorf("ownership alias %s is incompatible within one expression", name)
		}
		uses[name] = mode
		return nil
	}
	var visit func(Expression, OwnershipMode, map[string]OwnershipMode) error
	visit = func(expr Expression, mode OwnershipMode, uses map[string]OwnershipMode) error {
		if atomicMethod(expr.Op) != "" && !isSharedAtomic(expr.Arguments[0].Type) {
			storage := expr.Arguments[0].Name
			if flow.readOnly[storage] || flow.modes[storage] == OwnershipBorrow || flow.modes[storage] == OwnershipBorrowMut {
				return fmt.Errorf("atomic storage %s requires a mutable value binding", storage)
			}
		}
		if atomicCompareExchangeRef(expr.Op) {
			expected := expr.Arguments[1].Name
			if flow.readOnly[expected] || flow.modes[expected] == OwnershipBorrow || flow.modes[expected] == OwnershipBorrowMut {
				return fmt.Errorf("atomic expected %s requires a mutable value binding", expected)
			}
			// The desired value is copied before either argument is borrowed.
			local := map[string]OwnershipMode{}
			if err := visit(expr.Arguments[2], OwnershipBorrow, local); err != nil {
				return err
			}
			for _, name := range []string{expr.Arguments[0].Name, expected} {
				if local[name] == OwnershipBorrow {
					delete(local, name)
				}
				if err := merge(local, name, OwnershipBorrowMut); err != nil {
					return err
				}
			}
			for name, mode := range local {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if borrowedArrayAlgorithm(expr.Op) {
			staged, err := borrowedArrayUses(expr, functions, visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if expr.SnapshotArguments && snapshotOwnerCall(expr, functions) {
			staged, err := snapshotOwnerUses(expr, functions, visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if stagedArrayAlgorithm(flow.function, expr) {
			staged, err := stagedValueOwnershipOrder(expr, functions, arrayCallbackOrder(expr), visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if stagedReadOnlyOwnedArray(expr) || ownedArrayPredicatePartition(expr.Op) || ownedArrayCoreMutation(expr.Op) {
			staged, err := stagedOwnedArrayCallbackUses(expr, functions, visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if orderedOwnerValue(expr, functions) || nativeEnumFlags(expr.Op) || expr.Op == "bit-transform" || lazyOwnershipExpression(expr) || expr.Op == "record-merge" || expr.Op == "tuple-concat" || tupleTransformOperation(expr.Op) || expr.Op == "float-neighbor" || expr.Op == "minmax" && isFloating(expr.Type) || dynamicCollectionOperation(expr.Op) || expr.Op == "dynamic-concat" || checkedFixedArrayOperation(expr.Op) || mapPredicateOperation(expr.Op) {
			staged, err := stagedValueOwnership(expr, functions, visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if expr.Op == "variable" && isScalarRef(expr.Type) {
			for _, root := range flow.references[expr.Name] {
				if err := merge(uses, root, OwnershipBorrow); err != nil {
					return err
				}
			}
			return nil
		}
		if ownedArrayTransfer(expr.Op) {
			local, err := ownedArrayTransferUses(expr, flow, visit, merge)
			if err != nil {
				return err
			}
			for name, mode := range local {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if ownedArraySplice(expr.Op) {
			staged, err := stagedOwnedArraySpliceUses(expr, visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if ownedArrayRangeMutation(expr.Op) {
			staged, err := stagedOwnedArrayRangeUses(expr, functions, visit)
			if err != nil {
				return err
			}
			for name, mode := range staged {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if ownedArrayMutation(expr.Op) {
			local := map[string]OwnershipMode{}
			for i, a := range expr.Arguments[1:] {
				if err := visit(a, ownershipArgumentMode(expr, i+1, functions), local); err != nil {
					return err
				}
			}
			owner := expr.Arguments[0]
			root, stable := mutableOwnerRoot(owner)
			if stable && local[root.Name] == OwnershipBorrow {
				delete(local, root.Name)
			}
			if err := visit(owner, OwnershipBorrowMut, local); err != nil {
				return err
			}
			for name, mode := range local {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if expr.Op == "owned-write" || expr.Op == "bounded-write" {
			local := map[string]OwnershipMode{}
			if err := visit(expr.Arguments[1], OwnershipBorrow, local); err != nil {
				return err
			}
			owner := expr.Arguments[0]
			root, _ := mutableOwnerRoot(owner)
			// Read-modify-write is ordered internally; do not extend RHS
			// read borrows over the replacement. Nested exclusive uses of
			// this owner and aliases outside this write remain forbidden.
			if local[root.Name] == OwnershipBorrow {
				delete(local, root.Name)
			}
			if err := visit(owner, OwnershipBorrowMut, local); err != nil {
				return err
			}
			for name, mode := range local {
				if err := merge(uses, name, mode); err != nil {
					return err
				}
			}
			return nil
		}
		if isMoveOnly(expr.Type) && expr.Op == "record-field" && mode != OwnershipBorrow {
			if temporaryOwnerFieldArgument(expr) {
				// The independent record is retained by call staging. Its
				// construction/selection still carries all source transfers,
				// including when the field itself moves to a new owner.
				return visit(expr.Arguments[0], OwnershipBorrow, uses)
			}
			if root, stable := mutableOwnerRoot(expr); mode == OwnershipBorrowMut && stable {
				if err := validateOwnerNotObserved(root.Name, flow); err != nil {
					return err
				}
				return merge(uses, root.Name, mode)
			}
			return fmt.Errorf("owner fields require a stable mutable borrow; partial moves are not supported")
		}

		// A mutable value-reference argument can alias an ordinary scalar or
		// aggregate read in an unsequenced sibling. Copied/consumed independent
		// values are reads here; only actual mutable references are exclusive.
		if expr.Op == "variable" && !isOwnershipBearing(expr.Type) && !isScalarRef(expr.Type) {
			use := OwnershipBorrow
			if mode == OwnershipBorrowMut {
				use = mode
			}
			return merge(uses, expr.Name, use)
		}
		if expr.Op == "variable" && isOwnershipBearing(expr.Type) {
			if exclusiveOwnership(mode) {
				if err := validateOwnerNotObserved(expr.Name, flow); err != nil {
					return err
				}
			}
			return merge(uses, expr.Name, mode)
		}
		for i, argument := range expr.Arguments {
			argumentMode := ownershipArgumentMode(expr, i, functions)
			if err := visit(argument, argumentMode, uses); err != nil {
				return err
			}
		}
		return nil
	}
	mode := OwnershipBorrow
	if isMoveOnly(e.Type) {
		mode = OwnershipConsume
	}
	if err := visit(e, mode, uses); err != nil {
		return err
	}
	if err := validateOwnershipExpression(e, flow, functions); err != nil {
		return err
	}
	// A concrete owner cannot be copied by declaration, assignment, or return.
	if isMoveOnly(e.Type) && e.Op == "variable" {
		if flow.modes[e.Name] == OwnershipBorrow || flow.modes[e.Name] == OwnershipBorrowMut {
			return fmt.Errorf("borrowed value %s cannot be consumed", e.Name)
		}
		flow.moved[e.Name] = true
	}
	return nil
}

func exclusiveOwnership(mode OwnershipMode) bool {
	return mode == OwnershipConsume || mode == OwnershipBorrowMut
}

func expressionUsesName(e Expression, name string) bool {
	if isVariableNamed(e, name) {
		return true
	}
	for _, a := range e.Arguments {
		if expressionUsesName(a, name) {
			return true
		}
	}
	return false
}
