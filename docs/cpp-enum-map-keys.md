# Scoped native enum Map keys

`Map<K,V>` accepts a scoped native C++ enum as a concrete key, in addition to
the existing fixed integer, boolean and byte-string keys. Key types retain
their header, native symbol and exact integer representation through aliases,
source module imports, KIR transport and nested automatic value storage.

```ts
type Mode = CppEnum<"modes.hpp", "app::Mode", uint16>

function count(): uint64 {
  const idle = enumFromValue<Mode>(uint16(0))
  const ready = enumFromValue<Mode>(uint16(42))
  let table = new Map<Mode, uint64>()
  table = mapSet(table, idle, uint64(1))
  const saved = table
  table = mapSet(table, ready, uint64(2))
  return uint64(len(saved)) + uint64(len(table))
}
```

The function returns 3. The [runnable example](../examples/native-enum-map-keys/main.kirsrc)
uses enum/string entries, sorted keys and snapshot iteration, returning 42.
Enum-only use does not require a native function catalog; the selected C++
header must still be available at native compilation.

## Key semantics

Two keys match exactly when their underlying values match within the same
native enum type. All representable underlying words are valid, including
unnamed values. Different enum identities and ordinary integers do not become
implicitly interchangeable, even if they have equal bit patterns.

C++ storage uses the real enum as `key_type`, with dedicated hash/equality
functors over its underlying integer. Managed Maps do not invoke a specialized
`std::hash<Enum>` or `std::equal_to<Enum>`. Such specializations can otherwise
introduce unreviewed calls or change key identity. A regression header deletes
both native hooks; managed construction, copy, replacement, lookup and sorted
key extraction still work. Ordinary native enum comparison guards separately
reject ADL comparison overloads.

This defines the managed Map contract; it does not expose a native STL Map
signature or claim compatibility with a foreign container's custom hash/equality
policy. Foreign container marshalling and custom source hash contracts remain
separate work.

## Operations and storage

The existing checked operations compose: construction, lookup/has, update,
deletion, key/value/entry snapshots, entry-array reconstruction, bulk construction
and right-biased merging. Duplicate keys retain the last associated value;
bulk length mismatch returns `{ok:false,value:emptyMap}`. Lookup never inserts.
Missing values retain their recursive zero/empty/null defaults.

`toSorted(mapKeys(table))` orders keys by the enum's signed or unsigned native
order. Map iteration itself remains unspecified; separately extracted key and
value arrays are not paired. Direct `for-of` traverses an independent entry
snapshot, so replacing or deleting entries in the original variable cannot
invalidate that traversal.

Values retain their existing recursive copy policy, including supported records,
fixed/dynamic arrays, nested Maps and nullable capture-free callbacks. Nested
enum-keyed Maps also work inside owning arrays and source type aliases. Generic
wrappers may vary copy-proven value types. Native enum keys remain concrete;
[integer-constrained generic keys](cpp-integer-map-generics.md) are supported separately.

Native enum keys add no descriptor allocation, reference counter, manual release
or allocator. Existing C++ `std::unordered_map` nodes, value copies and snapshots
clean up through automatic RAII. Container operations can allocate and copy;
bounded/freestanding storage, recoverable exhaustion and constant-time copying
are not established by enum key support.

## Representation and boundaries

Primitive Map type encodings are unchanged. An enum key uses its existing
canonical descriptor in `map:<key>:<value>`; the parser consumes that descriptor
as one node instead of splitting namespace/JSON colons. KIR verifies the key's
canonical descriptor and preserves the caller's recursive storage-depth budget.
Otherwise-unused key-only signatures still emit native headers, enum identity
guards and hosted-memory requirements.

Floating, aggregate, callable, owner/reference and non-integer symbolic keys remain
unsupported. Enum keys do not make an entire Map comparable or default-sortable.
Public Map/native enum ABI and foreign STL container transport remain closed;
explicit scalar or supported fixed-value exports may use the Maps privately.

See the [verification report](verification/enum-map-keys.md) for the independent
Go model, negative cases, native policy tests and compiler memory checks.
