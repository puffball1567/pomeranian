package kir

import "fmt"

func functionComparableValueType(function Function, typ Type) bool {
	if _, element, ok := ArrayInfo(typ); ok {
		return functionComparableValueType(function, element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if !functionComparableValueType(function, field.Type) {
				return false
			}
		}
		return true
	}
	constraint := typeParameterConstraint(function, typ)
	return genericComparableType(typ) || integerParameterConstraint(constraint) ||
		numericParameterConstraint(constraint) || constraint == "comparable" || constraint == "ordered"
}

// A symbolic field must not hide an owner behind copy-value record handling.
// Direct generic values keep their separate borrow/consume inference.
func validateGenericRecordSignature(function Function) error {
	var check func(Type) bool
	check = func(typ Type) bool {
		if _, element, ok := ArrayInfo(typ); ok {
			return check(element)
		}
		if element, ok := DynamicArrayInfo(typ); ok {
			return check(element)
		}
		if len(recordTypeParameters(typ)) != 0 {
			return genericCopyValueType(function, typ)
		}
		return true
	}
	if !check(function.Result) {
		return fmt.Errorf("generic record result requires provably copyable value fields")
	}
	for _, p := range function.Parameters {
		if !check(p.Type) {
			return fmt.Errorf("generic record parameter %s requires provably copyable value fields", p.Name)
		}
	}
	return nil
}
