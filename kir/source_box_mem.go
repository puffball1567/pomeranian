package kir

func validKoichiroBoxMem(s Statement) bool {
	return !s.KoichiroAllocator && validKoichiroBoxAllocation(s)
}

func validKoichiroBoxAllocation(s Statement) bool {
	return s.Op == "declare" && !s.KoichiroCopy && !s.KoichiroMove && s.Value != nil &&
		s.Value.Op == "owned-new" && s.Value.Type == s.Type && len(s.Value.Arguments) == 1 && isOwnedScalar(s.Type)
}

// HasKoichiroBoxMem reports an explicit allocation contract on a Box initializer.
func (m Module) HasKoichiroBoxMem() bool {
	return m.hasKoichiroStatement(func(s Statement) bool { return s.KoichiroMem })
}

const cppKoichiroBoxMem = `  static kir_owned_scalar kir_checked_box_allocate(T value) noexcept {
    kir_owned_scalar fresh(kir_allocate_box_payload(std::move(value)), kir_checked_allocation_tag{});
    if (!fresh.storage) kir_trap();
    return fresh;
  }
`

// Koichiro can resolve @mem resources by owner spelling across the C++ unit.
const cppKoichiroBoxMemPayload = `  static T* kir_allocate_box_payload(T&& value) noexcept {
    // @mem kir_box_allocation { free: delete, owner: kir_box_allocated_payload }
    T* kir_box_allocated_payload = new (std::nothrow) T(std::move(value));
    return kir_box_allocated_payload;
  }
`
