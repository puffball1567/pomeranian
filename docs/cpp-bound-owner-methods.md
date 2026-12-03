# Scope-local methods with owned receiver state

A method of a class with Box/owning-array fields can be retained in a `const`
binding and invoked repeatedly. Binding it transfers the whole receiver into
one private local owner. Each invocation borrows that retained owner using the
method's checked NoConsume contract.

```ts
class Counter {
  owner: Box<int64>;
  Update(value: int64): int64 {
    boxWrite(this.owner, value);
    return boxRead(this.owner);
  }
}
function result(): int64 {
  const counter = new Counter(box(0));
  const update = counter.Update;
  const alias = update;
  alias(20);
  return update(42);
}
```

This returns `42`. `update` and `alias` address the same retained state. The
source `counter` has transferred its owner and cannot be used again. No owner
clone, reference count, runtime closure object or heap control block is added.
The captured receiver is released automatically at its declaring scope's end.

## Receiver storage

A factory or constructor runs once when the method is bound. Its returned owner
moves into the private receiver binding. A named source also transfers its
whole owner once, including when the source was `const`: readonly prevents
mutation through that source binding, not transfer into a new owner. Normal
methods cannot consume, return or rebind their NoConsume receiver.

A `let` source may be initialized with another owner after the transfer; that
new value does not change the captured receiver. Immutable aliases and nested
lexical blocks retain the original checked target and storage. An owning
source cannot be bound again after its transfer. Aliases of the existing bound
method are the supported way to reuse that method's captured state.

## Calls and parameters

The frontend restores a direct call with the retained receiver before normal
KIR validation. No ownership-bearing function-pointer type is introduced.
Readonly methods borrow the receiver; mutation selects a mutable borrow.
Concrete Box/owning-array/record/bounded/native parameters keep their inferred
borrow, mutable-borrow or consume mode. A consumed argument cannot be reused.
Independently returned owners can outlive the callback's receiver scope.

Existing omitted defaults, closed generic copy-value specialization, rest
arguments and spreads compose with the retained binding. Stable named field
borrows and fields selected from independent temporary roots keep their
existing evaluation and transfer checks. Owning-array receiver classes follow
the same storage rules. Parenthesized local invocation is supported.

Use inferred `const` bindings for methods with owning visible parameter/result
types. Existing ordinary function annotations retain their type-encoding
restrictions; value-only method annotations can select an overload
or specialization. Type arguments belong on the method reference when binding;
aliases retain that specialization.

## Current boundary

These are scope-local method identities. Returning them, putting them into
arrays/records, passing them as higher-order function arguments or dynamically
selecting a target is not enabled. [Nonescaping local arrows](cpp-borrowed-owner-captures.md)
can capture these identities through checked borrowed receiver parameters.
[Optional invocation](cpp-optional-owner-methods.md) now follows the same
checked direct-call contracts and discards its result. Copyable-class method references
retain their existing readonly copied-receiver behavior.

Binding an owning method does not create shared object identity or multiple
owners of the same receiver. Live views, borrowed/NoConsume roots and
post-transfer accesses retain ordinary ownership checks. A separate ownership
and lifetime contract is still required for escaping closures or a public
ownership-bearing callable ABI.

See the [CLI example](../examples/bound-owner-methods.kirsrc),
[owning instance methods](cpp-owned-methods.md) and
[verification report](verification/bound-owner-methods.md).
