# Scalar and optional pointer-copy results

Borrowed C/C++ integer pointers can produce scalar values or explicit optional
results, in addition to the existing [required array-copy modes](cpp-foreign-pointer-result.md).
All modes copy before input snapshots expire. They neither expose native
addresses nor transfer or release native ownership.

Matching [read-only pointer input modes](cpp-foreign-pointer-input.md) can pass
scalar/optional values and fixed arrays back into native APIs. Immediate result
copies may safely refer to those wrapper-local snapshots under both contracts.

| Result mode | Exact native return | Source result |
| --- | --- | --- |
| `value-pointer-copy` | `T*` | Integer `T` |
| `value-const-pointer-copy` | `const T*` | Integer `T` |
| `optional-value-pointer-copy` | `T*` | `{present: boolean; value: T}` |
| `optional-value-const-pointer-copy` | `const T*` | `{present: boolean; value: T}` |
| `optional-array-pointer-copy` | `T*` | `{present: boolean; value: T[N]}` |
| `optional-array-const-pointer-copy` | `const T*` | `{present: boolean; value: T[N]}` |

`T` is a signed/unsigned 8/16/32/64-bit integer. Optional arrays allow 0 through
4095 elements: the presence flag shares the existing 4096-unit source aggregate
budget. Required array modes retain their 4096-element limit. Optional results
must have exactly `present` and `value` fields with the types shown; the source
record is wrapper-owned storage, not a native record ABI.

## Null policy

Required scalar modes trap on null before dereferencing. Their check remains
an observable effect even when the native function is marked pure, like the
existing nonempty required array modes. Traps do not recover or unwind.

Optional modes interpret null as **absence**, not as a trap or an inferred API
error code. They return `present: false` with a zero-initialized payload, without
reading the pointer. Nonnull returns produce `present: true` and an independent
copy. A present scalar zero is therefore distinct from an absent scalar. An
optional zero-length array also preserves the distinction between null and
nonnull, even though both payloads are empty and neither pointer is dereferenced.

The native function is called once, including for empty or discarded results.
No null policy changes implicitly: existing required array bindings still trap
on nonempty null returns. Binding authors select the contract matching the API;
source callers explicitly inspect `present` before using an optional value's
meaning. Reading the initialized payload without that check is defined, but it
does not make an absent value present.

## Example

Given `const int32_t* sample_lookup(uint32_t key);`, whose null return means
"not found", a C binding entry can be:

```json
{
  "name": "Lookup",
  "parameters": [{"name": "key", "type": "u32"}],
  "result": "record:[{\"name\":\"present\",\"type\":\"bool\"},{\"name\":\"value\",\"type\":\"i32\"}]",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_lookup",
    "languageLinkage": "c",
    "effects": "stateful",
    "noThrow": true,
    "resultPassing": "optional-value-const-pointer-copy",
    "resultLifetime": "until-copy",
    "safety": "trusted",
    "trustReason": "Nonnull results refer to an initialized int32_t readable and stable through the copy, without ownership transfer."
  }
}
```

```ts
import cpp { Lookup } from "sample";
function result(): int64 {
  const found = Lookup(uint32(7));
  if (!found.present) {
    return -1;
  }
  return int64(found.value);
}
```

The catalog requires `resultLifetime: "until-copy"`, an explicit trusted reason,
and the usual nonthrowing contract. Exact native type checks preserve pointer
constness, pointee width, arguments and C++ `noexcept`, including concrete
template specializations. Borrowed input modes retain their `noEscape` rules.

## Safety and cost

For each nonnull result, the native contract must guarantee readable initialized
storage for the declared scalar/extent, proper alignment and validity through
the entire copy, without concurrent mutation. Null handling does not prove a
nonnull pointer's provenance, lifetime or length. These remain reviewed native
obligations, not automatically Koichiro-verified library bodies.

Do not use these contracts for allocations requiring caller release. There is
no generated deallocator and no ownership-transfer inference. Strings, records,
native classes, nested arrays, resource owners and general source pointer syntax
remain outside these modes.

Scalars require one copy; arrays require work proportional to their fixed
extent, including payload initialization. No mandatory heap allocation or user
release is introduced, but these are not zero-copy or measured performance
claims. See [verification results](koichiro-compiler-verification.md).
