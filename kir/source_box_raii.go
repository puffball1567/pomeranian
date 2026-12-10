package kir

// HasKoichiroBoxRAII reports an explicit request to check the generated Box type.
func (m Module) HasKoichiroBoxRAII() bool {
	for _, f := range m.Functions {
		if f.KoichiroBoxRAII {
			return true
		}
	}
	return false
}
