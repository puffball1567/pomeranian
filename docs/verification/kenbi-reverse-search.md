# Kenbi reverse-search bounds diagnostic

Date: 2026-11-08.

A reduced safe reverse-search helper reproduces `UNVALIDATED_INDEX` with the
current source-built Kenbi. Ownership, bounds and initialization all report
`mode=file`, one checked function and no unchecked functions. No unsafe vouch,
suppression or disabled bounds axis is used. This is a checker false positive:
the access is inside an explicit `i < values.size()` guard, and `i` is unsigned.
The constant vector reference is not modified between that guard and the access.

```cpp
#include <cstdint>
#include <vector>
template <typename T>
std::int64_t last(const std::vector<T>& values, const T& needle, std::int64_t start) noexcept {
  if (values.empty()) return -1;
  std::size_t remaining;
  if (start < 0) {
    const auto distance = std::uint64_t{0} - static_cast<std::uint64_t>(start);
    if (distance > values.size()) return -1;
    remaining = values.size() - static_cast<std::size_t>(distance) + 1;
  } else {
    const auto position = static_cast<std::uint64_t>(start);
    remaining = position >= values.size() ? values.size() : static_cast<std::size_t>(position) + 1;
  }
  while (remaining > 0) {
    const auto i = --remaining;
    if (i < values.size()) {
      if (values[i] == needle) return static_cast<std::int64_t>(i);
    }
  }
  return -1;
}
// @kenbi
// @spatial
// @initcheck
```

Static reproduction command (the example is never executed):

```sh
kenbi --format=json reverse-search-repro.cpp -- -std=c++20
```

Actual result: exit 1, `UNVALIDATED_INDEX` on `values[i]` at line 18. Expected:
exit 0 with no bounds finding for this access. Before reduction, the generated
helper without the explicit guard produced the same finding. Its `remaining`
calculation is also bounded: negative starts return when their unsigned distance
exceeds the length; otherwise distance is at least one and the computed count
is at most length. Nonnegative starts select length or position + 1, at most
length. Predecrement inside a positive-count loop therefore produces an index
below length. The reduced guarded example does not require that relational
inference to establish safety.

Hakuryu now uses `std::find` over reverse iterators and derives the index from
`std::distance`. This keeps the same starting-position and missing-result
semantics without a manually indexed reverse loop or new unsafe exemption.
The isolated replacement passes all three file-wide axes. Native differential
and memory checks are recorded in [enum container verification](enum-containers.md).

The checker is based on revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
Its current 21-file Nim/nimble CLI inventory SHA-256 is
`0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c`, with paths sorted relative to the
checker project and hashed as sorted, two-space JSON without a trailing newline.
This inventory, including working-tree contents, was verified against the
source-built checker used for reproduction. The checker project was not changed.
