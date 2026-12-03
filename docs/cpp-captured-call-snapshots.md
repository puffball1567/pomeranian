# Argument snapshots for borrowed local callables

Calls through local arrows retaining owning method receivers can finish their
value arguments before borrowing the retained receivers for invocation:

```ts
const before = (new Counter(box(0))).Before;
const offset = 0;
const update = (value: int64): int64 => before(value) + offset;
return update(update(42));
```

With the `Counter.Before` definition in the [complete example](../examples/captured-call-snapshots.kirsrc),
this returns `42`. The inner call observes zero and writes 42. The outer call
then writes the inner result, observing 42. The receiver is borrowed at each
final invocation rather than held exclusively while computing the argument.

## Stable environments and evaluation

An environment can contain several retained receivers, with ordinary immutable
value captures before or between them. The compiler retains their storage
identity, evaluates independent value arguments in order, then checks all
final receiver and resource borrows/transfers together. Repeated aliases of
one receiver still share one slot; independent receivers keep separate slots.

The existing KIR `snapshotArguments` flag describes this checked call profile;
no public ownership-bearing function-pointer ABI is introduced. Every retained
receiver is a stable whole owning record with a NoConsume borrow contract.
Runtime storage stays in its original lexical scope. The source never needs
manual allocation, release or lifetime annotations.

Named resource arguments retain their identity until invocation. Independent
owner temporaries are materialized once. Stable owning fields retain their
root, and fields of fresh owning records keep that root alive through the
call. Member selection follows independent argument evaluation, using the
existing field snapshot policy. Source transfers still occur in order; a
receiver consumed while computing an argument fails the final liveness check.

Readonly roots, live views, incompatible final aliases, named-record partial
moves and borrowed-owner escape retain normal rejection. NoConsume prevents
the callee from consuming, returning or rebinding its borrowed receiver. Other
resource arguments keep their own inferred borrowed or consuming modes.

## Compositions and limits

Direct, parenthesized, immediate and optional invocation, immutable aliases,
nested wrappers, omitted defaults, concrete generic bindings, rest parameters
and spreads use this profile. Optional invocation discards the result at the
end of the statement; ordinary invocation retains independent returned owners.
Defaults are evaluated only when omitted, in the existing private adapters.
Rest packs evaluate independent copy-value elements in order, completing each
transient nonconsuming borrow before the next element.

Ordinary functions without a checked nonconsumption anchor retain their prior
alias rules. This does not add general mutable captures, escaping callables,
a public callable lifetime ABI. [Synchronous array callbacks](cpp-borrowed-array-callbacks.md)
use their own checked direct-target transport. Open generic,
reference-bearing and otherwise unsupported argument positions retain their
existing restrictions; use explicit intermediate values where required.

No receiver clone, reference count or heap closure environment is added.
Ordinary value snapshots, rest packs, explicit owner construction and returned
owners keep their allocation costs and automatic cleanup. Scalar-only nested
calls can reuse the initial receiver payload without per-call allocations.

See [borrowed owner captures](cpp-borrowed-owner-captures.md),
[owning receiver snapshots](cpp-owner-call-snapshots.md) and
[verification](verification/captured-call-snapshots.md).
