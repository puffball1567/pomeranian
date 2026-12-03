package kir

import "fmt"

func ownedArraySegment(op string) bool {
	return op == "dynamic-box-extract-range" || op == "dynamic-box-erase-range" || op == "dynamic-box-rotate-at"
}

func validateOwnedArraySegment(e Expression) error {
	count := len(e.Arguments)
	if count < 2 || count > 3 || e.Op == "dynamic-box-rotate-at" && count != 2 {
		return fmt.Errorf("array Box segment operand count mismatch")
	}
	if !isOwnedArray(e.Arguments[0].Type) {
		return fmt.Errorf("array Box segment requires an owning array")
	}
	want := TypeI64
	if e.Op == "dynamic-box-extract-range" {
		want = e.Arguments[0].Type
	}
	if e.Type != want {
		return fmt.Errorf("array Box segment result mismatch")
	}
	for _, index := range e.Arguments[1:] {
		if index.Type != TypeI64 {
			return fmt.Errorf("array Box segment positions must be int64")
		}
	}
	return nil
}
