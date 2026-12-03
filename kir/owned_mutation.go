package kir

import "fmt"

// A mutable borrow updates the payload without allocating a new Box,
// transferring the owner, or exposing a reference. String values may allocate
// character storage under the normal independent-value policy.
func validateOwnedWrite(e Expression) error {
	if e.Type != TypeVoid || len(e.Arguments) != 2 {
		return fmt.Errorf("owned-write requires two arguments and a void result")
	}
	owner, value := e.Arguments[0], e.Arguments[1]
	element, ok := ownedScalarElement(owner.Type)
	if !ok || !assignable(element, value.Type) {
		return fmt.Errorf("owned-write requires a matching scalar payload")
	}
	if _, stable := mutableOwnerRoot(owner); !stable {
		return fmt.Errorf("owned-write requires a Box variable or field of an existing owning record")
	}
	if value.Op == "constant" && isRuntimeInteger(element) {
		return validateIntegerConstant(element, value.Value)
	}
	return nil
}

// Detect a mutation at this expression node. The statement walker supplies the
// recursive traversal; RHS validation can use the recursive expression helper.
func expressionMutatesOwner(e Expression, name string, functions map[string]Function) bool {
	if ownedArrayMutation(e.Op) || e.Op == "owned-write" || e.Op == "bounded-write" {
		receivers := 1
		if ownedArrayTransfer(e.Op) {
			receivers = 2
		}
		for i := 0; i < receivers && i < len(e.Arguments); i++ {
			if ownerRootNamed(e.Arguments[i], name) {
				return true
			}
		}
	}
	if borrowedArrayAlgorithm(e.Op) {
		for i, a := range e.Arguments {
			if p, ok := borrowedArrayParameter(e, i, functions); ok && p.Ownership == OwnershipBorrowMut && ownerRootNamed(a, name) {
				return true
			}
		}
	}
	if e.Op == "call" {
		callee := functions[e.Target]
		for i, a := range e.Arguments {
			if i < len(callee.Parameters) && callee.Parameters[i].Ownership == OwnershipBorrowMut && (isVariableNamed(a, name) || ownerRootNamed(a, name)) {
				return true
			}
		}
	}
	return false
}

func expressionMutatesName(e Expression, name string, functions map[string]Function) bool {
	if expressionMutatesOwner(e, name, functions) {
		return true
	}
	for _, a := range e.Arguments {
		if expressionMutatesName(a, name, functions) {
			return true
		}
	}
	return false
}

func statementsMutateName(body []Statement, name string, functions map[string]Function) bool {
	if statementsWriteOwnedRecord(body, name) {
		return true
	}
	mutated := false
	walkStatementExpressions(body, func(e Expression) {
		if expressionMutatesOwner(e, name, functions) {
			mutated = true
		}
	})
	return mutated
}

func validateMutableBorrow(name string, flow *ownershipFlow) error {
	if flow.readOnly[name] {
		return fmt.Errorf("read-only local %s cannot become mutable", name)
	}
	if flow.modes[name] == OwnershipBorrow {
		return fmt.Errorf("read-only borrow %s cannot become mutable", name)
	}
	return nil
}
