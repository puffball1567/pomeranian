# Native status and caller-owned output

Two explicit binding modes preserve a native integer or C++ boolean status alongside an output
value. They work with C linkage and concrete native C++ template bindings.
They extend [caller-owned output parameters](cpp-foreign-out-results.md); plain
`out-value`/`out-buffer` still require an exact native `void` result.

| Contract | Source result | Appended native arguments | Native result |
| --- | --- | --- | --- |
| `out-value-status` | `{status: S; value: T}` | `T*` | `S` |
| `out-buffer-status` | `{status: S; value: T[N]}` | `T*`, `size_t` capacity | `S` |

`S` and `T` independently support signed/unsigned 8/16/32/64-bit integers.
With C++ linkage, either may also be source `boolean`, matching exact native
`bool`. Boolean buffers contain actual `bool` elements. C linkage remains
integer-only; no C `_Bool` mapping or implicit integer/boolean conversion is
introduced.
The source result is a structural wrapper record, **not an imported native
struct layout or struct-return ABI**. Exactly the fields `status` and `value`
are required. Their declaration order does not change the record type.

For example, a native declaration can be:

```c
#include <stdint.h>
int32_t sample_read(uint32_t key, uint64_t* output);
```

An explicit catalog function entry is:

```json
{
  "name": "Read",
  "parameters": [{"name": "key", "type": "u32"}],
  "result": "record:[{\"name\":\"status\",\"type\":\"i32\"},{\"name\":\"value\",\"type\":\"u64\"}]",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_read",
    "languageLinkage": "c",
    "resultPassing": "out-value-status",
    "effects": "stateful",
    "noThrow": true,
    "noEscape": true,
    "safety": "trusted",
    "trustReason": "Reviewed synchronous write without pointer retention, release or nonlocal exits."
  }
}
```

The serialized record type is catalog metadata; ordinary source uses
`{status: int32; value: uint64}`. Source code calls the API without managing
the output address:

```ts
import cpp { Read } from "sample";
function result(): int64 {
  const response = Read(uint32(7));
  // This particular API defines zero as success.
  if (response.status != int32(0)) {
    return int64(response.status);
  }
  return int64(response.value);
}
```

## Semantics and limits

The wrapper zero-initializes output storage, calls the native function once,
and returns both the exact status and the output. No status value is interpreted
as success, converted between integers and booleans or mapped to an exception.
Negative and unsigned status values retain their widths and values; native
`bool` statuses remain exactly `true` or `false`. A false status does not
discard writes. An unwritten output remains zero (`false` for boolean storage);
a partially written output retains both written and zero-initialized
slots, regardless of status. Users must apply their API's documented validity
and success rules; initialization alone does not make a failed result meaningful.

The array capacity is fixed at compile time, from 0 through 4095 elements.
The existing frontend aggregate limit is 4096 scalar slots, including the status
field; plain output buffers without a status retain their 4096-element limit.
Empty arrays pass `nullptr` and zero capacity. Ordinary inputs precede the
synthesized output pointer and optional capacity. Independent calls and copies
do not share output storage.

Exact native function-pointer selection rejects mismatched status widths,
signedness, output pointer types and capacity types. C++ declarations must be
`noexcept`; ordinary C declarations retain a mandatory trusted nonthrowing
contract. `noEscape: true` is mandatory and `resultLifetime` is forbidden.
The external function must not retain/release the pointer, overrun capacity or
perform a nonlocal exit. These are trusted external obligations, not automatic
proof of external code by the catalog or Koichiro.

This introduces no mandatory output-storage heap allocation or manual release.
Initialization and value copies still have costs; no zero-copy or speed claim
is made. Multiple scalar outputs use [field-output contracts](cpp-foreign-out-fields.md).
Mixed scalar/buffer outputs use [explicit field passing modes](cpp-foreign-output-passing.md).
Caller-variable mutation, dynamic capacity,
pointer returns, arbitrary foreign records and resource ownership remain separate
work. See [executed verification](koichiro-compiler-verification.md) for contract,
signature, differential and memory tests.
