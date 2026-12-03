# Local arrows borrowing retained method receivers

A scope-local arrow can capture an owning bound method, its immutable aliases
or another local arrow with the same borrowed environment:

```ts
const before = (new Counter(box(0))).Before;
const update = (value: int64): int64 => before(value);
const nested = (value: int64): int64 => update(value);
nested?.(42);
return update(0);
```

With the `Counter.Before` definition in the [complete example](../examples/borrowed-owner-captures.kirsrc),
this returns `42`. Calling either wrapper updates the single receiver retained
by `before`. Creating a wrapper does not move, clone or destroy that receiver.
Calling the original method binding between wrapper calls observes the same
state.

## Ownership and storage

The compiler flattens each nonescaping environment into private function
parameters. Retained owning receivers carry KIR's `noConsume` contract, so
readonly or mutable borrowing is inferred from the body, including calls
through further wrappers. Duplicate aliases of one receiver share one
environment slot. Independent receivers keep independent slots.

The receiver remains owned by the original method binding's lexical scope.
Wrappers and their aliases retain its resolved storage identity, including
across nested scopes and later name shadowing. Every invocation reuses that
storage without cloning the retained receiver; there is no reference count or
heap closure object. Rest packs, ordinary value snapshots, explicit Box
creation and independent returned owners retain their allocation costs and
automatic destruction.

The KIR validator rejects transfer, storage, return or rebinding of a borrowed
receiver. Concrete visible resource parameters still infer their own read,
mutable or consuming mode. A consumed argument cannot be reused. A wrapper may
return an independent owned result, which ordinary invocation retains and
optional invocation discards at the end of the call statement.

Independent value operands of binary expressions and fixed-array construction
finish in source order when they contain nonconsuming owner calls. This allows
two completed calls on the same receiver in one such expression. Binary
operands use private value snapshots; fixed arrays retain ordered braced
initialization. These snapshots cannot contain references or ownership
capabilities. Transfers still reject later reuse, and an enclosing ordinary
call that holds a conflicting borrow remains invalid. Short-circuit operators
retain their existing lazy evaluation.

[Argument snapshots for borrowed callables](cpp-captured-call-snapshots.md)
allow nested calls to finish their independent value arguments before the
final receiver borrows, including multiple receivers and shifted capture slots.
Copy-value rest-pack construction now completes transient borrows per element.

## Compositions and limits

Direct and parenthesized invocation, immutable callable aliases, immediate
arrows, nested wrappers, omitted defaults, concrete generic method bindings,
rest parameters and spreads use the existing argument checker. Value-only
callable annotations describe the visible parameters; they do not turn the
private environment into a function-pointer ABI. Optional invocation executes
the known non-null target and discards its result.

Ordinary immutable value captures can accompany retained receiver slots. The
existing 64-slot limit applies after deduplication. General mutable-variable
captures and directly capturing an owning object remain outside this profile;
capture its supported method identity instead.

These callable identities cannot escape their lexical scope: returning them,
storing them in arrays/records, selecting a dynamic target or passing them as
ordinary callback arguments is rejected. [Synchronous copy-value array
algorithms](cpp-borrowed-array-callbacks.md) have a dedicated checked borrowed
environment transport. General public
ownership-bearing callable ABI and escaping closure lifetime management are
separate work.

See [bound owning methods](cpp-bound-owner-methods.md),
[optional invocation](cpp-optional-owner-methods.md) and the
[verification report](verification/borrowed-owner-captures.md).
