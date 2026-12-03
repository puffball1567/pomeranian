package kir

import "fmt"

func ownedArraySort(op string) bool {
	return op == "dynamic-box-sort" || op == "dynamic-box-sort-by"
}

// Common ownership/capture checks precede this signature-specific contract.
func validateOwnedArraySortCallback(function Function, e Expression, payload Type, params []Type, result Type) error {
	captures := len(e.Arguments) - 2
	if e.Op == "dynamic-box-sort" {
		if len(params) != captures+2 || params[captures] != payload || params[captures+1] != payload || !satisfiesIntegerConstraint(function, result, "signedInteger") {
			return fmt.Errorf("array Box sort requires (payload, payload) => signed integer")
		}
		return nil
	}
	if (len(params) != captures+1 && len(params) != captures+2) || params[captures] != payload || len(params) == captures+2 && params[captures+1] != TypeI64 || !totalOrderValueType(function, result) {
		return fmt.Errorf("array Box sortBy requires (payload[, index:int64]) => totally ordered integer, boolean, string or native enum key")
	}
	return nil
}
