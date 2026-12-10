# Multiple native output parameters

Explicit `out-fields` and `out-fields-status` contracts adapt trailing scalar
output pointers to an ordinary source record. C linkage and concrete C++
function-template bindings use the same source interface. Optional
[`outputPassing` modes](cpp-foreign-output-passing.md) extend this to mixed fixed
buffers and scalar outputs, including C++ mutable scalar references.
Explicit reference fields may also hold owning strings; their initialized
storage, lifetime and allocation boundaries are described in the linked modes.

| Contract | Source result | Native return |
| --- | --- | --- |
| `out-fields` | Record of output fields | Exact `void` |
| `out-fields-status` | `{status: S; value: RecordOfOutputs}` | Exact integer or C++ boolean `S` |

The `outputFields` list names fields in **default native parameter order**, after all
explicit inputs. An optional [`nativeArgumentOrder`](cpp-foreign-argument-order.md)
then permutes the complete expanded input/output list. Every output field must
appear exactly once. Order is never
inferred from alphabetical field order or source record spelling. For status
mode, the list refers to fields inside `value`, not to `status` or dotted paths.
The status remains a native return value, not an additional output pointer.

## Example

Consider a native C declaration:

```c
#include <stdint.h>
void sample_dimensions(uint32_t key, uint32_t* width, uint32_t* height);
```

A catalog function entry is:

```json
{
  "name": "Dimensions",
  "parameters": [{"name": "key", "type": "u32"}],
  "result": "record:[{\"name\":\"height\",\"type\":\"u32\"},{\"name\":\"width\",\"type\":\"u32\"}]",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_dimensions",
    "languageLinkage": "c",
    "resultPassing": "out-fields",
    "outputFields": ["width", "height"],
    "effects": "stateful",
    "noThrow": true,
    "noEscape": true,
    "safety": "trusted",
    "trustReason": "Reviewed synchronous writes to separate scalar outputs without retention, release or nonlocal exits."
  }
}
```

The record type is canonicalized as `height`, then `width`; the native function
still receives the width pointer first. Source code requires no pointer storage
or release operation:

```ts
import cpp { Dimensions } from "sample";
function result(): int64 {
  const size = Dimensions(uint32(7));
  return int64(size.width) * int64(size.height);
}
```

If the native function instead returns `int32_t`, use `out-fields-status` and
the source result `{status: int32; value: {height: uint32; width: uint32}}`.
The same `outputFields` order applies. The exact status and all output fields
are preserved without interpreting any code as success or failure.

## Storage, validation and safety

Without `outputPassing`, each output record contains 1 through 64 flat scalar fields.
Widths and signedness may differ between fields. Signed/unsigned 8/16/32/64-bit
integers are supported; C++ linkage also accepts source `boolean`, matching
exact native `bool`. Status mode accepts the same scalar types for `S`.
C linkage remains integer-only; C `_Bool` is not inferred.
The limit matches the frontend's existing record-field limit. Empty records,
duplicate/missing/unknown field names, implicit array outputs, nested output fields, strings,
and ownership-bearing fields are rejected. The status wrapper's
required `value` record is not an arbitrary nested-output contract.

The generated wrapper creates a zero-initialized local record and passes the
address of each selected field for one synchronous native call. Unwritten fields
stay zero (`false` for boolean fields). Partially written fields are returned
even for nonzero integer or false boolean status codes;
callers must apply the API's documented success and validity rules. Independent
calls and source copies do not share writable output storage. Discarding the
result does not discard a stateful native call.

Exact native function-pointer selection checks every pointer type and the native
return type. C++ declarations must be `noexcept`; C linkage retains its explicit
trusted nonthrowing contract. All modes require `noEscape: true`, forbid a
borrowed-result lifetime and require the native implementation not to retain,
release or access the pointers after return. Scalar pointer/reference modes
permit writes only to the selected scalars, not treating them as one C array.
The explicit buffer mode separately permits writes within each supplied capacity.

The source record is wrapper-owned storage, **not a native struct ABI import**.
`outputFields` is rejected on other result modes. There is no mandatory heap
allocation for output storage, but initialization and value-copy costs remain;
this is not a zero-cost performance claim. Reviewed catalog contracts remain
trusted, not automatically Koichiro-verified external implementations.

Mixed scalar/buffer outputs and arbitrary output positions use the explicit
contracts linked above. Nullable/optional output
pointers, in-place caller mutation, native class ownership and automatic header
discovery remain separate work. See [verification results](koichiro-compiler-verification.md)
for contract matrices, exact-signature rejection, handwritten-Go comparisons and
memory checks.
