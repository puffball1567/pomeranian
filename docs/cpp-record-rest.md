# Structural-record rest bindings

`...name` in a record pattern collects fields not selected by that pattern:

```ts
type Point = { x: int64, y: int64, z: int64 };
function sum({x: first, ...rest}: Point): int64 {
  return first + rest.y + rest.z;
}
function result(): int64 {
  let {x: head, ...tail} = {x: 1, y: 2, z: 3};
  ({x: head, ...tail} = {x: tail.z, y: head, z: tail.y});
  return sum({x: head, y: tail.y, z: tail.z});
}
```

The remainder has a statically derived structural type. Renaming `x` to `first`
excludes the source field `x`, not a field named `first`. Field selection order
does not affect the remainder's canonical type. Selecting all fields produces
the empty record type; `{...copy}` copies every field, including an empty record.
Missing selected fields are errors even when a rest binding is present.

Supported sites are declarations, reassignment, nested array/record patterns,
typed named/arrow function parameters and fixed-array iteration, including the
value pattern inside `.entries()`. The last element is a rest binding with no
trailing comma. Declarations, parameters and iteration require a simple name;
reassignment can select a checked variable-rooted field/index path, for example
`({x: point.x, ...box.rest} = value)`, with the exact derived record type.
Nested rest patterns, defaults and spread expressions are not supported.

The source is evaluated once and copied into an immutable snapshot before writes
to any target. Remainders contain value copies, including nested arrays/records
and capture-free callbacks. Modifying a mutable remainder cannot mutate its
source. `const` retains deep read-only behavior. Existing assignment type checks,
duplicate-name checks and aggregate storage limits remain in force.

Lowering emits existing KIR record construction and field reads; generated C++
uses structural value objects without a new allocator or user-managed release.
This is not JavaScript property enumeration: there are no dynamic properties,
prototypes, getters or symbol keys. Large copies and stack budgets remain separate
optimization and target-policy concerns.
