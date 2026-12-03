package kir

import "fmt"

// Map shapes alone do not prove integer keys or copyable symbolic values.
// Check every typed location, including unused declarations and empty tables.
func validateFunctionMapValues(function Function) error {
	seen := map[Type]bool{}
	var check func(Type) error
	check = func(typ Type) error {
		if seen[typ] {
			return nil
		}
		seen[typ] = true
		if key, value, ok := MapInfo(typ); ok {
			if _, symbolic := parameterTypeName(key); symbolic && !satisfiesIntegerConstraint(function, key, "integer") {
				return fmt.Errorf("symbolic Map keys require a declared integer constraint")
			}
			if !genericCopyValueType(function, value) {
				return fmt.Errorf("Map values require recursively copyable value fields")
			}
			return check(value)
		}
		if value, ok := DynamicArrayInfo(typ); ok {
			return check(value)
		}
		if _, value, ok := ArrayInfo(typ); ok {
			return check(value)
		}
		if fields, ok := RecordInfo(typ); ok {
			for _, field := range fields {
				if err := check(field.Type); err != nil {
					return err
				}
			}
		}
		if parameters, result, ok := FunctionInfo(typ); ok {
			for _, parameter := range parameters {
				if err := check(parameter); err != nil {
					return err
				}
			}
			return check(result)
		}
		return nil
	}
	return walkFunctionTypeUses(function, check)
}
