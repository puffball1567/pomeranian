package kir

import "fmt"

// Root element parameters keep their existing substitution/ownership policy.
// Parameters nested inside value aggregates need a recursive copy-value proof.
func validateFunctionDynamicElements(function Function) error {
	seen := map[Type]bool{}
	var check func(Type) error
	check = func(typ Type) error {
		if seen[typ] {
			return nil
		}
		seen[typ] = true
		if element, ok := DynamicArrayInfo(typ); ok {
			if _, parameter := parameterTypeName(element); !parameter && !isOwnedScalar(element) && !genericCopyValueType(function, element) {
				return fmt.Errorf("dynamic elements require recursively copyable value fields")
			}
			return check(element)
		}
		if _, element, ok := ArrayInfo(typ); ok {
			return check(element)
		}
		if fields, ok := RecordInfo(typ); ok {
			for _, field := range fields {
				if err := check(field.Type); err != nil {
					return err
				}
			}
		}
		if parameters, result, ok := FunctionInfo(typ); ok {
			for _, p := range parameters {
				if err := check(p); err != nil {
					return err
				}
			}
			return check(result)
		}
		return nil
	}
	return walkFunctionTypeUses(function, check)
}
