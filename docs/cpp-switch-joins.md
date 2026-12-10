# Ownership joins in switch bodies

Switch bodies can transfer scalar Box, flat owning-record and bounded owners,
then reinitialize their bindings before later use. Subjects and case labels
must preserve ownership while dispatch selects a body.

```ts
function result(): int64 {
  let counter = box(10)
  switch (boxRead(counter)) {
    case 10: {
      const previous = counter
      counter = box(boxRead(previous) + 32)
    }
    break
    default: { counter = box(42) }
    break
  }
  return boxRead(counter)
}
```

This [runnable example](../examples/switch-joins.kirsrc) returns 42. Case-local
owners are released automatically when their case scope ends. No manual move,
free, reference count or lifetime annotation is required.

## Availability at each exit

Every normal case exit and every explicit break contributes its owner state to
the switch continuation. This includes breaks nested in blocks or conditional
branches. If any reaching path consumed a binding without reinitializing it,
reading or consuming that binding after the switch is rejected. An owner moved
before the switch can become available when every reaching path initializes it.
Without a default, the no-match path retains the incoming state.

A returning or throwing path does not reach the continuation. A continue targets
an enclosing loop, not the switch continuation. Nested switches collect their
own breaks; a loop's breaks belong to that loop. [Loop backedges](cpp-loop-joins.md) require restoration of every initially
available owner before another iteration. Consuming returns and breaks retain
their distinct exit states. Iteration-local owners may also be transferred.
Existing try/catch restrictions on exceptional outer-owner joins also remain.

Fallthrough enters a body from either direct dispatch or its predecessor.
Those two states join before validating the body. A possibly moved owner cannot
be read there until it has been reinitialized. The preceding case's local
owners and references have ended. Labels use the incoming dispatch state,
because they execute before any case body; fallthrough does not evaluate them
again. The subject is evaluated once, and reached labels retain source order.

The analysis checks all structural paths rather than assuming that a constant
condition makes an unsafe branch unreachable. It does not distinguish individual
payload values to prove a branch impossible.

## Safety and implementation

Caller consumption is still inferred across direct calls and forwarding helpers.
Readonly/mutable borrow checks, whole-record Ref freezing, constness and the ban
on partial field moves apply at every statement. References cannot be rebound or returned; case-local references cannot be
carried into another case. Borrowed parameters cannot be consumed.
Native-object, shared-owner and task control values are outside this extension.
Strict freestanding restrictions remain in effect.

[Dispatch admission](../kir/borrow_switch.go) and
[ownership flow](../kir/switch_ownership_flow.go) are independent of source syntax
and identifier names. The join records only bindings visible outside the switch;
case-local bindings cannot escape. Availability is a compile-time property.
Existing braced C++ cases, native moves and RAII implement execution without
runtime join tables or new ownership bookkeeping. Bounded reassignment evaluates
the new allocation before releasing the old destination, so a full pool can
produce an ordinary absent result even when assignment subsequently frees a slot.

One valid alternative-consuming-return Box pattern currently trips a
[Koichiro false positive](verification/kenbi-switch-box-move.md). KIR accepts that
flow; native verification of that exact pattern is pending a checker correction.
The mandatory checker gate is retained.

The [verification report](verification/switch-joins.md) records independent Go
comparisons, negative validation, native/compiler memory checks and their limits.

[Shared/weak control values](cpp-shared-controls.md) use their own copyable
handle rules; this does not make generic/capability copy proofs less strict.

[Native C++ control values](cpp-native-controls.md) use the same owner flow
while retaining their trusted binding and nonthrowing class contracts.
