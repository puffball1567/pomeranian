# Kenbi forward-search bounds diagnostic

Date: 2026-11-19.

The following valid indexed search reproduces `UNVALIDATED_INDEX` at line 9
with the source-built checker from revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef`:

```cpp
#include <vector>
#include <cstdint>
#include <cstddef>
template <bool Reverse, typename T>
std::int64_t find_value(const std::vector<T>& values, const T& needle, std::size_t start) noexcept {
  if constexpr (Reverse) return -1;
  else {
    for (std::size_t i = start; i < values.size(); ++i)
      if (values[i] == needle) return static_cast<std::int64_t>(i);
  }
  return -1;
}
// @kenbi
// @spatial
// @initcheck
```

```sh
kenbi --format=json forward-search-repro.cpp -- -std=c++20
```

Actual: exit 1, `UNVALIDATED_INDEX`, stating that `i` has no bound check.
Expected: exit 0, no bounds finding for `values[i]`. The access is dominated by
`i < values.size()` with an unsigned index; there is no mutation or intervening
call between that comparison and the indexed access. An out-of-range `start`
skips the body. This is a confirmed checker false positive, rather than a
missing allocation/extent contract.

The report shows **one function**, ownership/bounds/initialization all
`mode=file`, no unchecked functions and no unsafe vouches. No axis or finding
is suppressed. The reproducer is checked statically and never executed.
The 22-file checker source snapshot SHA-256 is
`e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000`;
the release executable SHA-256 is
`623254c93870aa9ded97d019e3100a3edbe7d98b4e9bc091405cc50537e1e29c`.
Source inventory hashing uses sorted relative paths, NUL, file bytes and NUL.

Hakuryu's generated forward search now uses `std::find` over the same bounded
suffix and derives the index with `std::distance`. It preserves first-match,
start-position and missing-result behavior without additional allocation or
unsafe exemptions. The complete generated standard-module/namespace-alias
program passes all three file-wide axes after this change. Native value and
memory results are recorded in [namespace alias verification](namespace-aliases.md).
The earlier [reverse-search report](kenbi-reverse-search.md) describes a related
indexed-loop diagnostic.
