package kir

import "fmt"

func validateRuntimeAssertion(e Expression) error {
	if e.Type != TypeBool || len(e.Arguments) != 1 || e.Arguments[0].Type != TypeBool {
		return fmt.Errorf("assert requires one boolean condition")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("assert carries unrelated metadata")
	}
	return nil
}

func validateTrap(s Statement) error {
	if s.Name != "" || s.Type != "" || s.Value != nil || s.Condition != nil || s.Index != nil || s.Operator != "" || len(s.Indices) != 0 || len(s.Path) != 0 || len(s.Fields) != 0 || len(s.Body) != 0 || len(s.Then) != 0 || len(s.Else) != 0 || len(s.Cases) != 0 {
		return fmt.Errorf("trap cannot carry operands or nested statements")
	}
	return nil
}

func containsTrap(body []Statement) bool {
	for _, s := range body {
		if s.Op == "trap" {
			return true
		}
		for _, nested := range statementBodies(s) {
			if containsTrap(nested) {
				return true
			}
		}
	}
	return false
}
