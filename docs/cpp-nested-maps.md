# Maps inside automatic value containers

Maps participate recursively in automatic value storage. Supported shapes
include `Array<Map<K,V>>`, Map-valued Maps, fixed arrays of Maps and records
containing these values. Keys may be concrete integers, booleans, byte strings,
[scoped native enums](cpp-enum-map-keys.md) or
[integer-constrained parameters](cpp-integer-map-generics.md). Values recursively
follow the existing copy-value rules.

```ts
function copyState<T extends comparable>(
  value: { rows: Array<Map<string, T>> }
): { rows: Array<Map<string, T>> } {
  return value
}
```

Copying a record copies its nested containers as values. Changing a Map in
one copy does not alter another record, another array element or an earlier
snapshot. A lookup returns a value rather than a reference into a table.
Updating nested state requires storing the replacement at each containing
level, as shown in the [executable example](../examples/nested-maps.kirsrc).
It verifies an independent update and returns 42 from the original values.
Map-valued [conditional expressions and deferred snapshots](cpp-automatic-value-flow.md)
also retain these independent storage rules.

## Composition

Map-bearing values can use the supported array construction, checked access,
concatenation, flattening and callback transformations. Copyable records may
carry Maps in generic parameters/results, synchronous callbacks and scoped
immutable captures. Capture-free functions may also return Maps and be
stored as ordinary callable values; existing null checks and fallbacks apply.

```ts
function identityTable<T extends comparable>(
  table: Map<string, T>
): Map<string, T> {
  return table
}
function copyTables<T extends comparable>(
  tables: Array<Map<string, T>>
): Array<Map<string, T>> {
  return map(tables, identityTable<T>)
}
```

Checked generic results containing a Map are supported, such as an ordinary
wrapper returning `{ok: boolean, value: Map<string,T>}` from `mapFromArrays`.
Every symbolic leaf still needs its own copy bound, even below an empty
container or a callable signature. Unbounded parameters do not establish a
universal copy proof.

Missing Maps default to empty tables. Records recursively default their
arrays, Maps, strings, function values and scalar leaves. Floating payload
bits and string bytes are preserved by copies. Existing key-association and
duplicate replacement rules remain unchanged.

Discarding `arrayRead`, `arrayWrite` or `append` results retains argument
side effects and automatic cleanup. Discarding an update does not mutate
its input: these operations keep their existing independent value results.

## Copyability and equality remain separate

Owning a Map does not make a value comparable. Map equality, value-based
`includes` on Maps and a `comparable` constraint on Map-bearing values are
not enabled. Default sorting does not invent a Map order; explicit supported
key/comparator callbacks retain their existing rules. Map iteration order
remains unspecified. Tests observe complete associated values without
requiring a particular native order.

## Validation and allocation policy

The storage-shape checker carries one recursive budget through mixed Maps,
arrays, records and function signatures. It parses the current storage node
without recursively restarting other validators. Malformed nodes and
excessive nesting reject normally. Separate function-aware checks enforce
copy bounds and declared type parameters; depth acceptance alone is not a
copy or ownership proof.

Phantom generic type arguments participate in frontend allocation-policy
discovery. A function reference mentioning a Map, owning array or string in
its type arguments retains the required declarations/profile, even when the
runtime callable signature is scalar-only. Indexed assignment paths are
also scanned for allocating type arguments.

Owning resources, references, tasks/channels and their hidden callable forms
remain excluded. Bound closures still cannot escape their verified scope.
The strict freestanding profile continues to reject hosted Map storage,
even in an unused signature or zero-length fixed array. Its configured
storage limits and separate generic restrictions remain unchanged.
Deferred cleanup applies the same shape and copy proofs, while retaining its
separate nonthrowing direct-call and lexical lifetime restrictions.

The [verification report](koichiro-compiler-verification.md) records handwritten-Go
comparisons, ordinary rejection paths and sanitizer/Valgrind results.
These additions extend existing partial scopes; they do not establish full
C++ syntax support or JavaScript/TypeScript compatibility.
