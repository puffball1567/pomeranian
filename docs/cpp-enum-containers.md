# Native enum values in owning containers

Scoped native C++ enums can be stored in hosted `Array<T>` elements and
`Map<K,V>` values. This composes with the existing recursive copyable records,
fixed arrays, nested dynamic containers and nullable capture-free callbacks.
The native header, qualified enum identity and exact underlying integer type
remain part of the type, including across source `import type` and re-exports.

```ts
type Mode = CppEnum<"modes.hpp", "modes::Mode", uint8>
type Modes = Array<Mode>
type Entry = { modes: Modes, current: Mode }

const idle = enumFromValue<Mode>(uint8(0))
const ready = enumFromValue<Mode>(uint8(42))
let modes: Modes = [idle, ready]
const original = modes
modes = arrayWrite(modes, 0, ready).value

const table = mapSet(new Map<string, Entry>(), "active", {
  modes: modes, current: ready
})
```

`original` retains `[idle, ready]`. Retrieved records and nested arrays are
independent values: editing a copy does not mutate the table or its other
snapshots. Use `mapSet` to store the edited record. Array `for-of` traverses an
independent snapshot even if its source variable is replaced or appended to.

No binding catalog is required for enum-only storage. The header must still be
available to the C++ compiler. Importing native enum members or functions uses
the ordinary reviewed catalog. The [runnable example](../examples/native-enum-containers/main.kirsrc)
uses type-only module imports and returns 42.

## Operations and failures

The existing construction, copy, append, checked access, reversal, clipped
slicing, concatenation and equality search operations retain enum identity.
`indexOf`, `lastIndexOf` and `includes` use native enum equality; an aggregate
containing a callback is not comparable merely because it is copyable.
Private generic copy wrappers require their existing recursive constraints.

Map lookup, update, deletion, key/value/entry snapshots, entry round-trips,
bulk construction and merging use the ordinary independently owned value rules.
Entry ordering is unspecified; separately extracted keys and values are not a
paired ordering contract.

Failed enum reads return `{ok: false, value: enumFromValue<Mode>(uint8(0))}`.
Zero is a valid fixed-underlying enum value even when it is unnamed. Missing
record values recursively default their enum leaves to zero, owning containers
to empty and nullable callbacks to null. Invalid writes preserve an independent
copy of the input. These failures do not trap or execute invalid native code.

## Storage and boundaries

The frontend and KIR recognize a native enum as a copyable value leaf. Existing
recursive storage, header/representation guards, hosted-memory requirements and
depth limits remain in effect. C++ `std::vector` and `std::unordered_map` retain
automatic RAII cleanup. Enum leaves introduce no allocation, reference counter,
manual release or lifetime annotation; containing containers can still allocate
and copy their contents.

[Enum ordering](cpp-enum-ordering.md) additionally supports default fixed/dynamic
sorting, enum-valued stable keys and ordered generics.

[Native enum Map keys](cpp-enum-map-keys.md) are also supported, including inside
nested containers and key-only signatures.

This does not add source enum declarations,
resource-bearing container elements, owner/reference capabilities in callbacks,
external `std::vector`/`std::unordered_map` marshalling or public native enum and
container ABI. Explicit scalar or supported fixed-value exports may use these
containers privately. Freestanding storage, bounded allocation, recoverable
exhaustion and constant-time copy are separate contracts.

See the [verification report](verification/enum-containers.md) for the
independent Go model, rejection corpus and memory-check results.
