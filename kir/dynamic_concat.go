package kir

import "fmt"

func validateDynamicConcatForFunction(function Function, e Expression) error {
	if err := validateDynamicArray(e); err != nil {
		return err
	}
	// Preserve the existing root-parameter policy for owning-only concat.
	// Fixed-to-owning conversion additionally requires a universal copy proof.
	element, _ := DynamicArrayInfo(e.Type)
	for _, argument := range e.Arguments {
		if _, _, fixed := ArrayInfo(argument.Type); fixed && !genericCopyValueType(function, element) {
			return fmt.Errorf("mixed concat requires provably copyable value elements")
		}
	}
	return nil
}

// The result owns its elements even when an operand has fixed storage. This
// operation concatenates one level; nested arrays remain element values.
func validateDynamicConcat(e Expression) error {
	element, ok := DynamicArrayInfo(e.Type)
	if !ok || len(e.Arguments) < 2 || len(e.Arguments) > 64 {
		return fmt.Errorf("concat requires 2..64 fixed/dynamic arrays and an Array result")
	}
	for _, argument := range e.Arguments {
		current, dynamic := DynamicArrayInfo(argument.Type)
		if !dynamic {
			if isOwnedArray(e.Type) {
				return fmt.Errorf("owned array concat requires owning array segments")
			}
			n, fixed, valid := ArrayInfo(argument.Type)
			if !valid || n > 4096 {
				return fmt.Errorf("concat requires bounded fixed or dynamic arrays")
			}
			current = fixed
		}
		if current != element {
			return fmt.Errorf("concat array element type mismatch")
		}
	}
	return nil
}
