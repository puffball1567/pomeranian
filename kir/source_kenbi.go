package kir

import "go-to-nim/internal/kenbichecks"

// NeedsSourceKenbi reports an explicit obligation on the generated C++ unit.
func (m Module) NeedsSourceKenbi() bool {
	if len(m.KenbiChecks) != 0 {
		return true
	}
	for _, function := range m.Functions {
		if function.SourceKenbi || len(function.KenbiChecks) != 0 || function.hasSourceContracts() ||
			function.CPPReturnsInto != "" || function.hasCPPPointerNullability() || function.CPPList != nil || function.KenbiReview != "" ||
			function.KenbiBoxRAII || function.CPPLocks != nil || function.CPPJump != nil ||
			function.CPPRealloc != nil || function.CPPDistinct != nil || function.CPPUnsafeRelease != "" {
			return true
		}
	}
	return m.HasKenbiBoxCopy() || m.HasKenbiBoxMem() || m.HasKenbiBoxAllocator() || m.HasKenbiBoxMove() ||
		m.hasKenbiStatement(func(s Statement) bool {
			return s.KenbiAdopts || s.KenbiGotoFinally || s.KenbiGotoBackward || s.KenbiGotoNoreturn ||
				s.KenbiVariant || s.KenbiEscapes || s.KenbiArena || s.KenbiArenaAlloc
		}) ||
		m.KenbiCallsCount() != 0
}

func (m Module) hasKenbiStatement(match func(Statement) bool) bool {
	for _, f := range m.Functions {
		if statementsMatchKenbi(f.Body, match) {
			return true
		}
	}
	return false
}

func statementsMatchKenbi(body []Statement, match func(Statement) bool) bool {
	for _, s := range body {
		if match(s) {
			return true
		}
		for _, nested := range statementBodies(s) {
			if statementsMatchKenbi(nested, match) {
				return true
			}
		}
	}
	return false
}

// SourceKenbiChecks collects the requirements of a validated module.
func (m Module) SourceKenbiChecks() (kenbichecks.Set, error) {
	result, err := kenbichecks.Parse(m.KenbiChecks)
	if err != nil {
		return 0, err
	}
	if m.KenbiCallsCount() != 0 {
		result |= kenbichecks.Locks
	}
	if m.hasKenbiStatement(func(s Statement) bool { return s.KenbiVariant }) {
		result |= kenbichecks.TaggedUnions
	}
	for _, function := range m.Functions {
		checks, err := kenbichecks.Parse(function.KenbiChecks)
		if err != nil {
			return 0, err
		}
		result |= checks
		if len(function.ReferenceEffects) != 0 || function.CPPReturnsInto != "" {
			result |= kenbichecks.References
		}
		if function.CPPLocks != nil {
			result |= kenbichecks.Locks
		}
	}
	return result, nil
}

func appendSourceKenbiChecks(module Module, code []byte) ([]byte, error) {
	checks, err := module.SourceKenbiChecks()
	if err != nil {
		return nil, err
	}
	return checks.Annotate(code), nil
}
