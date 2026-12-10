package kir

import "maps"

func (c nativeUnionCheck) mayRaiseSourceError(target string) bool {
	return c.functions[target].Throws
}

func (c nativeUnionCheck) tryBranches(s *Statement, state map[string]nativeUnionState, outer nativeUnionTransfers) error {
	protected := maps.Clone(state)
	caught := nativeUnionJoin{scope: state}
	protectedTransfers := outer
	protectedTransfers.throws = &caught
	if err := c.branch(&s.Body, protected, protectedTransfers); err != nil {
		return err
	}

	// A handler without any incoming exception edge still needs checking and
	// lowering. Its exits do not add facts to the surrounding control flow.
	handler, handlerTransfers := caught.joined, outer
	if handler == nil {
		handler, handlerTransfers = maps.Clone(state), nativeUnionTransfers{}
	}
	if err := c.branch(&s.Else, handler, handlerTransfers); err != nil {
		return err
	}

	next := nativeUnionJoin{scope: state}
	if blockExits(s.Body)&exitNext != 0 {
		next.add(protected)
	}
	if caught.joined != nil && blockExits(s.Else)&exitNext != 0 {
		next.add(handler)
	}
	next.apply()
	return nil
}
