package kir

import "fmt"

func ownedArrayValueAccess(op string) bool {
	return op == "dynamic-box-index-of" || op == "dynamic-box-last-index-of" || op == "dynamic-box-includes" || op == "dynamic-box-at"
}

func validateOwnedArrayValueAccess(e Expression) error {
	count := len(e.Arguments)
	access := e.Op == "dynamic-box-at"
	if access && count != 2 || !access && count != 2 && count != 3 {
		return fmt.Errorf("array Box value access operand count mismatch")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("array Box value access requires an owning array")
	}
	if access {
		if !isRuntimeInteger(e.Arguments[1].Type) || e.Type != dynamicArrayResult(payload) {
			return fmt.Errorf("array Box at requires an integer index and matching ok/value result")
		}
	} else {
		expected := TypeI64
		if e.Op == "dynamic-box-includes" {
			expected = TypeBool
		}
		if e.Arguments[1].Type != payload || e.Type != expected || count == 3 && e.Arguments[2].Type != TypeI64 {
			return fmt.Errorf("array Box value search requires a matching payload, optional int64 start and operation result")
		}
	}
	return nil
}
