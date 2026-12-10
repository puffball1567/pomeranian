# Value-returning adapters for mutable native parameters

Some C/C++ APIs update a pointer supplied by the caller and return `void` or
an integer status code or, with C++ linkage, a boolean status.
Explicit `inout-*` contracts adapt them to an ordinary
source function that returns the updated value. The generated wrapper copies
the first source argument into local storage, lends that storage for one native
call, and returns its final contents. The original source value stays unchanged;
callers do not allocate, free or handle a raw pointer.

| Result mode | First source parameter and result | Exact native parameters for that value |
| --- | --- | --- |
| `inout-value` | Fixed-width integer or C++ boolean `T` | `T*` |
| `inout-buffer` | Flat `T[N]` | `T*`, `std::size_t` capacity |
| `inout-buffer-uncounted` | Flat `T[N]` | `T*` |
| `inout-ref` (C++ only) | Fixed-width integer, boolean or owning string `T` | `T&` |
| `inout-array-ref` (C++ only) | Flat `T[N]` with integer, boolean or owning string elements | `std::array<T, N>&` |
| `inout-span` (C++ only) | Fixed `T[N]` with integer, boolean or string leaves | `std::span<T>` by value |
| `inout-span-fixed` (C++ only) | Same fixed array | `std::span<T, N>` by value |

Pointer modes accept signed/unsigned 8/16/32/64-bit integer `T` and, with
C++ linkage, exact native `bool` for source `boolean` values. C++ reference
modes also accept `std::string` as an owning source `string` value.
Boolean arrays use actual `bool` elements, not packed integer storage.
C linkage remains integer-only; no equivalence with C `_Bool` is inferred.
`N` is 0 through 4096.
Each listed mode also has an explicit `-status` variant, described below.
Further source parameters retain their declared passing modes and follow the
mutable argument in canonical order. `nativeArgumentOrder` can permute the
fully expanded list to match a native declaration. Counted and uncounted
buffer modes pass null for an empty array; the counted mode also passes zero.
The native contract must permit those arguments. Array-reference mode instead
passes a reference to an empty `std::array<T, 0>`; there is no null reference.

The mutable span modes also accept nested fixed arrays, up to the existing rank
eight and aggregate storage budget. Only the outer dimension becomes a view:
`[2][3]string` maps to `std::span<std::array<std::string, 3>>`, or
`std::span<std::array<std::string, 3>, 2>` for the fixed mode. A span is built
from the wrapper-local owning array, including zero-length arrays. Its elements
are mutable, but its lifetime is only the native call. It must not be retained,
released or used outside that call. In a plain mode, the native result is exactly `void`;
the source result is the updated owning array, not the span. The fixed span's
extent is a compile-time C++ signature requirement; the dynamic span receives
the same known N as its runtime size. No capacity argument is added.

Integer, boolean and owning string elements are supported, including nested
arrays of those leaves. Record/class layouts, callbacks and native resources
are not admitted through the span modes. The original pointer and array-reference
modes retain their previous narrower type contracts; allowing nested span
elements does not silently widen a C pointer ABI or add borrowed source values.

The uncounted pointer mode is intended for APIs whose extent is fixed by the
selected operation or another documented contract. It does not infer or check
a native read/write count. C++ reference modes retain the C++ type in the
generated call instead of treating a reference as a C pointer. All modes use
the same independent source-value snapshot and immediate result copy.
The string reference modes preserve byte contents, including embedded NUL,
and use normal C++ value ownership; C linkage and pointer modes do not accept
strings. Imported C++ binaries must use a compatible C++ standard-library
ABI; exact source-level signature selection does not repair a binary ABI
mismatch.

## Example

For a C declaration:

```c
#include <stdint.h>
void sample_adjust(uint16_t* value, uint16_t bias);
```

the binding entry can be:

```json
{
  "name": "Adjust",
  "parameters": [
    {"name": "value", "type": "u16"},
    {"name": "bias", "type": "u16"}
  ],
  "result": "u16",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_adjust",
    "languageLinkage": "c",
    "effects": "stateful",
    "noThrow": true,
    "parameterPassing": ["value", "value"],
    "resultPassing": "inout-value",
    "noEscape": true,
    "safety": "trusted",
    "trustReason": "Writes only the initialized value during the call and retains or releases no pointer."
  }
}
```

```ts
import cpp { Adjust } from "sample";
function result(): uint16 {
  const original = uint16(100);
  const updated = Adjust(original, uint16(20));
  assert(original == uint16(100));
return updated;
}
```

For a C++ declaration `void rotate(std::span<std::uint8_t, 3>) noexcept`, a
binding with source parameter/result `array:3:u8` selects
`resultPassing: "inout-span-fixed"`, `parameterPassing: ["value"]`,
`noEscape: true` and the ordinary nonthrowing/trusted metadata:

```ts
import cpp { Rotate } from "sample";
function result(): uint8 {
  const original: [3]uint8 = [1, 2, 3];
  const rotated = Rotate(original);
  assert(original == [uint8(1), uint8(2), uint8(3)]);
  return rotated[0];
}
```

Other parameters retain their independent snapshots and declared passing modes.
If the same source array supplies both the mutable span and a read-only buffer,
the wrapper does not promise native pointer aliasing: writes through the span
do not change the borrowed copy of the other argument. Native argument
permutations apply only after source-order evaluation and native expansion.
Empty calls and discarded results still execute the native function.

The wrapper does not interpret an operation's success or error state. Plain
modes require a native `void` result, not an ignored status code. Unwritten
buffer elements keep their input values; a partially writing native function
therefore has a fully initialized source result.

## Status-bearing updates

The seven explicit result modes `inout-value-status`, `inout-buffer-status`,
`inout-buffer-uncounted-status`, `inout-ref-status`, `inout-array-ref-status`,
`inout-span-status` and `inout-span-fixed-status` retain the corresponding
mutable argument contract and return an ordinary source record:

```ts
{ status: int32; value: [3]uint8 }
```

The binding's `result` must describe exactly the fields `status` and `value`.
`status` may be any signed/unsigned 8/16/32/64-bit integer or, with C++ linkage,
source `boolean` matching exact native `bool`. It must match the native return
type exactly. `value` must match the first source parameter
exactly and meet the base mode's type constraints. The record is built by
the generated wrapper; it is not passed as a native struct ABI.

For example, the native declaration

```cpp
std::int32_t update(std::span<std::uint8_t, 3> values,
                    std::uint8_t replacement) noexcept;
```

uses `resultPassing: "inout-span-fixed-status"`, first source parameter
`array:3:u8`, result
`record:[{"name":"status","type":"i32"},{"name":"value","type":"array:3:u8"}]`,
and `parameterPassing: ["value", "value"]`. Ordinary noescape, nonthrowing,
effects and trusted-reason metadata are still required. Source code can use
the result without pointers, release operations or a native span type:

```ts
import cpp { Update } from "sample";
function result(): uint8 {
  const input: [3]uint8 = [1, 2, 3];
  const changed = Update(input, uint8(7));
  assert(input == [uint8(1), uint8(2), uint8(3)]);
  if (changed.status != int32(0)) {
    return changed.value[0];
  }
  return changed.value[2];
}
```

No convention is imposed on zero, negative or positive codes, or on `true`
and `false`. A false boolean status does not discard updates. An error code
does not discard writes, replace output with a default, trap or throw. A
function that leaves storage untouched returns the input snapshot; partial
writes preserve the remaining input elements. Empty arrays and discarded
results still execute the native function and its effects exactly once.

For a C++ declaration `bool try_enable(bool* enabled, bool requested) noexcept`,
a binding can select `inout-value-status`, two source `bool` parameters and
the result `record:[{"name":"status","type":"bool"},{"name":"value","type":"bool"}]`.
Source code uses ordinary booleans and an owning result record:

```ts
import cpp { TryEnable } from "sample";
function enable(requested: boolean): {status: boolean; value: boolean} {
  const original = false;
  const result = TryEnable(original, requested);
  assert(original == false);
  return result;
}
```

The native declaration still needs the ordinary noescape, nonthrowing, effects
and trusted-reason metadata. `status` is the exact native return value;
`value` is the final local `bool`, including any writes made before a false
return. No raw pointer or release operation is exposed to the caller.

Status records share the aggregate storage budget: flat arrays have a maximum
extent of 4095, and nested span arrays may occupy at most 4095 storage units
in addition to their status field. Empty dimensions count as one when
validating nested type capacity, so an empty outer dimension cannot hide an
oversized element type. Ordinary non-status modes retain their 4096 limit.
C linkage supports only the three pointer/buffer variants, not references,
spans, owning strings or boolean mutable values/statuses. Extra/renamed record
fields, unknown mode suffixes and implicit status conversions are rejected.

## Contract boundaries

The first parameter must be passed as a source value and have exactly the
same type as the source result, or its `value` field for a status result.
`noEscape: true`, `noThrow: true` and a nonempty
trusted reason are required. `resultLifetime` is not used: the result is the
wrapper's own storage, not a borrowed native pointer. The native function must
not read or write beyond one scalar or the array capacity, retain or release
the pointer, or perform a nonlocal exit through the wrapper.

Exact native signature selection checks pointer/reference mutability, integer
width, array or fixed-span extent, dynamic versus fixed span, span element
constness and by-value passing, capacity type where present, native return type and C++
`noexcept`. C linkage retains its
trusted nonthrowing promise. Other borrowed inputs can be combined when their
own contracts are satisfied. The wrapper preserves source argument evaluation
order before constructing the native call.

This is a copy-in/copy-out boundary. It neither mutates the caller's original
variable nor preserves pointer identity/aliasing across source arguments.
Inputs and results may incur copies proportional to array length and string
size. String copies and native mutations can allocate; C++ value destruction
releases those resources automatically, with no user release. A native
`noexcept` declaration does not make allocation infallible: an allocation
failure may terminate rather than return a source error. Imported library
behavior remains a reviewed trust boundary rather than a Koichiro proof.
See [executed verification](koichiro-compiler-verification.md).
