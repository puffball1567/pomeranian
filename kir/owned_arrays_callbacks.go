package kir

import "fmt"

func ownedArrayCallback(op string) bool {
	return ownedArrayPredicatePartition(op) || ownedArrayFind(op) || op == "dynamic-box-for-each" || ownedArrayMap(op) || ownedArrayFold(op) || ownedArrayQuery(op) || ownedArraySort(op) || op == "dynamic-box-transform" || op == "dynamic-box-retain" || op == "dynamic-box-count-if"
}

func validateOwnedArrayCallbackForFunction(function Function, e Expression) error {
	if ownedArrayFind(e.Op) {
		return validateOwnedArrayFind(function, e)
	}
	if ownedArrayMap(e.Op) {
		return validateOwnedArrayMap(function, e)
	}
	if ownedArrayFold(e.Op) {
		return validateOwnedArrayFold(function, e)
	}
	expected := TypeI64
	if e.Op == "dynamic-box-extract-if" && len(e.Arguments) > 0 {
		expected = e.Arguments[0].Type
	}
	if e.Op == "dynamic-box-for-each" {
		expected = TypeVoid
	}
	if ownedArrayQuery(e.Op) {
		expected = ownedArrayQueryResult(e.Op)
	}
	if len(e.Arguments) < 2 || e.Type != expected {
		return fmt.Errorf("array Box callback requires array/callback operands and the operation result type")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok || !nonnullAlgorithmCallback(e.Arguments[1]) {
		return fmt.Errorf("array Box callback requires an owning array and proven non-null callback")
	}
	params, result, ok := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - 2
	if !ok || len(params) != captures+1 && len(params) != captures+2 {
		return fmt.Errorf("array Box callback parameter count mismatch")
	}
	for i, capture := range e.Arguments[2:] {
		if params[i] != capture.Type || !scalarLoopValueType(function, capture.Type) {
			return fmt.Errorf("array Box callback captures require matching independent copyable values")
		}
	}
	if ownedArraySort(e.Op) {
		return validateOwnedArraySortCallback(function, e, payload, params, result)
	}
	if params[captures] != payload || len(params) == captures+2 && params[captures+1] != TypeI64 {
		return fmt.Errorf("array Box callback requires (payload[, index:int64]) parameters")
	}
	want := TypeBool
	if e.Op == "dynamic-box-for-each" {
		want = TypeVoid
	}
	if e.Op == "dynamic-box-transform" {
		want = payload
	}
	if result != want {
		return fmt.Errorf("array Box callback result type mismatch")
	}
	return nil
}
