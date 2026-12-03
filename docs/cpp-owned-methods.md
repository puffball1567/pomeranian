# Methods on owning class receivers

Classes with direct `Box<T>` or `Array<Box<T>>` fields use move-only storage.
Their ordinary instance methods retain the caller's owner and automatically
borrow it read-only or mutably according to the method body:

```ts
class Counter {
  owner: Box<int64>
  writes: int64 = 0

  Read(): int64 { return boxRead(this.owner); }
  Add(n: int64): void {
    boxWrite(this.owner, boxRead(this.owner) + n);
    this.writes++;
  }
  Forward(n: int64): void { this.Add(n); }
  Reset(n: int64): void { this.owner = box(n); }
}

function result(): int64 {
  let counter = new Counter(box(20));
  counter.Forward(22);
  return counter.Read();
}
```

The example returns `42`. Updates happen in existing storage; the method does
not copy or consume `counter`. Replacement of an owner field automatically
releases its former value. Methods may return independent fresh owners or
ordinary value snapshots. Whole-class assignment still transfers the owner.

## KIR contract

The frontend emits `noConsume: true` on the owning instance receiver parameter.
Its ownership mode is inferred through the existing call-graph fixed point,
including recursive calls: a read-only body selects `borrow`, and mutation
selects `borrow-mut`. Helper calls, resource operations, field writes and calls
to other methods/setters contribute their normal effects. The contract is
preserved by KIR encode/decode; it does not introduce an unchecked emitter path.

KIR rejects receiver consumption, ownership escape and rebinding rather than
promoting a `noConsume` parameter to `consume`. An explicit `consume` or `value`
mode is incompatible with this contract; a scalar parameter cannot carry it.
The body is checked with the final borrow capability. A getter remains an
explicit read-only borrow, so calling a mutating method from it is rejected.
Setters retain their explicit mutable-borrow contract.

Arguments have independent inferred passing modes. A method may consume a
replacement Box argument without consuming its receiver. Reusing the argument
after that transfer is rejected. Readonly fields and const roots remain
protected, including mutation through helpers. Named-record partial owner
moves remain unsupported.

## Call sequencing and storage limits

[Value-argument snapshots](cpp-owner-call-snapshots.md) allow a non-generic call on a stable named receiver to finish its concrete copy-value
arguments before the final borrow:

```ts
counter.Reset(counter.Read() + 1);
```

The same rule supports completed nested mutations and independent aggregate
snapshots. Calls outside that profile retain ordinary exclusive-use checks;
separating a receiver read into a temporary remains valid in either profile.
[Omitted defaults](cpp-owner-defaults.md) use private adapters that retain the
receiver contract. Setter assignments retain their separate completed-RHS
staging rule. [Fresh owner arguments](cpp-fresh-arguments.md) can be constructed
from receiver observations and then borrowed or transferred to a method.
[Closed generic methods](cpp-generic-owner-methods.md) apply the same sequencing
to concrete copyable type arguments while retaining exact resource parameter
types and ordinary constraints.
[Named owner arguments](cpp-named-owner-methods.md) retain their original storage
through the final invocation and share one alias check with the receiver.

Copyable-class ordinary methods continue to receive read-only value snapshots.
[Scope-local saved methods](cpp-bound-owner-methods.md) now retain one moved
owning receiver and support repeated checked calls. Escaping closures, shared
object identity, inheritance, nested owning records and native public-class ABI
retain their separate restrictions.

See the [example](../examples/owned-methods.kirsrc) and
[verification results](verification/owned-methods.md).
