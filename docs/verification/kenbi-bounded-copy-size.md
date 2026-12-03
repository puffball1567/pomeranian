# Dependent-size bounded copy false positive

Observed: 2026-11-19. Checker committed revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef`, unmodified release build.

The following static-only reproduction reports **two `UNVALIDATED_SIZE`
findings**, at lines **8** and **14**. Ownership, bounds and initialization are
file-wide over all **3 reported function-name entries**; no unsafe vouches or
mandatory-axis exclusions are present.

```cpp
// @kenbi
#include <cstdint>
#include <cstring>
#include <type_traits>
template<class T> void store(unsigned char (&payload)[sizeof(std::uint64_t)], const T& value) {
  static_assert(sizeof(T) <= sizeof(std::uint64_t));
  static_assert(std::is_trivially_copyable_v<T>);
  std::memcpy(payload, &value, sizeof(T));
}
template<class T> T read(const unsigned char (&payload)[sizeof(std::uint64_t)]) {
  static_assert(sizeof(T) <= sizeof(std::uint64_t));
  static_assert(std::is_trivially_copyable_v<T>);
  T value{};
  std::memcpy(&value, payload, sizeof(T));
  return value;
}
void probe() {
 unsigned char payload[sizeof(std::uint64_t)]{};
 store(payload,std::uint64_t{42});
 (void)read<std::uint64_t>(payload);
}
// @spatial
// @initcheck
// @kenbi
```

Reproduce with:

```sh
kenbi --format=json bounded-copy-repro.cpp -- -std=c++20
```

## Why these copies are bounded

`payload` has exactly `sizeof(std::uint64_t)` bytes. Each template requires
`sizeof(T)` to fit that storage and requires trivially copyable `T`. `store`
copies exactly the source object's size into the larger/equal byte array;
`read` copies that same size into an initialized object of exactly that size.
The concrete probe uses `std::uint64_t`. The reported size is a dependent
`sizeof(T)` expression, not an unchecked external runtime count.

The checker diagnostic states that it cannot read this expression as a variable
plus/minus a constant, so no matching bound check is found. This is a dependent
size/static-assert reasoning limitation for this valid reproduction, not evidence
of an actual out-of-bounds copy.

The same limitation blocks the existing bounded-owner instance-setter regression
case in `ClassSetterShapes/7`, at the three `memcpy(..., sizeof(T))` operations
in the [bounded owner prelude](../../kir/bounded_boxes.go). Hakuryu restricts
those payloads to supported fixed-width scalars/native enums; the generated
class asserts that each payload fits the eight-byte slot.

The failing generated application and reproduction are not compiled/executed as
native code after this static rejection. The regression remains a failure;
it is not skipped, allowed through a vouch, or credited as leak-free evidence.
No checker sources or bounded-owner runtime code are changed for the
[static setter increment](class-static-setters.md).
