package kir

import "fmt"

func ownedArrayRangeMutation(op string) bool {
	return ownedArraySegment(op) || op == "dynamic-box-fill" || op == "dynamic-box-copy-within" || op == "dynamic-box-reverse"
}

func validateOwnedArrayRange(e Expression) error {
	if ownedArraySegment(e.Op) {
		return validateOwnedArraySegment(e)
	}
	count := len(e.Arguments)
	fill, reverse := e.Op == "dynamic-box-fill", e.Op == "dynamic-box-reverse"
	if reverse && count != 1 || !reverse && (count > 4 || fill && count < 2 || !fill && count < 3) {
		return fmt.Errorf("array Box range operand count mismatch")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok || e.Type != TypeI64 {
		return fmt.Errorf("array Box range requires an owning array and int64 count result")
	}
	start := 1
	if fill {
		start = 2
		if e.Arguments[1].Type != payload {
			return fmt.Errorf("array Box fill value must match the payload type")
		}
	}
	for _, index := range e.Arguments[start:] {
		if index.Type != TypeI64 {
			return fmt.Errorf("array Box range positions must be int64")
		}
	}
	return nil
}
