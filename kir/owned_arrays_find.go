package kir

import "fmt"

func ownedArrayFind(op string) bool {
	return op == "dynamic-box-find" || op == "dynamic-box-find-last" || ownedArrayFindFallback(op)
}

func ownedArrayFindFallback(op string) bool {
	return op == "dynamic-box-find-or" || op == "dynamic-box-find-last-or"
}

func validateOwnedArrayFind(function Function, e Expression) error {
	arity := arrayAlgorithmArity(e.Op)
	if len(e.Arguments) < arity || !nonnullAlgorithmCallback(e.Arguments[1]) {
		return fmt.Errorf("array Box find requires input, proven non-null predicate and any required fallback")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	params, result, callable := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - arity
	if !ok || !callable || result != TypeBool || len(params) != captures+1 && len(params) != captures+2 {
		return fmt.Errorf("array Box find requires (payload[, index:int64]) => boolean")
	}
	for i, captured := range e.Arguments[arity:] {
		if params[i] != captured.Type || !scalarLoopValueType(function, captured.Type) {
			return fmt.Errorf("array Box find captures require matching independent copyable values")
		}
	}
	if params[captures] != payload || len(params) == captures+2 && params[captures+1] != TypeI64 {
		return fmt.Errorf("array Box find payload/index mismatch")
	}
	expected := dynamicArrayResult(payload)
	if ownedArrayFindFallback(e.Op) {
		expected = payload
		if e.Arguments[2].Type != payload {
			return fmt.Errorf("array Box find fallback must match the payload type")
		}
	}
	if e.Type != expected {
		return fmt.Errorf("array Box find result type mismatch")
	}
	return nil
}
