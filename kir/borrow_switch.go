package kir

import "fmt"

// Dispatch evaluates the subject and labels before case execution. Keep those
// evaluations unconsuming; body transfers use the separate switch flow join.
func validateBorrowSwitch(f Function, s Statement, scope map[string]Type, functions map[string]Function) error {
	if err := validateControlValues(f, s, borrowedControlValueType, "switch"); err != nil {
		return err
	}
	for name, typ := range scope {
		if !isMoveOnly(typ) {
			continue
		}
		if expressionConsumesName(*s.Value, name, functions) {
			return fmt.Errorf("switch subject cannot consume outer owner %s before ownership joins", name)
		}
		for _, c := range s.Cases {
			for _, value := range c.Values {
				if expressionConsumesName(value, name, functions) {
					return fmt.Errorf("switch label cannot consume outer owner %s before ownership joins", name)
				}
			}
		}
	}
	return nil
}

func switchCaseReturns(c SwitchCase) bool {
	return !c.Fallthrough && !containsTrap(c.Body) && blockExits(c.Body) == exitReturn
}
