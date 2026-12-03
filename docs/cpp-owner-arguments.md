# Stable owner arguments with ordered value operands

Direct calls, including [closed generic instantiations](cpp-generic-owners.md), can pass an existing owner variable alongside stateful
value arguments. Readonly/mutable calls also support direct scalar Box fields
of an existing flat owning-record variable; see [field arguments](cpp-field-arguments.md). This supports concrete `Box`, flat owning records, imported
move-only C++ owners and `BoundedBox`. Parameters retain their inferred readonly
borrow, mutable borrow or consume modes.

```ts
import cpp { Create, Read } from "counter"
type Counter = CppObject<"native-controls.hpp", "native_control_example::Counter">

function Consume(counter: Counter, increment: int64): int64 {
  const taken = counter
  return Read(taken) + increment
}

function result(): int64 {
  let counter = Create(2)
  let other = Create(40)
  return Consume(counter, Read(other))
}
```

The [runnable source](../examples/owner-arguments.kirsrc) returns 42 using the
existing [counter catalog](../examples/native-controls.bindings.json) and
[C++ header](../examples/native-controls.hpp). See the native-control
[build instructions](cpp-native-controls.md#example-build), substituting the
owner-arguments source path.

## Evaluation and ownership

Ordered nested calls are evaluated before surrounding arithmetic, following the
existing call-operand convention. Logical and conditional expressions retain
their lazy boundaries. Independent copyable values are then snapshotted;
eligible owner variables are retained through C++ `auto&` aliases. Aliases
preserve constness and neither copy nor transfer ownership. A consuming
parameter receives the same final `std::move` as an ordinary call.

Consequently, staging adds no owner allocation, reference count, move or runtime
ownership bookkeeping. It can add local value snapshots; this is not a general
zero-overhead claim for arbitrary expressions. Native fixture tests compare
move counts directly: readonly/mutable borrowing adds no move, and staged
consumption has the same count as its ordinary-call counterpart.

Whole-expression alias rules remain enforced. Consuming or mutably borrowing
an owner while a sibling expression borrows that same owner is rejected. Const
mutation, conflicts with live references and caller use after consumption are
also rejected. Distinct owners can be used independently, as in the example.
Scalar observations of an existing Box variable can also participate in
stateful value sequencing without copying its owner.

Checked bounded reads compose at capacities zero, one and two. A consuming
callee releases its slot at the same lexical lifetime boundary as before;
argument aliases cannot retain a slot past that boundary. No new behavior for
allocation failure is introduced.

## Boundaries

Whole-owner arguments may be existing variables or [independent temporary
owners](cpp-owner-temporaries.md). Direct scalar Box fields of
existing records can provide readonly or mutable borrows; they cannot be
consumed separately. [Independent temporary/selected field bases](cpp-temporary-fields.md) can supply
field borrows. Generic callees with symbolic stateful owner arguments and indirect owner calls need separate
lifetime/signature support. Value operand trees may observe stable fields;
unproved lifetime-bearing expressions, shared/weak temporaries and task operands
remain excluded, except [checked bounded snapshots](cpp-bounded-snapshots.md)
from eligible temporary constructors/factories/selections. Existing scalar-only profiles keep their independent proofs
and limits.

Imported native bindings keep explicit trusted, nonthrowing/nonescaping
contracts and native trait/signature checks. This extension does not verify
arbitrary foreign contracts or expose native ownership through public ABI.
Callbacks can use local owners; outer-owner captures remain subject to their
existing restrictions.

The backend rules are separated into
[eligibility](../kir/stable_owner_arguments.go),
[operand staging](../kir/call_arguments_cpp.go) and
[foreign-effect validation](../kir/foreign_effects.go). Existing ownership flow
continues to check borrows, consumption and aliases. The source/native
[verification report](verification/owner-arguments.md) records finite Go
comparisons and memory-tool evidence.
