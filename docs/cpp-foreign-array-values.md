# Owning array values at native boundaries

Explicit `array-value` and `array-const-ref` argument modes support fixed arrays
with boolean, fixed-width integer or owning string leaves, through rank eight.
String-bearing results require `resultPassing: "array-value"`.
Zero-length dimensions and nested arrays are supported.

For example, a native function may have this signature:

```cpp
std::array<std::string, 2> join_words(
    std::array<std::string, 2>,
    const std::array<std::string, 2>&) noexcept;
```

A binding uses two `array:2:string` parameters and that same result type, with:

```json
{
  "parameterPassing": ["array-value", "array-const-ref"],
  "resultPassing": "array-value",
  "noEscape": true
}
```

These are contract fields; the usual header, symbol, effects, noThrow, safety
and trustReason fields are still required.

The source caller uses ordinary arrays:

```ts
import cpp { JoinWords } from "text";
function result(): int64 {
  const original = ["left", "right"];
  let joined = JoinWords(original, original);
  joined[0] += "!";
  assert(original[0] == "left");
  return len(joined[0]);
}
```

The wrapper first owns value snapshots. `array-value` moves its snapshot to
the native by-value parameter, without consuming a caller variable.
`array-const-ref` lends a read-only snapshot during the call and requires
`noEscape: true`. The native function must not retain references to that
array or its string elements. Native results must be exact owning array
values, not references or arrays of borrowed string views.

Returned arrays and strings use normal RAII cleanup. Input/result copies have
independent contents even when the same source array supplies multiple native
arguments. Embedded NUL and arbitrary bytes are preserved; this path does not
perform C-string termination scans.

The extension is explicit: ordinary scalar-array `value`/`const-ref` modes,
legacy span modes and default results do not implicitly accept string arrays.
Read-only string-array views use separate
[`array-const-span`/`array-const-span-fixed` modes](cpp-foreign-array-spans.md).
No record, callback, arbitrary native resource or manual deallocation support
is added. [String-array template type arguments](cpp-foreign-string-templates.md)
use the same explicit boundary modes.

Hosted memory is required. String copies/concatenations can allocate, so this
is not a zero-copy, freestanding or bounded-memory contract. `noexcept`
allocation failure follows native termination behavior unless handled inside
the library. The native standard-library ABI must match the generated C++.

Tests cover by-value mutation, same-source mixed arguments, independent
returned copies, empty/nested arrays and binary strings. Native signature
checks reject borrowed results, wrong extents/elements, mutable references and
throwing declarations. The normal workload runs against handwritten Go under
five native modes, with compiler and application memory checks.
