# Deferred calls during class initialization

Constructor initialization branches accept ordinary lexical `defer` calls:

```ts
import cpp { Record, Trace } from "trace";

function Finish(value: uint64): void {
  Record(value);
}

class Reading {
  value: uint64;

  constructor(input: uint64) {
    if (input > uint64(0)) {
      defer Finish(input);
      this.value = input;
    } else {
      defer Finish(2);
      this.value = 0;
    }
  }
}

function result(): int64 {
  const reading = new Reading(4);
  return int64(reading.value + Trace()) + 34;
}
```

The [public example](../examples/constructor-defer/main.kirsrc) includes its
reviewed scalar trace header and import catalog. The deferred call runs when
its branch scope ends, before the completed object reaches the caller. The
example returns `42`.

## Evaluation and lifetime

Explicit arguments are evaluated once, left to right, at registration. The
existing deferred-call profile retains independent value snapshots, including
owning strings and accepted copyable aggregates. Later source mutations cannot
change the retained argument. An omitted default is evaluated when the cleanup
function is entered; pass an explicit argument to snapshot that expression at
registration.

Reached registrations execute in reverse order when their lexical scope ends.
A constructor-body guard stays alive until constructor-body exit; guards inside
an initialization branch, nested block or loop iteration run at that scope's
exit. `continue`, `break` and accepted completing constructor returns preserve
this order. Explicit braces delimit switch-case guards; cleanup runs before
fallthrough reaches the next case. Case-local deferred calls without braces
remain rejected by the existing switch profile.

A deferred argument may read a fresh local Box into an independent scalar and
then let ordinary code consume the Box. The guard owns the scalar snapshot,
not a borrow of the former Box. Owner/reference/capability captures, indirect
cleanup calls, nonvoid cleanup and throwing cleanup remain outside this profile.
A cleanup function may handle its own source error without letting it escape.

## Initialization and boundaries

Registration does not initialize a field. An argument may read an already
initialized field; reading a whole object or invoking an instance method still
requires completion of the object. Required fresh field sets must agree across
continuing branches, and loops cannot first-initialize required fields. TDZ,
readonly and consumed-owner rules continue to apply at argument evaluation.

Private constructor helpers keep their existing immutable snapshot and
NoConsume capture constraints. Fresh local owners retain ordinary inference.
The change does not introduce general mutable/escaping captures or constructor
error propagation.

Classes remain entry-module declarations. Cleanup functions can be imported
from ordinary source modules. Existing public scalar C++ and selected C ABI
wrappers can expose the resulting work; literal source-class ABI is unchanged.

## Implementation and cost

`class_initialization_leaves.cpp` and `class_initialization_effects.cpp` classify
deferred calls as ordinary effects in initialization leaves and local control. Ordinary field-dependency,
completion, call-effect and ownership checking still validates those leaves.
The existing `defer` KIR operation and C++ inline scope guards implement cleanup;
no new transport schema or runtime registration list is added.

Scalar guards require no separate heap allocation or reference counter.
Copying strings or aggregate snapshots and executing user cleanup still have
their ordinary costs. This hosted profile does not claim a freestanding or
whole-program bounded-time guarantee.

See [executed verification](verification/constructor-defer.md).

[Switch effects](cpp-constructor-switch-effects.md) can retain case/loop guards
inside the same initialization helpers without expanding effect-only cases.

[Constructor try/catch effects](cpp-constructor-catch.md) retain deferred cleanup
on handled source-error unwinding and loop exits from protected scopes.
