# Retained temporary instance receivers

A freshly constructed owning class can be used directly as an instance
receiver, including mutation, default arguments and independent owning results:

```ts
class Cell {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Replace(next: Box<int64>, before: int64 = this.Read()): int64 {
    this.owner = next;
    return before + this.Read();
  }
}
function makeCell(value: int64): Cell {
  return new Cell(box(value));
}
function result(): int64 {
  return makeCell(20).Replace(box(22));
}
```

The result is `42`. The receiver is materialized once in mutable owning local
storage, before explicit arguments. Each explicit argument finishes in source
order. Omitted defaults then execute through the existing retained-receiver
adapter before the method body. The receiver remains alive through the call
and is destroyed automatically afterward; a returned independent owner can
outlive it. No extra heap control block or reference count is added.

The same profile covers constructor expressions, concrete owning factories,
forwarded ownership and lazy selection between matching owning receivers.
Zero-argument methods and all-default adapters are included. Concrete owning
arguments retain their inferred read-borrow, mutable-borrow or consuming modes.
Methods still cannot consume or rebind their receiver.

## Evaluation and transfers

Receiver construction can observe or change other owners. Because the whole
receiver is ready first, later arguments may perform additional operations on
those source owners when ordinary transfer and alias checks permit it:

```ts
Observe(source).Change(source.Change(next));
```

Here `Observe` must return an independent owning value. If its construction
instead consumes `source`, the argument's later access to `source` is rejected.
Moving a named owner through a factory or selected receiver retains the normal
post-call moved state; a temporary does not restore the original binding.
Conflicting accesses in an enclosing unstaged expression also remain invalid.

Named receivers retain their existing stable binding and late-borrow behavior.
Their arguments can observe the receiver before its final mutable borrow,
without moving it into a local or copying its storage. Readonly named receivers
remain readonly. [Closed generic methods](cpp-generic-owner-methods.md) also
support retained temporary receivers. Symbolic generic methods, indirect/saved
calls and projected receivers retain
their separate limits.
[Named owner arguments](cpp-named-owner-methods.md) are retained by reference;
they are not copied or silently materialized as new owners.
[Direct owning fields](cpp-field-owner-methods.md) retain a stable named record
root while borrowing its current Box/owning-array field at the final call.
[Independent temporary fields](cpp-temporary-field-methods.md) retain their
whole record through the call and can also transfer the selected owner.

An independent returned Box or owning array transfers normally. Borrowed Ref
results still require an explicit lifetime signature and remain rejected by
the current function-result rules; a reference into a destroyed receiver cannot
be exposed by this profile. Native and bounded argument contracts are unchanged.

KIR represents these calls with the existing `snapshotArguments` flag. Its
validator distinguishes named receivers from complete fresh owning expressions,
walks temporary-receiver transfers before argument transfers, and preserves
NoConsume across inference and transport. The C++ emitter retains a fresh
receiver by value and a named receiver by reference. Child expressions always
undergo their ordinary type, ownership and reference checks.

See the [CLI example](../examples/temporary-receivers.kirsrc),
[fresh argument modes](cpp-fresh-arguments.md) and
[executed verification](verification/temporary-receivers.md).
