package kir

import "fmt"

func dynamicArrayResult(t Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: t}})
}

func validateDynamicArray(e Expression) error {
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("dynamic array operation carries unrelated metadata")
	}
	if e.Op == "dynamic-concat" {
		return validateDynamicConcat(e)
	}
	if e.Op == "dynamic-new" {
		element, ok := DynamicArrayInfo(e.Type)
		if !ok || len(e.Arguments) > 4096 {
			return fmt.Errorf("dynamic literal requires an Array and at most 4096 elements")
		}
		for _, a := range e.Arguments {
			if a.Type != element {
				return fmt.Errorf("dynamic literal element mismatch")
			}
		}
		return nil
	}
	if len(e.Arguments) == 0 {
		return fmt.Errorf("dynamic operation requires operands")
	}
	element, ok := DynamicArrayInfo(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("dynamic operation requires an Array")
	}
	if isOwnedArray(e.Arguments[0].Type) && e.Op != "dynamic-len" && e.Op != "dynamic-append" {
		return fmt.Errorf("owned array access requires arrayBoxRead/Write/Replace")
	}
	switch e.Op {
	case "dynamic-len":
		if len(e.Arguments) != 1 || e.Type != TypeI64 {
			return fmt.Errorf("dynamic length requires one Array and i64 result")
		}
	case "dynamic-append":
		if len(e.Arguments) < 2 || len(e.Arguments) > 65 || e.Type != e.Arguments[0].Type {
			return fmt.Errorf("append requires 1..64 elements and matching Array result")
		}
		for _, a := range e.Arguments[1:] {
			if a.Type != element {
				return fmt.Errorf("append element mismatch")
			}
		}
	case "dynamic-read", "dynamic-write":
		count, result := 2, element
		if e.Op == "dynamic-write" {
			count, result = 3, e.Arguments[0].Type
		}
		if len(e.Arguments) != count || !isRuntimeInteger(e.Arguments[1].Type) || e.Type != dynamicArrayResult(result) {
			return fmt.Errorf("dynamic access operand/result mismatch")
		}
		if count == 3 && e.Arguments[2].Type != element {
			return fmt.Errorf("dynamic write element mismatch")
		}
	default:
		return fmt.Errorf("unsupported dynamic array operation")
	}
	return nil
}
