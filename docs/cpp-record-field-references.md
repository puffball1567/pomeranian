# Read-only references to Box fields

`boxRef` can observe a direct scalar Box field in a stable whole-record binding:

```ts
function result(): int64 {
  let counter = { value: box(40), tag: 7 }
  let before = 0
  {
    const view = boxRef(counter.value)
    before = refRead(view).value
  }
  counter.value = box(before + 2)
  return boxRead(counter.value) // 42
}
```

The field must belong to an existing supported flat owning-record variable.
Const roots and read-borrowed record parameters may be observed. A temporary
factory result or selected whole-record value cannot supply a reference.
Bind a fresh whole record first when an observation must be stored.

## Lifetime and alias rules

A stored reference freezes the **whole containing record** for its lexical
scope. Payload writes, Box field replacement, metadata updates, whole-record
moves/spreads and reinitialization remain rejected while any observation lives.
This also applies to other fields of the same record. Copying a descriptor
keeps the same origin and does not shorten that lifetime at its last use.
Independent records can still be updated through ordinary checked calls.

```ts
let first = makeCounter()
let second = makeCounter()
{
  const view = boxRef(first.value)
  const alias = view
  readAndUpdateOther(alias, second) // Independent mutable root.
  // first.value = box(1) is rejected until this scope ends.
}
first.value = box(42)
```

These examples assume appropriate declarations. The lifetime rules are inferred;
no user release, explicit move or lifetime annotation is required. A call that
combines an observation with an exclusive use of the same record is rejected,
even when the descriptor is temporary.

A transient observation such as `read(boxRef(record.value))` ends with its
expression. Its scalar/checked-record snapshot can participate in lazy and
ordered value expressions without storing a reference. Updates can resume in
a later statement. A metadata RHS may read a transient field reference before
the destination update, subject to the existing same-root invalidation rules.

## Representation and limits

The existing immutable private `Ref<T>` descriptor stores a `const T*`; creation
and copying allocate no memory, copy no Box/record and add no reference count.
`refRead`, `refHas`, contextual null and `refEqual` keep their existing behavior:
missing references read as `{ ok: false, value: zero }`, and equality compares
storage identity rather than scalar payload values. Payloads are boolean and
signed/unsigned 8/16/32/64-bit integers.

Matching references and null values can be joined through
[conditional selection](cpp-reference-selection.md); all candidate containing
records remain frozen while the resulting view lives.

References cannot be returned, rebound, captured, stored in containers or
transported through public/native ABI. Mutable references,
general projected/native-address lifetimes and general loop/switch lifetime
joins remain outside scope. [Borrowed loops](cpp-borrow-loops.md) support stable
outer observations and iteration-local views without outer-owner consumption.
[Borrowed switches](cpp-borrow-switch.md) similarly end case-local observations
before entering a fallthrough destination.
Callback-local observations work without capturing
an outer owner. Private views may be used behind supported value-only public
C++/scalar C ABI wrappers. Hosted Box/Ref restrictions and the strict freestanding
profile remain unchanged.

[Stable origin admission](../kir/owner_field_references.go) reuses the checked
whole-variable/field shape. [Reference flow](../kir/reference_flow.go) records
the containing record name, so ordinary ownership and record-write guards block
all exclusive uses while views live. Emission uses the existing Box `.borrow()`
operation and descriptor; no runtime borrow registry or new opcode is added.
See [verification](verification/record-field-references.md) for executed results.
