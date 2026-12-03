package kir

import "fmt"

func ownedArrayLayout(op string) bool {
	return op == "dynamic-box-swap" || op == "dynamic-box-move" || op == "dynamic-box-clear" || op == "dynamic-box-truncate"
}

// Metadata is checked by the common owning-array validator before dispatch.
func validateOwnedArrayLayout(e Expression) error {
	count := 3
	if e.Op == "dynamic-box-clear" {
		count = 1
	} else if e.Op == "dynamic-box-truncate" {
		count = 2
	}
	if len(e.Arguments) != count || !isOwnedArray(e.Arguments[0].Type) {
		return fmt.Errorf("array Box layout operation requires an owning array and matching arity")
	}
	for _, index := range e.Arguments[1:] {
		if !isRuntimeInteger(index.Type) {
			return fmt.Errorf("array Box layout positions require fixed-width integers")
		}
	}
	want := TypeBool
	if e.Op == "dynamic-box-clear" {
		want = TypeI64
	}
	if e.Type != want {
		return fmt.Errorf("array Box layout result mismatch")
	}
	return nil
}
