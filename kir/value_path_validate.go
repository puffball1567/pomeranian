package kir

import "fmt"

func validateValueWrite(f Function, s Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic) error {
	if scope[s.Name] != s.Type || s.Value == nil || s.Condition != nil || len(s.Then) != 0 || len(s.Else) != 0 || s.Op == "value-set" && s.Operator != "" {
		return fmt.Errorf("value write requires an in-scope root and a matching RHS")
	}
	element, ok := valuePathElement(s.Type, s.Path)
	if !ok {
		return fmt.Errorf("value write has an invalid field/index path")
	}
	if isOwnedRecord(s.Type) && isMoveOnly(element) {
		if err := validateOwnedFieldReplacement(element, s); err != nil {
			return err
		}
	}
	typ := s.Type
	for _, step := range s.Path {
		if step.Index != nil {
			length, _, _ := ArrayInfo(typ)
			if err := validateExpression(f, *step.Index, scope, functions, intrinsics); err != nil {
				return err
			}
			if err := validateArrayIndex(length, *step.Index); err != nil {
				return err
			}
		}
		typ, _ = valueStepType(typ, step)
	}
	if err := validateExpression(f, *s.Value, scope, functions, intrinsics); err != nil {
		return err
	}
	return validateFunctionIndexedWriteValue(f, element, s)
}
