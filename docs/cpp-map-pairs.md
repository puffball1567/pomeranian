# Map pair snapshots and positional iteration

`mapPairs(table)` and `table.pairs()` return an owning `Array<[K,V]>`.
Every pair preserves its key and associated value. Pair order follows the
Map's unspecified snapshot order. `mapFromPairs(pairs)` accepts an owning
array of two-element tuples and builds an independent `Map<K,V>`.
When input pairs repeat a key, the last pair supplies its value.

Use `table.pairs().unzip()` to build separate key and value arrays from the
same snapshot. The two arrays preserve positional association and can be
paired again with `zip`. [Array pairing](cpp-collection-methods.md#pairing-arrays)

Pair types can use transparent aliases in local code, parameters and results.
Imported and re-exported aliases retain the same positional fields.
[Tuple aliases](cpp-tuple-aliases.md)

```typescript
type Pair = [string, int64];
const input: Array<Pair> = [["visits", 10], ["errors", 1], ["visits", 20]];
let table = mapFromPairs(input);
const saved = table.pairs();
let total = 0;
for (const [key, value] of table) {
  total += value;
  table = table.delete(key);
}
const restored = mapFromPairs(saved);
```

Direct Map tuple iteration takes a pair snapshot once before executing the
body. It lowers to the same KIR as `for (const [key,value] of mapPairs(table))`.
Deleting, replacing or rebinding the original Map preserves the active
snapshot. The saved array also owns its keys and values independently.
Nested strings, fixed arrays, records and supported owning containers use
their ordinary value-copy rules.

Ordinary tuple destructuring supports holes, nested value patterns and
[tuple rest bindings](cpp-tuple-spread.md), including empty tails.
Local `let` bindings can be reassigned independently of the Map. Nested
loops, labels, break, continue and early return retain their checked
scope and automatic cleanup.

```typescript
for (let [key, {count, samples: [left, right]}] of measurements) {
  count += 1;
}
for (const [, value] of saved) {
  consume(value);
}
```

The pair conversion functions each evaluate their input once. Their
parameters and results use the same concrete key, value and allocation
rules as existing Map snapshots. Empty inputs return empty owning
containers. Reconstruction requires exactly two tuple elements with an
admitted key type. Fixed-array variables, named entry records and
floating-point keys fail that contract.

`table.entries()` returns `{key,value}` records for named or record-pattern
loops. Positional Map loops use the Map directly or a pair snapshot.
Indexed array/string `.entries()` loops retain their ordinal-index
semantics. [Sequence snapshots](cpp-sequence-snapshots.md)

Map pairs use the hosted automatic-memory profile. Public native
container ABI, native iterator references, bounded allocation and general
resource payloads remain further work.

The executable example returns 42 after snapshotting, deleting and
reconstructing the Map.
[Example](../examples/map-pairs.kirsrc) · [Verification](verification/map-pairs.md)
