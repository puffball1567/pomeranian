package kir

func validKoichiroBoxCopy(s Statement) bool {
	if s.Op != "declare" || s.Value == nil || s.Value.Op != "owned-new" ||
		s.Value.Type != s.Type || len(s.Value.Arguments) != 1 {
		return false
	}
	element, ok := ownedScalarElement(s.Type)
	read := s.Value.Arguments[0]
	return ok && read.Op == "owned-read" && read.Type == element &&
		len(read.Arguments) == 1 && read.Arguments[0].Type == s.Type
}

// HasKoichiroBoxCopy reports a checked copy obligation, including on decoded KIR
// that did not come through the source frontend.
func (m Module) HasKoichiroBoxCopy() bool {
	return m.hasKoichiroStatement(func(s Statement) bool { return s.KoichiroCopy })
}

// Return the annotated allocation directly from the private helper, then
// immediately construct the new RAII owner in its only caller.
const cppKoichiroBoxCopy = `  kir_owned_scalar kir_checked_box_copy() const noexcept {
    kir_owned_scalar fresh(kir_copy_box_payload(), kir_checked_allocation_tag{});
    if (!fresh.storage) kir_trap();
    return fresh;
  }
`

const cppKoichiroBoxCopyPayload = `  T* kir_copy_box_payload() const noexcept {
    const auto* original = storage.get();
    if (!original) kir_trap();
    // @mem kir_box_copy { free: delete, owner: raw }
    T* raw = new (std::nothrow) T(*original); // @copy kir_box_copy
    return raw;
  }
`
