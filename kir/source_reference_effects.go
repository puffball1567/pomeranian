package kir

import "fmt"

// ReferenceEffect is a Koichiro contract on the storage a parameter manages.
type ReferenceEffect string

const (
	ReferencePreserves   ReferenceEffect = "preserves"
	ReferenceInvalidates ReferenceEffect = "invalidates"
)

func validateReferenceEffects(f Function, exports []Export) error {
	if len(f.ReferenceEffects) == 0 {
		return nil
	}
	if f.ExportC || len(f.TypeParameters) != 0 {
		return fmt.Errorf("KIR function %s: reference contracts require a private nongeneric function", f.Name)
	}
	for _, export := range exports {
		if export.Symbol == f.Symbol {
			return fmt.Errorf("KIR function %s: reference contracts require a private function", f.Name)
		}
	}
	matched := 0
	for _, parameter := range f.Parameters {
		effect, annotated := f.ReferenceEffects[parameter.Name]
		if !annotated {
			continue
		}
		matched++
		switch effect {
		case ReferencePreserves:
			if !isDynamicArray(parameter.Type) || parameter.Ownership == OwnershipConsume {
				return fmt.Errorf("KIR function %s: @preserves requires a nonconsumed Array parameter: %s", f.Name, parameter.Name)
			}
		case ReferenceInvalidates:
			if !isDynamicArray(parameter.Type) || parameter.Ownership != OwnershipBorrowMut {
				return fmt.Errorf("KIR function %s: @invalidates requires an Array parameter borrowed mutably: %s", f.Name, parameter.Name)
			}
		default:
			return fmt.Errorf("KIR function %s: invalid reference effect %q for %s", f.Name, effect, parameter.Name)
		}
	}
	if matched != len(f.ReferenceEffects) {
		return fmt.Errorf("KIR function %s: reference contract names an unknown parameter", f.Name)
	}
	return nil
}
