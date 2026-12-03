# Kenbi: move after a returning branch

Observed 2026-11-12 with current Kenbi revision
`ff75a5db81d1badb37a546f8efb104499653bb28`, built with `-d:release`, C++20,
and file-wide ownership, bounds and initialization checking.

The following ordinary C++ reports `DOUBLE_MOVE` at the construction of `r`:

```cpp
#include <memory>
#include <utility>
int early(int n) {
  auto p = std::make_unique<int>(n);
  if (n < 0) {
    auto q = std::move(p);
    return *q;
  }
  auto r = std::move(p);
  return *r;
}
// @kenbi file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
```

```sh
/path/to/kenbi --format=json returning-branch.cpp -- -std=c++20
```

The report contains `DOUBLE_MOVE: double move of 'p'` and an advisory
`UNKNOWN_VAR` for `r`. Scope metadata confirms one function checked file-wide
on all three mandatory axes; no safety vouches are present.

There is one move on each feasible path: the negative branch moves into `q`
and returns, so it cannot reach the later move into `r`. The nonnegative path
skips the first move. Both values are automatically destroyed, and neither
branch accesses the moved-from `p`. The finding therefore combines a terminated
path with a continuing path. The expected result is no double-move finding.

The same shape appears in the existing `early` source helper exercised by
`TestCPPFrontendOwnedValuesDifferential`. This regression was stopped at the
Kenbi gate before native compilation/execution. No suppression, unsafe vouch,
checker skip or weakened expectation was added. This report concerns that
confirmed control-flow false positive, not an assumption that an unexamined
finding is a checker defect.
