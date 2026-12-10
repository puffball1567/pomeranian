package kir

func validKoichiroBoxMove(s Statement) bool {
	return (s.Op == "declare" || s.Op == "assign") &&
		!s.KoichiroCopy && !s.MaintainsInvariant && isOwnedScalar(s.Type) &&
		s.Value != nil && s.Value.Op == "variable" && s.Value.Type == s.Type && s.Name != s.Value.Name
}

// HasKoichiroBoxMove reports a request to verify explicit Box transfer sites.
func (m Module) HasKoichiroBoxMove() bool {
	return m.hasKoichiroStatement(func(s Statement) bool { return s.KoichiroMove })
}
