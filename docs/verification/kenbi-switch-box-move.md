# Kenbi: alternative Box moves in switch cases

Date: 2026-11-04. Checker source revision:
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`.

The following valid C++20 program receives `DOUBLE_MOVE` for the move in the
default case. Both file markers are necessary: the checked JSON scope reports
ownership `mode=file`, four checked function-name entries and no unchecked
entries. No unsafe override is used.

```cpp
// @kenbi
#include <memory>
#include <utility>
class Box {
  std::unique_ptr<long> storage;
public:
  explicit Box(long value): storage(std::make_unique<long>(value)) {}
  Box(Box&&) noexcept = default;
  Box& operator=(Box&&) noexcept = default;
  long read() const { return *storage; }
};
long choose(int flag, long n) {
  Box p(n);
  switch (flag) {
    case 0: { Box q = std::move(p); p = Box(3); break; }
    default: {
      if (n > 0) { Box q = std::move(p); return q.read(); }
      p = Box(5);
      break;
    }
  }
  return p.read();
}
// @kenbi
```

Save this source as `switch-box.cpp`, then run:

```sh
kenbi --format=json switch-box.cpp -- -std=c++20
```

The branches are mutually exclusive and the first ends with break, so its move
cannot precede the default-case move. On each continuing path `p` is replaced
before the final read; the default consuming path returns immediately. Neither
copying a unique_ptr nor dereferencing a moved-from object occurs. This is a
false positive with ownership checking enabled, rather than an unchecked-scope
or annotation omission. Removing the unrelated inner loop/switch from the
original generated workload preserves the finding. The precise checker-internal
cause has not been established.

The generated workload was stopped at the Kenbi gate and was not compiled or
executed. The native switch-join corpus uses a nonconsuming read on that default
returning branch. The exact alternative-consuming-return combination remains
covered by KIR validation in `TestSwitchJoinsAlternativeConsumingReturn`;
that test is not native safety evidence. No checker failure is suppressed or
reclassified as a successful memory check. Native evidence for that exact
combination remains pending the checker correction. Other consuming switch
cases, fallthrough reinitialization and conditional exits retain their native
checks. This report does not request or assume a change to Kenbi in this project.
