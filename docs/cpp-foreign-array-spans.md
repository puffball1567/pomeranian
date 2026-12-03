# Read-only spans of owning string values

Two explicit native parameter modes extend the managed fixed-array boundary:

| Mode | Native signature for `array:N:T` |
| --- | --- |
| `array-const-span` | `std::span<const T>` |
| `array-const-span-fixed` | `std::span<const T, N>` |

Element types follow `array-value`: booleans, fixed-width integers, owning
strings and nested fixed arrays through rank eight. These modes do not expose
source dynamic arrays or change ordinary `const-span`/`const-span-fixed`
contracts. String-bearing arrays require the explicit array modes.

For `std::uint64_t word_bytes(std::span<const std::string, 2>) noexcept`,
use source parameter type `array:2:string`, result `u64`, and these fields
alongside the ordinary header/symbol/effects/trust contract:

```json
{
  "parameterPassing": ["array-const-span-fixed"],
  "noEscape": true,
  "noThrow": true
}
```

```ts
import cpp { WordBytes } from "text";
function result(): int64 {
  return int64(WordBytes(["a\0b", "c"]));
}
```

The wrapper owns its array/string snapshots for the call. Dynamic spans use
data and size; fixed spans use the matching array constructor. Zero-length
arrays are valid. Nested arrays produce spans of const `std::array` elements,
not a flattened byte layout. NUL/high bytes remain part of each string's length.

The library must neither modify the array/elements nor retain views,
references or element pointers after the call. `noEscape` is a trusted
promise, not an inferred lifetime proof. Views do not transfer ownership.
Wrapper snapshots are destroyed normally after use; the span itself adds no
allocation, but snapshots can copy/allocate.

Exact signature selection rejects mutable elements, wrong extents, dynamic
extent in place of fixed extent, string-view elements and throwing declarations.
Returned spans, arbitrary resources, records and callback leaves remain
unsupported. Hosted memory is required; no zero-copy, freestanding or
bounded-allocation guarantee is made.

Tests compare byte sums with handwritten Go for fixed/dynamic string spans,
empty spans in both modes and nested row spans. They also check unchanged
source arrays, ordered calls, invalid declarations, serialization and required
borrow promises. Compiler/native workloads run under sanitizers and Valgrind.
