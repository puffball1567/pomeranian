package kir

import "fmt"

// Preserve head availability at every body backedge. A body may temporarily
// consume an incoming owner, but it must restore that owner before another
// activation. Breaks join the conservative zero-iteration/condition-false exit;
// returns and throws do not reach the continuation.
func validateLoopOwnershipFlow(f Function, s Statement, flow *ownershipFlow, functions map[string]Function) error {
	if err := validateOwnershipValue(*s.Condition, flow, functions); err != nil {
		return err
	}
	base := copyOwnershipFlow(*flow)
	var breaks, backedges []map[string]bool
	inner := copyOwnershipFlow(base)
	inner.breaks = &breaks
	inner.continues = &backedges
	if err := validateOwnershipStatements(f, s.Body, &inner, functions); err != nil {
		return err
	}
	if !inner.terminated {
		backedges = append(backedges, copyMovedState(inner))
	}
	for _, state := range backedges {
		for name, typ := range base.types {
			if isMoveOnly(typ) && !base.moved[name] && state[name] {
				return fmt.Errorf("loop ownership backedges require reinitializing consumed outer owner %s before the next iteration", name)
			}
		}
	}
	// The head state includes every condition-false exit. Backedges cannot weaken
	// it, and the initial condition may be false even when the body always returns.
	exits := append([]map[string]bool{copyMovedState(base)}, breaks...)
	joinMovedStates(flow, exits)
	return nil
}
