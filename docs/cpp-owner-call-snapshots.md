# Value arguments on owning instance calls

Direct ordinary methods on owning classes can read or update the same receiver
while computing their concrete value arguments:

```ts
class Counter {
  owner: Box<int64>
  Read(): int64 { return boxRead(this.owner); }
  Put(next: int64): void { boxWrite(this.owner, next); }
}

function result(): int64 {
  let counter = new Counter(box(41));
  counter.Put(counter.Read() + 1);
  return counter.Read();
}
```

The example returns `42`. The compiler binds the stable receiver, finishes each
value argument from left to right, and then calls the method with the receiver's
inferred borrow capability. A transient read in an argument therefore ends
before the method mutates that receiver. A nested mutating call can likewise
finish before the final call begins.

## Complete value snapshots

Each complete argument is evaluated once before the next argument, including
plain field reads and independent copies of strings, fixed arrays, records and
function values. A later argument cannot change an earlier snapshot:

```ts
counter.Combine(counter.state, counter.ChangeState());
```

Here the first argument retains the value observed before `ChangeState` runs.
Logical and conditional expressions retain their normal lazy evaluation inside
the selected argument. Arguments are not hoisted out of surrounding branches,
loops or short-circuit expressions.

Copied owning values use ordinary value storage and automatic cleanup. The
completed locals are moved into the callee to avoid an additional owning copy.
Scalar snapshots need no heap allocation. Copying an owning string/container
can still have its normal copy cost. This rule adds no reference counter or
manual allocation/deallocation API.

The equivalent Go reference uses explicit temporary values for complete
left-to-right snapshots. Go's own ordering between plain value loads and nested
calls should not be assumed to supply that stronger source-language contract.

## Checked KIR contract

The frontend emits `snapshotArguments: true` for a non-generic ordinary instance call with a stable named owning-class receiver
and concrete copied values or [fresh owning expressions](cpp-fresh-arguments.md)
as the remaining arguments. The KIR callee must retain its
receiver through `noConsume` and a read-only or mutable borrow. KIR validates
the call shape rather than trusting an arbitrary flag.

[Retained temporary receivers](cpp-temporary-receivers.md) extend this contract
to complete fresh owning receivers. Those receivers are materialized once
before explicit arguments, including zero-argument and all-default calls.
[Closed generic instantiations](cpp-generic-owner-methods.md) also participate;
symbolic stateful calls and resource type-argument specialization retain their
separate restrictions.

For a named receiver, ownership flow evaluates the independent argument trees and then checks the
receiver again before the final borrow. An argument that consumes the receiver
is rejected; mutation through const roots or getters remains rejected. Ordinary
alias checks still apply inside a value argument and to any enclosing expression
without its own sequencing proof. For example, two simultaneous owner
parameters are not made compatible by this profile.

Whole [named owner arguments](cpp-named-owner-methods.md) now share the final
invocation's alias check and retain their original storage. Reference/shared/task/channel arguments, generic
signatures and indirect/saved
method calls retain their existing separate rules. A copied observation such as
`refRead(otherView).value` is a value argument; the view's lifetime is still checked.
An active view into the receiver continues to prevent its mutable borrow.
[Default adapters](cpp-owner-defaults.md) inherit the receiver contract when
trailing arguments are omitted. Explicit values complete before the omitted
values are evaluated in declaration order. Partial owner-field moves
and escaping borrowed references remain unsupported.

The implementation is split between the frontend's owning-call classifier,
KIR shape/ownership validation and a dedicated C++ snapshot-call emitter. The
unmarked KIR call profile retains its previous alias and argument-order rules.
No fixture names, observed input values or test-only emission rules participate
in admission.

See [owning receiver methods](cpp-owned-methods.md), the
[runnable example](../examples/owner-call-snapshots.kirsrc), and
[verification results](verification/owner-call-snapshots.md).
