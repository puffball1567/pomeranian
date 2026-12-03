package kir

import "fmt"

func ownedArraySplice(op string) bool { return op == "dynamic-box-splice" }

func ownedArraySpliceResult(array Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "removed", Type: array}})
}

func validateOwnedArraySplice(e Expression) error {
	if len(e.Arguments) < 2 {
		return fmt.Errorf("array Box splice requires a start")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok || e.Type != ownedArraySpliceResult(e.Arguments[0].Type) {
		return fmt.Errorf("array Box splice requires an owning array and checked removed-owner result")
	}
	for i, a := range e.Arguments[1:] {
		want := TypeI64
		if i >= 2 {
			want = OwnedScalarType(payload)
		}
		if a.Type != want {
			return fmt.Errorf("array Box splice requires int64 positions and matching inserted owners")
		}
	}
	return nil
}
