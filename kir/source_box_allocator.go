package kir

// HasKoichiroBoxAllocator reports a request to check the compiler-owned Box family.
func (m Module) HasKoichiroBoxAllocator() bool {
	return m.hasKoichiroStatement(func(s Statement) bool { return s.KoichiroAllocator })
}

const cppKoichiroBoxAllocator = `
#include <new>

// @allocator kir_box_family { alloc: kir_box_family_allocate, free: delete }
template <typename T>
[[maybe_unused]] static T* kir_box_family_allocate(T&& value) noexcept {
  // @mem kir_box_family_backing { free: delete, owner: kir_box_family_payload }
  T* kir_box_family_payload = new (std::nothrow) T(std::move(value));
  return kir_box_family_payload;
}

`

const cppKoichiroBoxFamilyFactory = `  static kir_owned_scalar kir_checked_box_family(T value) noexcept {
    kir_owned_scalar fresh(kir_box_family_allocate(std::move(value)), kir_checked_allocation_tag{});
    if (!fresh.storage) kir_trap();
    return fresh;
  }
`
