# Temporary owners in checked calls

Direct calls can receive independent Box, BoundedBox, flat owning-record and
native C++ values without an explicit local binding:

```ts
function Increment(p: Box<int64>, amount: int64): int64 {
  boxWrite(p, boxRead(p) + amount);
  return boxRead(p);
}
function result(): int64 {
  return Increment(box(40), boxRead(box(2)));
}
```

Constructors, eligible owning factories, nested calls and conditional selection
of whole owners share the same argument-lifetime policy. The ordinary type
checker and ownership inference determine whether each parameter borrows,
mutates or consumes its argument. No manual release is required.

## Lifetime and evaluation

An owner argument is materialized once in an ordered local before later
operands. It remains alive through subsequent operand evaluation and the call.
Readonly and mutable parameters use references; a consuming parameter receives
a move of the local at the final invocation. This also permits mutable borrows
of independent temporaries, which cannot bind directly to a C++ mutable lvalue
reference without materialization.

A scalar observation, such as `boxRead(box(2))`, instead materializes the scalar
result. Its temporary owner is destroyed before the next staged operand.
Checked bounded observations retain the same rule for `{ok, value}` and boolean
snapshots. Observing a scalar field of a temporary owning record retains the
whole record through the observation, then destroys it before later operands.

This distinction is observable with a bounded pool: an owner argument occupies
its slot through the receiving call, whereas a temporary used only for a copied
snapshot releases its slot before the next operand or callee allocates. Capacity
zero and exhaustion continue to return the existing checked failure result.

A selected existing whole owner transfers into an independent destination.
Every possibly selected source remains unavailable until reinitialized. An
independent selected result may be mutated even when the original binding was
readonly; directly mutating a readonly binding remains an error. Borrowed
sources and sources observed by live references cannot be transferred.

Cleanup is complete at the caller's full-expression boundary. C++ can destroy
consumed parameters at function exit or at that boundary; returned ownership
survives in its result. No assumption about earlier parameter destruction is
required.

## Supported composition and limits

Supported concrete calls can mix native, Box, bounded and owning-record inputs,
closed recursively copyable generic values, independent scalar observations,
local callbacks and loop calls. Owning factories can receive supported whole
owner inputs or [supported borrowed scalar Box fields](cpp-temporary-fields.md). Alias conflicts, caller
use after consumption, const mutation and live-reference conflicts retain their
ordinary diagnostics.

[Independent temporary field extraction](cpp-field-extraction.md) is supported;
named-record partial field consumption remains excluded. [Field borrows from independent record
temporaries](cpp-temporary-fields.md) retain the whole record through the call;
other unproved field-base lifetimes remain excluded. Independent scalar field
observations keep their separate snapshot lifetime. Symbolic stateful generic calls, resource
or lifetime type arguments, indirect ownership signatures, escaping references,
shared/task/channel factory inputs and public owner ABI retain their existing
restrictions. Native imports retain their explicit binding contracts.

## Implementation and cost

The [independent owner proof](../kir/owner_call_temporaries.go),
[call admission](../kir/stable_owner_arguments.go) and
[operand staging](../kir/call_arguments_cpp.go) reuse the existing runtime
representations and ownership validation. Locals and references add no new
allocator, reference count or memory-management API. Constructing a Box still
has its normal allocation cost; bounded owners use the configured slots.

Ordered materialization can prevent a move elision that a direct C++ prvalue
call could use. The allocation probe compares equivalent handwritten C++
ordered locals rather than claiming universal zero overhead. Hosted Box or
native usage does not establish strict freestanding, total-heap or WCET bounds.

See the [verification report](verification/owner-temporaries.md) for finite
behavioral, allocation and memory-tool evidence.
