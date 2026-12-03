# Owning and const-reference native string arguments

Explicit binding catalogs support four source-string argument modes:

| Mode | Exact native parameter | Lifetime contract |
| --- | --- | --- |
| `string-view` | `std::string_view` | Call-scoped read-only view; `noEscape: true` |
| `string-const-ref` | `const std::string&` | Call-scoped read-only reference; `noEscape: true` |
| `string-value` | `std::string` | Native owning value; no borrow promise required |
| `c-string` | `const char*` | Call-scoped read-only borrow; noEscape and NUL rejection |

See [C-string boundaries](cpp-foreign-c-string.md) for fail-stop behavior and
pointer restrictions.

The mode list must match the parameter count. Ordinary `value` and
`const-ref` modes do not implicitly enable string arguments. All modes still
require hosted memory, an exact nonthrowing native signature and an explicit
trusted reason. Non-string parameters reject these string-specific modes.

For a native declaration:

```cpp
std::string append_text(std::string text, const std::string& suffix) noexcept;
```

use string parameters and result with:

```json
{
  "parameterPassing": ["string-value", "string-const-ref"],
  "noEscape": true,
  "resultPassing": "string-value"
}
```

These fields belong to the ordinary catalog contract alongside its header,
symbol, effects, noThrow, safety and trustReason fields. Source code remains:

```ts
import cpp { AppendText } from "text";
function result(): int64 {
  const original = "ab";
  const doubled = AppendText(original, original);
  assert(original == "ab");
  assert(doubled == "abab");
  return len(doubled);
}
```

The wrapper receives independent source-value snapshots. For `string-value`,
it moves its own snapshot into the native by-value parameter. The native
function may mutate that value or move it into its own owning storage without
changing the caller's string. This does not permit retaining a pointer or
reference to a destroyed native parameter. No caller variable is implicitly
moved from, and no source manual-deallocation API is introduced.

For `string-const-ref`, the wrapper lends its snapshot, not the caller's
storage. The native function must not mutate it or retain references/pointers
past the call. `noEscape` remains a trusted promise, not a verified borrow
lifetime. Mixed signatures require it when any parameter is borrowed;
value-only signatures must omit it or set it to false.

Exact native pointer typing rejects mutable/rvalue references, accidental
view/value/reference substitutions and throwing signatures. Embedded NUL and
arbitrary byte values are preserved. Snapshot creation can allocate/copy;
moving the wrapper snapshot only avoids another by-value copy at that boundary.
These are not zero-copy, bounded-memory or allocation-failure guarantees.
The standard-library ABI and exception limitations of
[owning string results](cpp-foreign-string-result.md) also apply.

Tests cover same-source value/reference arguments, original-value preservation,
native local mutation, empty/short/long binary strings, nested native calls,
catalog serialization and exact native signature rejection. Native outputs
are compared with handwritten Go under five execution modes; compiler paths
and native applications are also checked with sanitizers and Valgrind.
