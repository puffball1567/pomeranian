package kir

import "fmt"

func genericCallbackValueType(function Function, typ Type) bool {
	return genericCopyValueType(function, typ)
}

func validateFunctionGenericCallbacks(function Function) error {
	seen := map[Type]bool{}
	var check func(Type) error
	check = func(typ Type) error {
		if seen[typ] {
			return nil
		}
		seen[typ] = true
		if parameters, result, ok := FunctionInfo(typ); ok {
			if !validFunctionType(typ, nil) && !genericCallbackValueType(function, typ) {
				return fmt.Errorf("symbolic callback signatures require provably copyable value slots")
			}
			for _, p := range parameters {
				if err := check(p); err != nil {
					return err
				}
			}
			return check(result)
		}
		if _, element, ok := ArrayInfo(typ); ok {
			return check(element)
		}
		if element, ok := DynamicArrayInfo(typ); ok {
			return check(element)
		}
		if fields, ok := RecordInfo(typ); ok {
			for _, field := range fields {
				if err := check(field.Type); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walkFunctionTypeUses(function, check)
}
