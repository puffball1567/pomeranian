# Borrowed receivers in synchronous array callbacks

Array algorithms can invoke a saved owning method or a local arrow capturing
that method. All invocations share its retained receiver:

```ts
const before = (new Counter(box(40))).Before;
const values: int64[2] = [1, 2];
const previous = values.map((value: int64): int64 => before(value));
return previous[0] + previous[1] + 1;
```

The [complete example](../examples/borrowed-array-callbacks.kirsrc) returns `42`.
The receiver and its payload are released automatically at their lexical scope.
The user constructs a Box value and supplies no manual release or lifetime
operation.

## Supported operations

Copy-value fixed arrays and `Array<T>` support `map`, `filter`, `flatMap`,
`reduce`, `reduceRight`, `every`, `some`, `findIndex`, `findLastIndex`,
`countIf`, `forEach`, `find`, `findLast`, `findOr`, `findLastOr`, `partition`,
`groupBy` and `distinctBy` with borrowed receiver environments. Borrowed
`toSorted(compare)` and `toSortedBy(key)` are also supported. The transport
covers twenty algorithm families.
Their existing result shapes and optional int64 callback
indices are preserved. Fixed `flatMap` composes checked mapping and flattening;
dynamic `flatMap` releases each independently owned result chunk per iteration.

A saved const method can be used directly as the callback. Local immutable
arrows may add independent value captures, wrap another borrowed local arrow,
or capture several retained methods. Nested synchronous algorithms reuse the
same checked environment. Saved generic method references accept closed
copy-value specializations. Ordinary reduction literals receive the callback's
accumulator context, including narrow integer types.

A stable class variable can also supply `values.map(counter.Method)` directly.
Its receiver identity is borrowed rather than copied or transferred. A mutable
method requires mutable receiver storage; a readonly method can borrow const
storage. For a temporary receiver, first save its bound method in a const
binding so the scope owns the retained storage. Generic direct member callbacks
infer closed type arguments from the array operands; required explicit prefixes,
defaults and constraints retain the ordinary callback rules. Saved references
retain the ordinary method-binding specialization rules. See
[borrowed method inference](cpp-borrowed-callback-inference.md).

## Evaluation and lifetime

The input becomes an independent value snapshot first. Environment values are
then evaluated, followed by an eager seed or fallback when present. Completed
transient borrows from these values do not overlap the subsequent invocation.
All retained receiver names are rechecked for liveness and compatible aliases
after staging. Receiver borrows last through synchronous iteration.

Traversal order, callback indices, early termination and empty-input behavior
match the existing algorithms. Even an empty search or fold evaluates its
explicit fallback or seed. No callback runs for empty input. Readonly aliases
may coexist; an exclusive receiver cannot alias another receiver in the same
environment. Mutations propagate through wrapper signatures, and enclosing
operations that retain conflicting borrows continue to reject.

KIR uses `borrowed-array-*` operations with a statically selected `target`,
closed `typeArguments` and operands without a callback pointer. Non-folding
operations store `[input, environment…]`; reductions and explicit-fallback
searches store `[input, seedOrFallback, environment…]`. Evaluation still stages
the environment before the seed/fallback. The target signature starts with
those environment parameters, then the visible element/accumulator/index
parameters. At least one environment slot is a stable owning-record NoConsume
borrow; every other slot and the result must be an independent copy value
(or the void forEach result). Existing KIR version 1 fields are reused; this
operation does not carry `snapshotArguments` or unrelated expression metadata.
The callback pointer operand is absent. The C++ emitter reuses the existing
algorithm loops and passes receiver references through small reference wrappers.
It does not add a receiver clone, reference count or heap closure allocation.
Independent input/result storage and explicit Box construction keep their normal
allocation costs. This is not an ownership-bearing public function-pointer ABI.

## Boundaries

Owner-bearing input elements/results, unresolved generic
storage, reference-bearing value slots and escaping or runtime-selected closure
environments remain outside this profile. Existing Box-array algorithms retain
their separate contracts. A receiver cannot be consumed or rebound through a
NoConsume parameter; modifying its supported fields follows ordinary checked
method rules. Invalid programs are rejected before native execution.

See [borrowed sorting](cpp-borrowed-sort.md),
[borrowed local captures](cpp-borrowed-owner-captures.md),
[argument snapshots](cpp-captured-call-snapshots.md) and the
[executed verification](verification/borrowed-array-callbacks.md).
