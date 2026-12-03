# Kenbi generic selection bounds diagnostic

Date: 2026-11-09.

This reduced integral-template program is accepted by Clang semantic inspection
and reports `UNVALIDATED_INDEX` with the source-current Kenbi. The reduction is
inspected statically and is never executed.

```cpp
#include <vector>
#include <type_traits>
#include <cstddef>
template<class T> requires std::is_integral_v<T>
std::vector<T> select(const std::vector<T>& values) {
  return [&]() {
    const auto input=values;
    std::vector<T> out;
    for(std::size_t i=0;i<input.size();++i) {
      const T value=input[i];
      if(value!=T(0)) out.push_back(value);
    }
    return out;
  }();
}
// @kenbi
// @spatial
// @initcheck
```

```sh
clang++ -std=c++20 -fsyntax-only selection-bounds.cpp
kenbi --format=json selection-bounds.cpp -- -std=c++20
```

Expected: no bounds finding. Actual: exit 1 with `UNVALIDATED_INDEX`, stating
that the index has no bound check. The access is dominated by `i<input.size()`;
`i` is unsigned and the private const input snapshot is never resized. Integral
constraints exclude user-defined copy operations. All three mandatory axes are
file-wide, with no unchecked functions or unsafe vouches. The generated generic
selection lambda triggers the same diagnostic on its checked loop index.

Selection emission now traverses the private snapshot using const iterators,
including reverse iterators for last-match operations. An integer position is
maintained only for callbacks that request it. Reverse positions decrement
before the call; forward positions increment after a completed iteration.
Boolean proxy elements are materialized as the exact element type. Input and
capture snapshots, eager fallback evaluation, early exit and no-match defaults
retain their existing semantics. Checking remains enabled and no unsafe
exemption is added.

The [module arrow verification report](module-arrows.md) records source-current
checker fingerprints and the new/previous selection runtime comparisons.
The checker project was not changed.
