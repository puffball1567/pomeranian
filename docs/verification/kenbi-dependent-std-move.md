# Kenbi dependent std::move return diagnostic

Observed with a fresh unmodified sibling-source Kenbi 0.1.3 release build using
C++20 and file-wide ownership, bounds and initialization checks. The class is
explicitly annotated as an RAII owner and its native copy operations are deleted.

```cpp
// @kenbi
#include <memory>
#include <utility>
// @raii
template<class T> struct Owned {
  std::unique_ptr<T> value;
  Owned(const Owned&) = delete;
  Owned& operator=(const Owned&) = delete;
  Owned(Owned&&) noexcept = default;
  Owned& operator=(Owned&&) noexcept = default;
  ~Owned() noexcept = default;
};
template<class T>
Owned<T> dependent(Owned<T>&& input) noexcept {
  return std::move(input);
}
Owned<int> concrete(Owned<int>&& input) noexcept {
  return std::move(input);
}
// @spatial
// @initcheck
// @kenbi
```

The dependent function reports `UNCONTRACTED_ESCAPE`, describing an uncontracted
function receiving `input`. The concrete function has no finding. Both bodies
use the qualified standard rvalue cast; it neither stores nor frees the object.
The deleted copy operations and owned return require the normal native move.
Kenbi parses the source without a `PARSE_ERROR`. Its report counts two modeled
memory functions and one verified function, without unsafe vouches.

Replacing only the dependent return with `return input;` produces no findings,
with two modeled memory functions and two verified functions. C++20 makes this
rvalue-reference parameter move-eligible on return. The consuming-argument
workload uses that equivalent language form and verifies actual moves with a
native move-only heap owner across Clang/GCC and runtime memory checks.

Expected checker behavior: recognize the qualified standard cast in the dependent
return while retaining rejection of genuinely unknown ownership boundaries. The
concrete body and implicit-move body are positive controls; an unrelated user
function named `move` must not acquire standard-library trust through spelling.
No checker source changes, disabled checks or unsafe vouches were used.

The source inventory, checker binary digest and executed native workload are
recorded in [consuming-argument verification](native-consuming-arguments.md).
