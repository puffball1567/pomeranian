package kir

import "fmt"

type foreignPointerShape struct {
	array, constant, optional bool
}

func foreignPointerMode(mode string) (foreignPointerShape, bool) {
	switch mode {
	case "array-pointer-copy":
		return foreignPointerShape{array: true}, true
	case "array-const-pointer-copy":
		return foreignPointerShape{array: true, constant: true}, true
	case "value-pointer-copy":
		return foreignPointerShape{}, true
	case "value-const-pointer-copy":
		return foreignPointerShape{constant: true}, true
	case "optional-array-pointer-copy":
		return foreignPointerShape{array: true, optional: true}, true
	case "optional-array-const-pointer-copy":
		return foreignPointerShape{array: true, constant: true, optional: true}, true
	case "optional-value-pointer-copy":
		return foreignPointerShape{optional: true}, true
	case "optional-value-const-pointer-copy":
		return foreignPointerShape{constant: true, optional: true}, true
	default:
		return foreignPointerShape{}, false
	}
}

func foreignPointerResultMode(mode string) bool {
	_, ok := foreignPointerMode(mode)
	return ok
}

// Optionality is represented by a source wrapper record, not a native ABI type.
func foreignPointerValue(function Function) (Type, error) {
	shape, _ := foreignPointerMode(function.ForeignCPP.ResultPassing)
	if !shape.optional {
		return function.Result, nil
	}
	value, ok := foreignPointerOptionalValue(function.Result)
	if !ok {
		return "", fmt.Errorf("optional pointer-copy requires exactly {present: boolean, value: copied type}")
	}
	return value, nil
}

// The extent is a reviewed external precondition, not information carried by a
// raw pointer. Copy before input snapshots expire; never release native storage.
func validateForeignPointerResult(function Function) error {
	shape, ok := foreignPointerMode(function.ForeignCPP.ResultPassing)
	if !ok || function.ForeignCPP.ResultLifetime != "until-copy" {
		return fmt.Errorf("pointer-copy requires a supported mode and until-copy lifetime")
	}
	value, err := foreignPointerValue(function)
	if err != nil {
		return err
	}
	if !shape.array {
		if !isRuntimeInteger(value) {
			return fmt.Errorf("value pointer-copy requires a fixed-width integer value")
		}
		return nil
	}
	limit := uint64(4096)
	if shape.optional {
		limit-- // The presence flag shares the existing source aggregate budget.
	}
	n, element, array := ArrayInfo(value)
	if !array || n > limit || !isRuntimeInteger(element) {
		return fmt.Errorf("array pointer-copy requires a flat fixed-integer array of 0..%d elements", limit)
	}
	return nil
}
