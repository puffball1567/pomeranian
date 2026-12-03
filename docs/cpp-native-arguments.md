# Native temporary and selected call arguments

A native constructor or selected owner can be passed directly into a checked
call without a user-written temporary binding:

```ts
import cpp { Create, Read, Add } from "counter";
type Counter = CppObject<"native_counter.hpp", "native_fixture::Counter">;

function Updated(counter: Counter, amount: int64): int64 {
  Add(counter, amount);
  return Read(counter);
}
function result(): int64 {
  return Updated(Create(40), 2);
}
```

The [complete example](../examples/native-arguments.kirsrc) uses the explicit
counter test catalog and returns 42. `counter` is not a built-in module. Native
imports retain their existing contract and binding-catalog requirements.

## Materialized call lifetime

The compiler materializes each eligible native rvalue once, in call-operand
order. Its owned local stays alive while later arguments are evaluated and
through the receiving call. Readonly and mutable parameters borrow that local
by reference. A consuming parameter receives a move at the final invocation.

Selected existing owners still transfer their resources and update the caller's
moved-state join. Every possibly selected binding becomes unavailable until
reinitialised. A mutable borrow of the independent selected result is allowed;
a mutable borrow of an existing readonly binding remains rejected. Borrowed
inputs cannot be transferred through selection.

Nested native factories and native rvalues in lazy calls, scalar predicates,
local callbacks and loop calls use the same proof. Native inputs also compose
with checked Box/bounded factories. Scalar snapshots end their inner call's
native lifetime before later outer operands; native **owner arguments** remain
alive through the outer call. Checked bounded snapshots independently retain
their pre-callee slot-release convention.

Full-expression cleanup is the observable boundary before the next caller
statement. Consumed parameters may be destroyed on function exit or at their
calling full-expression boundary according to C++ rules. Factories returning
owned native results transfer that ownership out rather than destroying it.

## Signature and input proof

Native rvalues are direct owned-returning calls or matching native selections.
Type arguments must be closed and recursively copyable. Other factory resources
may be supported stable bindings, borrowed scalar Box fields or
[independent temporary owners](cpp-owner-temporaries.md). Reference/shared/task/
channel inputs retain separate lifetime restrictions. Copy values keep their existing independent operand proof.
The receiving call must have a concrete supported staging signature. Symbolic
stateful or otherwise unmaterialized generic calls reject even if a later caller
might instantiate them safely.

Ordinary ownership validation still checks aliases, constness, partial transfers,
caller moved state and references. Native fields, resource/lifetime generic
arguments, indirect ownership signatures, captures/containers and public owner
ABI retain their restrictions. Existing C++ and scalar C ABI wrappers may keep
native resources private.

## Implementation and cost

[Native rvalue eligibility](../kir/native_owner_arguments.go) and
[stable call admission](../kir/stable_owner_arguments.go) reuse existing source
lowering and ownership inference. [Operand staging](../kir/call_arguments_cpp.go)
retains owned locals and passes their references; final consume emission sees
the materialized local, ensuring a move rather than a deleted copy. Mutable
borrow validation distinguishes a fresh independent result from an existing
readonly binding.

No allocator, reference count or runtime ownership representation is added.
Native constructors, explicit consuming transfers and copied values retain
their ordinary costs. Ordered local materialization can require a move into a
consuming parameter where a direct native prvalue call could elide it. The
handwritten C++ comparison therefore uses equivalent ordered locals, not a
universal zero-cost claim. Native objects remain hosted; a fixed scalar pool
does not establish a total-heap, strict freestanding or WCET guarantee.

See the [verification report](verification/native-arguments.md) for Go models,
observable live phases, native C++ move/allocation baselines, separate clients
and memory-tool evidence.
