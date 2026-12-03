# Owning Map values

`Map<K,V>` can own supported fixed arrays, `Array<T>` values, records and
nullable capture-free function values. Keys retain the concrete integer,
boolean, byte-string and [scoped native enum](cpp-enum-map-keys.md) families. No pointer or iterator into the table is
returned. Integer-constrained [generic key parameters](cpp-integer-map-generics.md)
compose with the same value-storage policy.

[Scoped native enum leaves](cpp-enum-containers.md) are also valid values,
including inside the supported copyable aggregates and nested containers.
Native enum keys have their own checked key policy; public native container ABI
remains closed.

```ts
type Batch = { samples: Array<int64>, label: string }
const original = mapSet(new Map<string, Batch>(), "answer", {
  samples: [20, 22], label: "measurements"
})
const changed = mapSet(original, "answer", {
  samples: [99], label: "updated"
})
```

`original` still owns `[20,22]`. Copying a Map, updating/deleting an entry,
retrieving a value or collecting a snapshot preserves independent storage.
Nested arrays and strings belong to their containing values. Changing a
retrieved record does not implicitly update the table; use `mapSet` to store
that new value.

The [executable example](../examples/map-values.kirsrc) iterates record/array
values, verifies independent updates and returns 42.

## Operations and defaults

The supported value shapes compose with `new Map<K,V>()`, entry-array
constructors, `mapGet`, `mapHas`, `mapSet`, `mapDelete`, `mapTake`, `mapClear`, `len`, `mapKeys`,
`mapValues`, `mapEntries`, `mapFromEntries`, `mapPairs`, `mapFromPairs`,
`mapFromArrays` and `mapMerge`.
Existing operand ordering, eager evaluation and duplicate-key replacement
rules remain unchanged.

`mapGet` returns `{ok: boolean, value: V}`. Missing keys return `ok: false`
without inserting. Every value leaf is default-initialized: zero/false, an
empty string or owning array, a null function value, or a fixed array/record
of those defaults. Zero-length fixed values retain their element contract.
Float copies preserve their original bit patterns, including signed zero
and NaN payloads; Map values are not compared to establish ownership.
`mapTake` uses the same missing-value defaults and also returns the remaining
table. See [checked Map methods](cpp-checked-value-methods.md#map-methods).
`insertIfAbsent`, `replace` and `exchange` keep the updated Map available in
the result. `exchange` also exposes the previous value and its presence flag.
[Checked Map writes](verification/map-checked-write.md)

Use `filter` or `partition` to select entries with a typed predicate. The
callback receives value copies, and each result owns its entries independently.
See [Map methods](cpp-checked-value-methods.md#map-methods).

Snapshots and entry constructors copy whole values. `mapFromArrays` retains
its checked length result and returns an empty table on mismatched lengths.
Duplicate keys retain the final associated value; merging favors the right
operand. Iteration order is unspecified. Use `table.pairs().unzip()` to
obtain aligned key and value arrays from a single snapshot.
[Map pair snapshots](cpp-map-pairs.md)

Stable string keys can use [internal read borrows](cpp-map-read-keys.md)
without changing these independent value results.

## Callable and generic values

```ts
function increment(value: int64): int64 { return value + 1 }
function identity(value: int64): int64 { return value }
const handlers = mapSet(new Map<string, (value: int64) => int64>(),
  "increment", increment)
const answer = (mapGet(handlers, "increment").value ?? identity)(41)
```

Callable values retain their actual target; absent values are null. Existing
capture/escape rules apply. This adds no runtime closure environment or
reference to a Map entry.

```ts
function replace<T extends comparable>(
  table: Map<string, Array<T>>, key: string, row: Array<T>
): Map<string, Array<T>> {
  return mapSet(table, key, row)
}
```

Direct generic Map value signatures support inference, explicit arguments,
specialization and nested records/arrays/functions when each symbolic leaf
has a recursive copy-value proof. Unbounded parameters are rejected even for
unused signatures or empty storage. [Integer-constrained generic key
parameters](cpp-integer-map-generics.md) compose with these value proofs.

The KIR validator checks these proofs independently of frontend tags, in
signatures, bodies and type arguments. Constraint tags are normalized below
Map values during transport. Native dependency discovery follows Map values
for record definitions, fixed/owning arrays, strings and floating signatures,
including otherwise-unused declarations.

## Remaining boundaries

- Owning resources, references, channels/tasks and their hidden aggregate or
  callable-signature forms are excluded from Map value storage.
- [Nested Map storage](cpp-nested-maps.md) and generic record signatures owning
  Maps follow the same recursive copy-value rules; they do not admit resources
  or make Map-bearing records comparable.
- Maps require the hosted allocation policy, even when a table or fixed value
  is empty. The strict freestanding profile does not acquire an allocator.
- This does not add heterogeneous/dynamic values, implicit numeric conversion,
  shared object identity or general external C++ container bindings.

The [Map predicate report](verification/map-predicates.md) records handwritten
C++ comparison and compiler/runtime memory results. The
[progress inventory](cpp-source-progress.md) lists the implementation status
and remaining boundaries.
