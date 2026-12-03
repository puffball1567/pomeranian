package kir

// HasKenbiBoxAllocator reports a request to check the compiler-owned Box family.
func (m Module) HasKenbiBoxAllocator() bool {
	return m.hasKenbiStatement(func(s Statement) bool { return s.KenbiAllocator })
}

const cppKenbiBoxAllocator = `
#include <new>

// @allocator kir_box_family { alloc: kir_box_family_allocate, free: delete }
template <typename T>
[[maybe_unused]] static T* kir_box_family_allocate(T&& value) noexcept {
  // @mem kir_box_family_backing { free: delete, owner: kir_box_family_payload }
  T* kir_box_family_payload = new (std::nothrow) T(std::move(value));
  return kir_box_family_payload;
}

`

const cppKenbiBoxFamilyFactory = `  static kir_owned_scalar kir_checked_box_family(T value) noexcept {
    kir_owned_scalar fresh(kir_box_family_allocate(std::move(value)), kir_checked_allocation_tag{});
    if (!fresh.storage) kir_trap();
    return fresh;
  }
`
