# Borrowed Box fields in ordered calls

Direct calls, including [closed generic instantiations](cpp-generic-owners.md),
can read or update a scalar Box field of an existing
flat owning record while evaluating independent stateful value arguments.
The field stays inside its record and is passed by native reference.

```ts
function add(value: Box<int64>, amount: int64): int64 {
  boxWrite(value, boxRead(value) + amount)
  return boxRead(value)
}

// first and second are distinct existing record variables.
const result = add(first.left, read(second.right) + 1)
```

The [complete example](../examples/field-arguments.kirsrc) returns 42. Record
parameters forward their inferred readonly or mutable borrow, including through
recursion. Callbacks may create local records and borrow their fields. Selected
calls in conditional/logical expressions keep their lazy evaluation boundaries.

## Lifetime and alias rules

Eligible fields are direct scalar Box fields anchored in an existing record
variable. C++ `auto&` aliases preserve the original field's address and
constness. Ordered nested calls run first, independent values are snapshotted,
and the final call receives references rather than copied or moved owners.
Staging adds no allocation, release, reference count or runtime ownership table.
This does not remove allocations explicitly requested by factories or copies
of ordinary value arguments.

Readonly calls may observe the same field or two fields from the same record.
When any argument mutably borrows or consumes, the **entire containing record**
is the exclusive borrow unit. Distinct fields of one record do not become
independent mutable roots. Consequently these operations remain rejected:

```ts
updatePair(first.left, first.right, amount) // overlapping whole-record roots
add(first.left, read(first.right))         // conflicting sibling read
```

Use a preceding statement to compute dependent scalar arguments. Calls with
fields of distinct records can compose directly. A const record permits readonly
field calls and rejects mutation. Live references to either field block an
exclusive use of the record. Moved whole records cannot be observed afterward.
These are existing ownership rules; operand staging does not bypass them.

Stable field observations also work inside value operands, such as
`inspect(owner, boxRead(other.right) + step())`, and as scalar arguments to
whole-record consuming calls. This borrows the observed record and transfers
only the explicitly consumed whole owner. A field can be read while creating
a fresh independent Box; extracting or consuming the existing field remains
unsupported.

## Composition and limits

Payloads cover boolean and signed/unsigned 8/16/32/64-bit integers. Checked
bounded observations can provide scalar sibling values at capacities zero, one
and two, including [eligible temporary bounded snapshots](cpp-bounded-snapshots.md).
These combinations retain ordinary hosted record Boxes; they do not
establish bounded record storage or a freestanding heap profile.

[Independent temporary factories and whole-record selections](cpp-temporary-fields.md)
can supply field borrows by retaining a whole-record local through invocation.
Other unproved base lifetimes remain excluded. Symbolic generic/indirect owner signatures, unproved
lifetime-bearing inputs, partial moves, escaping references and public owner
ABI retain their separate limits. Independent scalar observations of temporary
fields can compose with [temporary owner calls](cpp-owner-temporaries.md); they
do not retain a field reference across later operands. Imported functions
retain their explicit trusted contracts.

[Stable argument eligibility](../kir/stable_owner_arguments.go) reuses the
[existing field root proof](../kir/owner_mutable_projections.go).
[C++ staging](../kir/call_arguments_cpp.go) binds eligible lvalues by reference;
ordinary ownership validation retains alias and moved-state checks. See the
[verification report](verification/field-arguments.md) for finite behavioral,
allocation-counter and memory-tool evidence.
