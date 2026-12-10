# Caller-owned native output parameters

Two void-returning binding result modes adapt native output parameters into ordinary
source return values. They work with C linkage and native C++ linkage, including
concrete C++ function-template bindings.

For APIs that update an initialized input pointer, use the separate
[copy-in/copy-out modes](cpp-foreign-inout.md). They preserve unwritten input
elements in the returned value.

Native functions that also return an integer or C++ boolean status use separate
[status-and-output contracts](cpp-foreign-out-status.md), preserving both values.

| Contract | Source result | Native parameters appended after explicit inputs | Native result |
| --- | --- | --- | --- |
| `out-value` | Fixed-width integer or C++ boolean T | `T*` | `void` |
| `out-buffer` | Fixed array `T[N]` | `T*`, `size_t` element capacity | `void` |

For example, an existing C API can declare:

```c
#include <stdint.h>
#include <stddef.h>
void sample_fill(uint32_t seed, uint32_t* output, size_t capacity);
```

Its catalog function may be:

```json
{
  "name": "Fill",
  "parameters": [{"name": "seed", "type": "u32"}],
  "result": "array:4:u32",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_fill",
    "languageLinkage": "c",
    "resultPassing": "out-buffer",
    "effects": "stateful",
    "noThrow": true,
    "noEscape": true,
    "safety": "trusted",
    "trustReason": "Reviewed synchronous write within capacity, without pointer retention, release or nonlocal exits."
  }
}
```

Source code uses a normal return value, without addresses, allocations or release:

```ts
import cpp { Fill } from "sample";
function result(): int64 {
  const samples = Fill(uint32(7));
  return int64(samples[0]);
}
```

## Storage and call semantics

The wrapper creates a zero-initialized scalar or `std::array<T,N>`, lends its
address for one synchronous call, then returns the resulting value. An unwritten
scalar or unwritten array slots therefore remain zero; zero initialization does
not assert that the external operation succeeded. Independent calls and copies
do not share output storage. The user supplies neither a pointer nor a separate
capacity. Empty arrays pass `nullptr` and zero; the native contract must permit
that combination. Native functions execute even when a result is discarded.

All eight signed/unsigned 8/16/32/64-bit integer types are supported. C++ linkage
also accepts source `boolean` with exact native `bool` storage and pointers;
unwritten boolean values remain `false`. No packed representation or implicit
integer conversion is used. C linkage remains integer-only, without a C `_Bool`
mapping. Arrays must be flat, with 0 through 4096 elements. Strings, records, nested arrays
and ownership-bearing elements are rejected. This is caller-owned output, not
a pointer return, borrowed result or transfer of external resource ownership.
Owning string outputs instead require explicit `reference` fields in
[field-output contracts](cpp-foreign-output-passing.md); they are not character
buffers through these two modes.
No `resultLifetime` is permitted. Input parameters retain their existing modes,
so counted read-only inputs can be combined with a synthesized output buffer.

Exact function-pointer selection checks native input/output types and capacity
type. C++ functions still require `noexcept`; ordinary C declarations use the
existing trusted nonthrowing contract. These plain modes reject non-void native
results: status/error values are never silently discarded. Status-plus-output
APIs use the explicit status modes linked above. Multiple scalar outputs use
separate [field-output contracts](cpp-foreign-out-fields.md). Output parameters
at other positions use an explicit
[`nativeArgumentOrder`](cpp-foreign-argument-order.md); dynamic capacities remain
unsupported. Mixed
scalar/buffer outputs use [explicit field passing modes](cpp-foreign-output-passing.md).

## Safety boundary

`noEscape: true` is required even when the function has no explicit input
parameters. The native function must not retain or release the output pointer,
write beyond capacity, or use it after return. These remain reviewed external
contract obligations; the current binding catalog does not prove external bodies
or turn `trusted` into Koichiro verification. The generated local storage eliminates
user-managed allocation/release, not all possible defects in native code.

This increment does not enable source pointer syntax, in-place mutation of
caller variables, general manual-memory blocks, or freestanding foreign calls.
It introduces no mandatory heap allocation for output storage; it does initialize
every scalar slot, and makes no unmeasured zero-copy or performance claim.

Tests cover all integer widths in C and C++, concrete templates, partial/unwritten
outputs, zero/4096 capacities, input/output composition, copies, call counts and
ordering. Native signature rejection, catalog/serialization contracts and memory
checks are recorded in [compiler verification](koichiro-compiler-verification.md).
