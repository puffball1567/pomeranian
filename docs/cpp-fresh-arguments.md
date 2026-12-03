# Fresh owners as instance method arguments

An owning method can prepare a new Box using its current value and adopt that
Box without requiring a separate user-written temporary:

```ts
class Cell {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Replace(next: Box<int64>): void { this.owner = next; }
}
function result(): int64 {
  let cell = new Cell(box(41));
  cell.Replace(box(cell.Read() + 1));
  return cell.Read();
}
```

This returns `42`. The compiler constructs the incoming owner completely before
the method borrows the receiver. Replacing the field then releases its former
owner automatically. No user-managed free or lifetime annotation is required.

## Materialization and passing modes

Fresh owning expressions use the existing `snapshotArguments` contract on a
stable named or [retained temporary](cpp-temporary-receivers.md), nonconsuming
instance receiver. Each complete argument finishes
left to right before the final call. Owning results remain in mutable local
storage for the duration of the call:

- A read borrow observes that local without transferring it.
- A mutable borrow can update the local; it is not made const by staging.
- A consuming parameter receives a move of the local. The callee may adopt it
  or return its ownership to the caller.

An unconsumed local is destroyed after the call. A moved local does not destroy
the transferred resource. A returned owner remains live beyond the call. With
multiple fresh operands, earlier owners remain alive while later operands are
computed. Value arguments retain their ordinary independent snapshot semantics.

Supported owning expressions include Box and owning-array construction, owned
record/class construction, factories, owning array clones and checked owner
selection. A selected existing owner moves into the result only on the selected
path; subsequent use of a possibly moved source remains rejected. Fresh bounded
and native owners preserve their existing checked pool and import contracts.
Copied observations through a Ref may initialize a new Box, while the original
Ref's lifetime still protects its own source.

A fresh argument can also pass through a retained-receiver
[default adapter](cpp-owner-defaults.md). Its owner is prepared before omitted
defaults, and its borrow/consume mode is inferred across the adapter normally.

## Whole owning-array replacement

A direct `Array<Box<T>>` field can be replaced with a complete matching owner:

```ts
queue.Replace(arrayBoxClone(queue.items));
```

The entire clone is ready before replacement. Existing array elements and
storage are released by move assignment. Direct `record-set` and checked
single-field `value-set` use the same prepared replacement as Box fields.
Partial owner-field extraction, compound owner updates, readonly writes and
replacement while the containing owner has a live view remain rejected.

## Preserved boundaries

A bare named owner is not silently moved into a temporary for a borrowing
parameter. [Named owner calls](cpp-named-owner-methods.md) retain its original
storage through a checked final borrow or transfer instead.
A named-record owner field uses the [field borrowing profile](cpp-field-owner-methods.md);
use an explicit clone when independent ownership is required. [Closed generic
methods](cpp-generic-owner-methods.md) also admit concrete fresh owner slots.
Symbolic generic, indirect/saved-call and explicit reference/shared/task/channel argument profiles
retain their separate rules.

Every accepted argument tree still undergoes ordinary type, transfer and alias
validation. KIR rechecks receiver liveness after argument evaluation. Consuming
the receiver to produce an argument, mutating a const receiver, conflicting with
a live Ref, or combining exclusive uses in an unstaged enclosing expression
remains invalid. No raw native exception or ABI contract is inferred here.

Staging adds local wrappers rather than a new reference-counting runtime or
heap control block. Requested Box construction and deep clones retain their
normal allocation costs. The verification probe separately counts those payload
allocations; this feature does not promise allocation-free owner construction.

See the [runnable example](../examples/fresh-arguments.kirsrc) and
[verification results](verification/fresh-arguments.md).
