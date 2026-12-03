package kir

import "fmt"

func ownedArrayClone(op string) bool {
	return op == "dynamic-box-clone" || op == "dynamic-box-clone-range" || op == "dynamic-box-to-values"
}

func validateOwnedArrayClone(e Expression) error {
	count := len(e.Arguments)
	if e.Op == "dynamic-box-clone-range" {
		if count < 2 || count > 3 {
			return fmt.Errorf("array Box cloneRange requires start and optional end")
		}
	} else if count != 1 {
		return fmt.Errorf("array Box clone/toValues requires one array")
	}
	payload, ok := ownedArrayPayload(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("array Box clone requires Array<Box<T>>")
	}
	want := e.Arguments[0].Type
	if e.Op == "dynamic-box-to-values" {
		want = DynamicArrayType(payload)
	}
	if e.Type != want {
		return fmt.Errorf("array Box clone result type mismatch")
	}
	for _, index := range e.Arguments[1:] {
		if index.Type != TypeI64 {
			return fmt.Errorf("array Box cloneRange positions must be int64")
		}
	}
	return nil
}
