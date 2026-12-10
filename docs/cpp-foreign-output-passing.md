# Mixed buffers and C++ reference outputs

The [`out-fields` and `out-fields-status` modes](cpp-foreign-out-fields.md) accept
an optional `outputPassing` list parallel to `outputFields`. It describes how
each field's initialized, wrapper-owned storage is passed to the native call.
Omission preserves the existing scalar-pointer behavior for every field.

| Mode | Field type | Expanded native arguments | Linkage |
| --- | --- | --- | --- |
| `pointer` | Fixed-width integer `T` | `T*` | C or C++ |
| `reference` | Fixed-width integer or owning string `T` | Mutable `T&` | C++ only |
| `buffer` | Flat fixed array `T[N]` of fixed-width integers | `T*`, `size_t` capacity | C or C++ |

With C++ linkage, all three modes also accept exact native `bool` for source
`boolean` fields or array elements. Boolean storage is not packed and may be
mixed with integer fields, buffers and an exact boolean or integer status.
C linkage retains its integer-only contract; no C `_Bool` equivalence or
implicit integer/boolean conversion is assumed.

An explicit `reference` output also accepts source `string` as exact native
`std::string&`. The wrapper initializes its own empty string, lends it during
one call and returns the final owning value. Multiple string references may
be mixed with integer/boolean scalars, buffers and an integer/boolean status.
Unwritten strings stay empty; partial writes and embedded NUL/high bytes are
preserved regardless of status. Output strings and their copies remain
independent, with automatic C++ destruction rather than user release.

This does not admit strings through default/explicit pointer or buffer modes,
C linkage, character-pointer ownership transfers, string views or array/class
references. An output reference and any pointer derived from its contents must
not be retained, released or used after the call. Native implementation behavior
remains an explicit reviewed contract.

If present, the list must have exactly one entry for each `outputFields` entry.
Unknown modes, a scalar passed as a buffer, arrays passed as pointers/references,
and references with C linkage are rejected. A buffer initially expands to two
consecutive native arguments; an optional
[`nativeArgumentOrder`](cpp-foreign-argument-order.md) can place them separately.
Multiple buffers have independent
capacities; no single count is reused for unrelated fields.

## Example

A C++ API may declare:

```cpp
std::int32_t read_samples(std::uint32_t key,
                          std::uint8_t* bytes, std::size_t capacity,
                          std::uint32_t& written) noexcept;
```

The catalog gives it a source result
`{status: int32; value: {bytes: [32]uint8; written: uint32}}` and these contract
fields, in addition to its header, symbol, effects and trusted safety metadata:

```json
{
  "resultPassing": "out-fields-status",
  "outputFields": ["bytes", "written"],
  "outputPassing": ["buffer", "reference"],
  "noThrow": true,
  "noEscape": true
}
```

Source code uses ordinary values:

```ts
import cpp { ReadSamples } from "sample";
function result(): int64 {
  const batch = ReadSamples(uint32(7));
  if (batch.status != int32(0)) {
    return int64(batch.status);
  }
  assert(batch.value.written <= uint32(32));
  return int64(batch.value.written);
}
```

For a C API with `uint32_t* written`, select `languageLinkage: "c"` and replace
`reference` with `pointer`. Source result usage stays the same. Void-returning
APIs use `out-fields` and return the output record without an outer status field.

### Owning string outputs

For a C++ declaration:

```cpp
bool render(std::uint32_t id, std::string& text,
            std::uint32_t* written) noexcept;
```

the source result can be
`{status: boolean; value: {text: string; written: uint32}}`, with explicit
output metadata:

```json
{
  "resultPassing": "out-fields-status",
  "outputFields": ["text", "written"],
  "outputPassing": ["reference", "pointer"],
  "noThrow": true,
  "noEscape": true
}
```

The catalog still requires the header, symbol, exact input/result types, effects
and reviewed trusted reason. Source code handles ordinary owning values:

```ts
import cpp { Render } from "sample";
function result(): string {
  const rendered = Render(uint32(7));
  // This API documents true as success; the compiler does not infer it.
  if (!rendered.status) {
    return "error: " + rendered.value.text;
  }
  return rendered.value.text;
}
```

The empty initial string and final string are automatically managed. Neither
`written` nor the status resizes, clears or validates the string implicitly.

## Bounds and lifetime

Each array is fixed at compile time. The whole result is limited to **4096
storage units**, including one unit for every scalar/status and `max(N,1)` units
for each flat array. This matches the existing source aggregate budget, including
empty arrays. For example, status + scalar + two-element array + another array
permits at most 4092 elements in the last array. Up to 64 output fields remain
supported; this is a field count, not a combined native parameter count.
An owning string consumes one shape unit; that is not a bound on its byte
length, allocation or total memory. These are hosted adapters, not bounded
allocator or freestanding-memory contracts.

Every scalar and array element starts at zero (`false` for boolean storage).
Empty buffers pass `nullptr` and
zero; the reviewed external contract must permit that pair. Nonempty buffers
pass their own `.data()` and `.size()`. Partially written outputs are preserved
regardless of status. All buffers and scalars belong to the returned value;
source copies do not share mutable output storage.

A field named `written`, or any other name, has no compiler-inferred semantics.
The wrapper does not clamp returned counts, resize arrays, assume a success code
or assert that a native result is meaningful. Callers apply the API's documented
validity rules. Native code must not write beyond the supplied capacities or
retain/release field addresses. A reference must not escape indirectly through
a stored pointer either. These remain trusted external obligations, not proof
of an imported body by Koichiro.

Exact function-pointer selection checks mutable pointer/reference distinctions,
widths, signedness, capacity types, result types and C++ `noexcept`. There is no
in-place mutation of source arguments and no user allocation/release. The output
record is not a foreign struct layout. Initialization and value copies have
costs; these modes make no unmeasured zero-copy or performance guarantee.
String copies and native updates can allocate. Native `noexcept` does not
make allocation infallible; allocation failure may terminate instead of returning
a source error. No user allocation/release API is introduced.

Dynamic capacities, pointer-to-pointer ownership transfer, references to arrays
or classes and nullable optional outputs are
not enabled. See [recorded verification](koichiro-compiler-verification.md).
