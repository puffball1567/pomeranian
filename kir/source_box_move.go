package kir

func validKenbiBoxMove(s Statement) bool {
	return (s.Op == "declare" || s.Op == "assign") &&
		!s.KenbiCopy && !s.MaintainsInvariant && isOwnedScalar(s.Type) &&
		s.Value != nil && s.Value.Op == "variable" && s.Value.Type == s.Type && s.Name != s.Value.Name
}

// HasKenbiBoxMove reports a request to verify explicit Box transfer sites.
func (m Module) HasKenbiBoxMove() bool {
	return m.hasKenbiStatement(func(s Statement) bool { return s.KenbiMove })
}
