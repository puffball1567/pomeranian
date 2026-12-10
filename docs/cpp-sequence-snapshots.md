# Owning sequence snapshots

Fixed arrays, owning `Array<T>` values and byte strings expose three snapshot
methods. Each returns an ordinary automatically owned array that can be stored,
passed, returned or processed with existing array operations.

| Method | Array result | Byte-string result |
| --- | --- | --- |
| `keys()` | `Array<int64>` | `Array<int64>` |
| `values()` | `Array<T>` | `Array<uint8>` |
| `entries()` | `Array<{index: int64, value: T}>` | `Array<{index: int64, value: uint8}>` |

Keys run from zero to the source length minus one. Values and entries preserve
source order. Empty inputs return empty arrays. Strings enumerate bytes,
including NUL and invalid UTF-8; no Unicode decoding or UTF-16 indexing occurs.

```ts
function result(): int64 {
  const values: Array<int64> = [40, 2]
  const entries = values.entries()
  let total: int64 = 0
  for (const {index, value} of entries) {
    assert(index >= 0)
    total += value
  }
  return total
}
```

The [runnable example](../examples/sequence-snapshots.kirsrc) also uses saved
keys, value copies and byte snapshots. Literal selectors such as
`values["entries"]()` use the same checks as dot syntax.

## Storage and supported values

Snapshots own independent values, rather than native iterators or views into
their source. Returning an updated source does not change an earlier snapshot.
Nested supported arrays, records, Maps and nullable function values retain their
existing automatic copies. Value classes follow the copy bounds of their fields
and keep their nominal source identity. Resource-bearing fields and
unconstrained generic copies remain rejected.

```ts
function result(): int64 {
  const original: Array<string> = ["saved"]
  const snapshot = original.entries()
  const changed = original.write(0, "updated").value
  assert(snapshot.at(0).value.value == "saved")
  assert(changed.at(0).value == "updated")
  return snapshot.length
}
```

Results are arrays, not lazy iterators. This API uses the existing hosted
allocation and collection-length contracts. Allocation failure behavior is
unchanged; no bounded-heap or throughput guarantee is implied.

## Indexed loop compatibility

Direct builtin indexed loops remain supported:

```ts
function result(): int64 {
  const values: [2]int64 = [40, 2]
  let total: int64 = 0
  for (const [index, value] of values.entries()) {
    total += value
  }
  return total
}
```

The compiler type-checks the original call, then removes the intermediate
snapshot for this builtin tuple form. Its receiver still runs once, and the
loop retains its existing index, copy and control-flow rules. Numeric fixed
arrays can therefore keep using the existing nonallocating freestanding profile
with its array-capacity opt-in. Storing `values.entries()` instead creates an
owning array and requires the hosted profile.

Stored entries contain named records. Use `for (const entry of saved)` or
`for (const {index, value} of saved)`. The tuple syntax is an optimized direct
`source.entries()` loop form, not general record destructuring. An additional
`saved.entries()` can index the saved entry records themselves.

Declared extensions retain priority for ordinary method calls and named/record
loops. The optimized tuple form requires the builtin array/string operation;
it rejects visible extension or Map entries calls rather than ignoring their
behavior. For extensions, use a named/record loop or a stored result. Map entry
records continue to use `{key, value}`, with their existing unspecified order.

Maps additionally expose owning positional pairs through `mapPairs(table)`
and `table.pairs()`. Direct `for (const [key,value] of table)` uses the same
pair snapshot. [Map pairs](cpp-map-pairs.md)

## Implementation boundaries

Three KIR snapshot operations validate receiver/result shapes, copy bounds and
metadata independently. C++ builds results with reserved native vector storage
and moves completed entry records into it. Input evaluation happens once;
stable read-only sources can be borrowed during construction. Only owned copies
escape. The snapshot helper is emitted only when a snapshot operation remains
after lowering.

Builtin saved references, optional builtin calls and explicit method type
arguments remain rejected. Keys, values and entries accept no explicit runtime
arguments. See [method lookup](cpp-collection-methods.md#lookup-and-evaluation),
[checked sequence access](cpp-sequence-access.md),
[progress](cpp-source-progress.md) and
[executed verification](koichiro-compiler-verification.md).
