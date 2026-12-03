package kir

import "fmt"

func ownedArrayFold(op string) bool {
	return op == "dynamic-box-reduce" || op == "dynamic-box-reduce-right"
}

func validateOwnedArrayFold(function Function, e Expression) error {
	if len(e.Arguments) < 3 || !nonnullAlgorithmCallback(e.Arguments[1]) {
		return fmt.Errorf("array Box reduce requires array, proven non-null callback and initial value")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	params, result, callable := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - 3
	seed := e.Arguments[2].Type
	if !ok || !callable || seed == "" || seed == TypeVoid || !scalarLoopValueType(function, seed) || result != seed || e.Type != seed ||
		(len(params) != captures+2 && len(params) != captures+3) {
		return fmt.Errorf("array Box reduce requires independent copyable accumulator and matching callback/result")
	}
	for i, capture := range e.Arguments[3:] {
		if params[i] != capture.Type || !scalarLoopValueType(function, capture.Type) {
			return fmt.Errorf("array Box reduce captures require matching independent copyable values")
		}
	}
	if params[captures] != seed || params[captures+1] != payload || len(params) == captures+3 && params[captures+2] != TypeI64 {
		return fmt.Errorf("array Box reduce requires (accumulator, payload[, index:int64]) => accumulator")
	}
	return nil
}
