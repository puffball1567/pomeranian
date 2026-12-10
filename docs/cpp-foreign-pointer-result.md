# Copying native array-pointer results

Explicit pointer-result contracts adapt C/C++ APIs returning borrowed integer
storage into ordinary fixed-array values. The pointer never reaches source
code, and the caller performs no allocation or release.

| Result mode | Exact native return for source `T[N]` |
| --- | --- |
| `array-pointer-copy` | `T*` |
| `array-const-pointer-copy` | `const T*` |

Both support flat arrays of signed/unsigned 8/16/32/64-bit integers with
**0 through 4096 elements**, under C or C++ linkage. Both require
`resultLifetime: "until-copy"` and the usual reviewed trusted contract.
Mutable native return types do not give source code a writable native alias:
the wrapper only reads the returned storage.

APIs returning one integer or a nullable result use separate
[scalar and optional pointer-copy contracts](cpp-foreign-optional-pointer.md).
Those modes do not change the null policy of the two array modes described here.

## Example

For a native C function:

```c
const uint16_t* sample_channels(uint32_t key);
```

whose documented result contains four initialized elements, a catalog entry is:

```json
{
  "name": "Channels",
  "parameters": [{"name": "key", "type": "u32"}],
  "result": "array:4:u16",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_channels",
    "languageLinkage": "c",
    "effects": "stateful",
    "noThrow": true,
    "resultPassing": "array-const-pointer-copy",
    "resultLifetime": "until-copy",
    "safety": "trusted",
    "trustReason": "Reviewed borrowed result with four initialized uint16_t elements, stable and readable through the copy, without ownership transfer."
  }
}
```

Source code receives an independent value:

```ts
import cpp { Channels } from "sample";
function result(): int64 {
  let channels = Channels(uint32(7));
  const original = channels;
  channels[0] = uint16(0);
  return int64(original[0]);
}
```

C++ functions use C++ linkage and an exact `noexcept` declaration; concrete
function-template specializations use the existing template contract fields.
[Native argument placement](cpp-foreign-argument-order.md) composes with these
results, including count-before-pointer input buffers.

## Lifetime, bounds and nulls

The wrapper calls the native function exactly once and copies the declared
number of elements before destroying its input snapshots. The copied array
does not share storage with the native result. An empty result still performs
the call but does not dereference, increment or otherwise access the pointer.
It accepts null and nonnull returns. A nonempty result traps on null **before
any element is read**. This guard remains observable even if the catalog marks
the native function `pure`; discarded calls and source evaluation order retain
the check. Traps do not unwind or recover.

A raw pointer carries no length. **The compiler cannot verify that a nonnull
pointer addresses N elements.** The reviewed native contract must guarantee
correct alignment, initialized readable elements and a lifetime covering the
entire copy, without concurrent mutation. The array extent is a binding
precondition, not a runtime discovery of allocation size. A null guard does not
repair dangling, undersized or otherwise invalid pointers. Prefer the existing
[span-copy contracts](cpp-foreign-span-result.md) when a length-bearing native
result is available.

Results may refer into a borrowed wrapper input if those conditions hold.
Such input parameters still require `noEscape: true`: native code must not store
their addresses for later use. The return can be copied immediately while the
snapshot is alive. Results into native locals or destroyed native by-value
arguments violate `until-copy`. Shared mutable native storage requires external
synchronization spanning both the call and the copy.

These modes **do not transfer ownership** and never free the returned pointer.
Do not use them for allocations that the caller is responsible for releasing.
Resource-owning results need a separate ownership contract. Lifetime and extent
claims remain trusted external obligations, not automatically Koichiro-verified
implementations or permission to bypass the project's manual-memory policy.

## Cost and scope

Copying and initialization take work proportional to the fixed extent. The
result introduces no mandatory heap allocation, but value-copy and stack costs
remain. This is not a zero-copy or measured performance claim. Exact function
pointer selection rejects different pointee types, constness, pointer depth,
parameter types and throwing C++ declarations rather than inserting casts.

Dynamic lengths, pointer-to-pointer results, native classes, records, nested
arrays, strings, resource ownership and freestanding foreign calls are not
enabled. Tests and memory-check results are recorded in
[compiler verification](koichiro-compiler-verification.md).
