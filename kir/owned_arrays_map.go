package kir

import "fmt"

func ownedArrayMap(op string) bool {
	return op == "dynamic-box-map" || op == "dynamic-box-flat-map"
}

// Owner arrays remain borrowed; mapping produces independently owned copyable
// values, never cloned Box handles or references into the original storage.
func validateOwnedArrayMap(function Function, e Expression) error {
	if len(e.Arguments) < 2 || !nonnullAlgorithmCallback(e.Arguments[1]) {
		return fmt.Errorf("array Box map requires array and proven non-null callback")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	params, result, callable := FunctionInfo(e.Arguments[1].Type)
	captures := len(e.Arguments) - 2
	if !ok || !callable || (len(params) != captures+1 && len(params) != captures+2) {
		return fmt.Errorf("array Box map requires a payload callback with matching captures")
	}
	for i, capture := range e.Arguments[2:] {
		if params[i] != capture.Type || !scalarLoopValueType(function, capture.Type) {
			return fmt.Errorf("array Box map captures require matching independent copyable values")
		}
	}
	if params[captures] != payload || len(params) == captures+2 && params[captures+1] != TypeI64 {
		return fmt.Errorf("array Box map requires (payload[, index:int64]) callback parameters")
	}
	element := result
	if e.Op == "dynamic-box-flat-map" {
		var valid bool
		element, valid = dynamicFlatMapElement(result)
		if !valid {
			return fmt.Errorf("array Box flatMap callback must return a fixed or dynamic copyable array")
		}
	}
	if element == "" || element == TypeVoid || !scalarLoopValueType(function, element) || !isDynamicArray(e.Type) || e.Type != DynamicArrayType(element) {
		return fmt.Errorf("array Box map result requires a matching Array of independent copyable values")
	}
	return nil
}
