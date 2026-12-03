# Default arguments on owning instance methods

Owning methods can use omitted trailing arguments without consuming their
receiver. Explicit concrete value arguments are completed before the method's
default values are evaluated:

```ts
class Counter {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Update(value: int64, step: int64 = 1): void {
    boxWrite(this.owner, value + step);
  }
}
function result(): int64 {
  let counter = new Counter(box(41));
  counter.Update(counter.Read());
  return counter.Read();
}
```

This returns `42`. The read completes first, `step` receives its omitted value,
and then `Update` mutates the existing owner. No manual memory annotation or
allocation/deallocation is needed.

## Evaluation and ownership

Explicit concrete value arguments use the existing left-to-right
[snapshot contract](cpp-owner-call-snapshots.md). Omitted values are then
computed in declaration order, with the receiver and earlier parameters in
scope. A supplied argument suppresses its default expression completely.
Defaults run on each reached call, not at declaration time.

A default may read the receiver, call another checked method or derive a fresh
Box from an observed value. New owners use ordinary automatic destruction;
a consumed replacement releases the former owner through existing field
replacement rules. An earlier explicit string/array/callable snapshot remains
independent when a later default mutates its source field.

The compiler's private default adapters inherit `noConsume` for the same
owning receiver type and target. This association uses compiler function
identities, not name-prefix matching. KIR's existing inference selects read-only
or mutable borrowing across the complete adapter body. Encoding, validation and
C++ emission use the existing contracts; no additional unchecked path is added.

Read-only default methods can run on const roots or from getters. A default
that mutates the receiver makes its adapter mutable even if the final method
body only reads. Const-root mutation and getter-to-mutator calls therefore
reject. Receiver consumption, reuse after transfer and active reference
conflicts remain checked. No owner graph or implicit reference count changes.

Adapters use ordinary by-value parameter semantics. Scalar forwarding needs no
per-call heap storage; owning strings, containers or callables can still incur
copy costs at the adapter/method boundary. This profile does not claim general
copy elimination for those values.

Free functions and static methods do not gain a receiver contract merely
because their first parameter happens to be an owning class. Their default
adapters retain normal inferred borrow/consume modes.

## Scope

This extends ordinary non-generic direct instance calls on named owning
receivers. Generic, rest, indirect/saved method and unstable-receiver calls keep
their separate admission and sequencing rules. [Fresh explicit owners](cpp-fresh-arguments.md) are materialized independently
and retain their inferred parameter modes. Bare named owners and explicit
reference/shared/task/channel arguments do not become copy-value snapshots. Fresh owners in
omitted defaults are ordinary checked local owners. Public native-class ABI,
shared object identity and named-record partial moves remain separate work.

See the [example](../examples/owner-defaults.kirsrc),
[owning methods](cpp-owned-methods.md), and
[verification results](verification/owner-defaults.md).
