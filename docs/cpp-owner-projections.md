# Read-only fields of owning records

Lazy value expressions can read the Box fields and copyable metadata of a
supported owning structural record. Existing record variables remain owned by
their scope; observing a field does not copy or consume the whole record.

```ts
type Resource = { owner: Box<int64>, tag: int64 }

function value(record: Resource): int64 {
  return boxRead(record.owner) > 0 ? record.tag : 0
}

function result(): int64 {
  const record: Resource = { owner: box(1), tag: 42 }
  return value(record)
}
```

The [example](../examples/owner-projections.kirsrc) returns 42. `value` infers a
read-only borrow of its record parameter. The same record can be observed again
or transferred afterwards under its ordinary ownership rules. All nine current
Box payload families are supported: boolean and signed/unsigned 8/16/32/64-bit
integers.

## Field calls and temporary records

```ts
function read(owner: Box<int64>): int64 {
  return boxRead(owner)
}

function clone(owner: Box<int64>): Box<int64> {
  return box(boxRead(owner))
}

function inspect(flag: boolean, record: Resource): int64 {
  const before = flag ? read(record.owner) : boxRead(record.owner)
  const independent = flag ? clone(record.owner) : box(record.tag)
  return before + boxRead(independent)
}
```

Read-only direct functions may borrow a field. A factory may use that borrow
to create a new independent owner. No field owner moves into that factory, and
the original record remains available. Repeated read-only arguments of the same
field or different fields retain the normal alias rules.

The base may also be a fresh record literal, an owner-returning direct call or a
supported whole-record selection. `boxRead(make().owner)` observes the field
while its temporary record is alive, then returns a scalar copy. All resources
of that temporary are destroyed automatically. Conditional constructors and
calls still run only on their reached path.

Selecting whole variables is a transfer even when only metadata is observed:
`(flag ? left : right).tag` materializes a selected record and returns a copy of
its tag. Both possibly moved sources become unavailable until reinitialization.
Similarly, `pass(record).label` retains the consuming callee's transfer contract.
Reading an existing `record.tag` directly remains a borrow. This extension does
not turn whole-owner selection into reference selection.

## Independent metadata values

Strings, fixed/dynamic arrays, Maps and nested ordinary copyable records retain
their existing value semantics when selected from an owning record. The result
is an independent snapshot, not a view into the record. A selected snapshot may
outlive a subsequent whole-record transfer or temporary-record destruction.
Mutating a copied array/Map/metadata record does not change the original.

Copying only requested metadata does not copy the enclosing owners. Strings,
containers and other copied metadata retain their normal copy/allocation costs;
scalar field observation adds no allocation or reference count. Functions that
explicitly create a new Box retain that constructor's normal allocation.

Copyable field results also participate in existing ordered value staging,
including arithmetic next to checked bounded-pool observations. Evaluation
copies the field result before ending a temporary record's lifetime; it does
not stage a copy of the move-only base. The [bounded observation contracts](cpp-bounded-observations.md)
continue to define pool presence, capacity-zero results and cleanup boundaries.

## Preserved restrictions

Partial field extraction or a consuming call on an owner field remains an
error. [Mutable field calls](cpp-mutable-owner-fields.md) require a stable
mutable record binding; const, temporary and selected bases remain rejected. [Whole-record spread](cpp-record-spread.md#whole-owning-record-operands)
is supported as a consuming operation. [Copyable metadata
mutation](cpp-owned-record-metadata.md) requires a stable mutable root.
[Whole Box field replacement](cpp-owner-field-replacement.md) requires a
matching independent incoming owner. Nested owning records, owner arrays,
captured outer owners, escaped field references, generic owner
specialization and public owner ABI retain their existing restrictions. Const
metadata snapshots can be read; mutable snapshots use their ordinary `let`
bindings. The strict freestanding profile still rejects hosted owning storage.

The [projection admission](../kir/owner_projections.go) checks the actual field
name/type and a supported whole-record base. [Lazy argument admission](../kir/lazy_owner_arguments.go),
[owner factories](../kir/owner_selection.go) and
[ordered copy-value staging](../kir/foreign_effects.go) share this rule.
The ordinary ownership walk still checks call modes, moved states and aliases;
admission supplies no ownership exemption. The frontend already represents
these typed field expressions, and no new source syntax or KIR opcode is added.

[Stable field references](cpp-record-field-references.md) can also observe Box
fields while freezing the whole containing record for the descriptor scope.
Temporary and selected record bases remain restricted to immediate value reads.

## Verification

[Source-to-native tests](../internal/cppfrontendtest/owner_projections_test.go)
compare complete fields, factory traces, long/NUL strings, independent Maps and
fixed/dynamic arrays with handwritten Go. They cover all nine payload families,
temporary/selected records, read-only factories, callback-local records,
separate public C++/scalar C ABI wrappers and zero/one/two-slot bounded arithmetic.
Static tests preserve consuming and invalid mutable-field errors and moved-state
joins.
Executed modes and exclusions are recorded in
[the verification report](verification/owner-projections.md).
