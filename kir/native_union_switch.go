package kir

import (
	"maps"
	"slices"
)

// A case entered by fallthrough must agree with a direct dispatch to that
// case. Switch-local breaks contribute their own state to the continuation.
func (c nativeUnionCheck) switchCases(s *Statement, state map[string]nativeUnionState, transfers nativeUnionTransfers) error {
	if c.lowerCopies {
		s.Cases = slices.Clone(s.Cases)
	}
	exits := nativeUnionJoin{scope: state}
	transfers.breaks = &exits
	var previous map[string]nativeUnionState
	hasDefault := false
	for i := range s.Cases {
		branch := &s.Cases[i]
		hasDefault = hasDefault || branch.Default
		inner := maps.Clone(state)
		if previous != nil {
			intersectNativeUnionMembers(inner, previous)
		}
		if err := c.branch(&branch.Body, inner, transfers); err != nil {
			return err
		}
		previous = nil
		if blockExits(branch.Body)&exitNext != 0 {
			if branch.Fallthrough {
				previous = inner
			} else {
				exits.add(inner)
			}
		}
	}
	if !hasDefault {
		exits.add(state)
	}
	exits.apply()
	return nil
}

// Keep facts only for locals in the enclosing scope. The first path supplies
// the candidate member, and later paths can invalidate it.
type nativeUnionJoin struct {
	scope  map[string]nativeUnionState
	joined map[string]nativeUnionState
}

func (j *nativeUnionJoin) add(path map[string]nativeUnionState) {
	if j.joined == nil {
		j.joined = make(map[string]nativeUnionState, len(j.scope))
		for name, entry := range j.scope {
			entry.active = path[name].active
			j.joined[name] = entry
		}
		return
	}
	intersectNativeUnionMembers(j.joined, path)
}

func (j *nativeUnionJoin) apply() {
	maps.Copy(j.scope, j.joined)
}

func intersectNativeUnionMembers(facts, other map[string]nativeUnionState) {
	for name, entry := range facts {
		if entry.active != other[name].active {
			entry.active = ""
			facts[name] = entry
		}
	}
}
