package kir

// HasKenbiBoxRAII reports an explicit request to check the generated Box type.
func (m Module) HasKenbiBoxRAII() bool {
	for _, f := range m.Functions {
		if f.KenbiBoxRAII {
			return true
		}
	}
	return false
}
