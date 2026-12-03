package kir

import "fmt"

// Loop guards preserve pre-existing owners. Body transfers and every backedge
// are checked separately by ownership flow; iteration-local owners remain local.
func validateBorrowLoop(f Function, s Statement, scope map[string]Type, functions map[string]Function) error {
	if err := validateLoopValues(f, s, borrowedControlValueType); err != nil {
		return err
	}
	for name, typ := range scope {
		if !isMoveOnly(typ) {
			continue
		}
		if expressionConsumesName(*s.Condition, name, functions) {
			return fmt.Errorf("loop guard cannot consume outer owner %s before the next body activation", name)
		}
	}
	return nil
}
