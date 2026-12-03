# Native-backed owner factories

A direct source factory can use a stable C++ object to construct a language
owner. Box, supported flat owning-record and BoundedBox results can be selected
lazily; checked bounded results can also be observed inside mixed owner calls:

```ts
import cpp { Create, Read } from "counter";
type Counter = CppObject<"native_counter.hpp", "native_fixture::Counter">;

function FromNative(counter: Counter): BoundedBox<int64> {
  return tryBox(Read(counter));
}
function Observe(counter: Counter, value: int64): int64 {
  return Read(counter) + value;
}
function result(): int64 {
  let counter = Create(21);
  return Observe(counter, boxReadChecked(FromNative(counter)).value);
}
```

The [complete example](../examples/native-factories.kirsrc) uses the native
counter test binding. With that explicit binding catalog it returns 42 at
`-box-slots 1`, or 21 at capacity zero. Native imports retain their existing
explicit contract and binding-catalog requirements.

## Ownership and selection

The factory parameter retains its inferred read borrow, mutable borrow or
consume mode. Native scalar calls also compose directly with ternary
conditions/branches and short-circuit boolean expressions. A read borrow can
share an outer read borrow of that same object; mutation or consumption cannot
coexist with a conflicting sibling borrow.
Constness and use-after-consume checks remain active.

The returned owner is selected; [native object results](cpp-native-selection.md)
can also be selected with the same whole-owner transfer rules. For example,
`flag ? ReadBox(left) : TakeBox(right)` calls one factory and transfers its Box
result. The selected factory's native parameter modes determine consumption;
static joins reject later use of an object possibly consumed in either branch.
An unselected native object retains its ordinary runtime lifetime. Returning a
record with Box fields does not embed or expose the native object itself.

`boxHas` copies a bool and `boxReadChecked` copies `{ok, value}`. Observing a
temporary bounded result releases its slot at the staged full-expression
boundary, before later arguments and before the outer callee. Native arguments
are not copied to stage this observation. A consuming factory releases its
native parameter no later than the end of its containing staged full-expression. Mutation occurs
even if the following bounded allocation fails.

Closed recursively copyable type arguments compose with concrete native
parameters under the [generic ownership proof](cpp-generic-owners.md). This does
not introduce lifetime-bearing type arguments or generic native owner layouts.
Local callbacks can create and use their own native objects; outer owner
captures retain their existing restrictions.

## Boundaries and cost

Native factory arguments may be existing variables or
[proven native rvalues](cpp-native-arguments.md), including constructors, nested
owned factories and selections. Native field projections and broader
reference/communication lifetimes retain their restrictions. Symbolic stateful generic calls,
resource type arguments, indirect owner signatures and public owner ABI retain
their restrictions. Supported C++ and scalar C ABI wrappers may keep these
objects private.

This extends [owner branch eligibility](../kir/owner_selection.go) and
[bounded snapshot eligibility](../kir/stable_bounded_snapshots.go). Existing
source lowering, native calls, operand staging and ownership joins provide
execution. There is no new allocator, reference count, runtime owner type or
manual release operation. Factory bodies and hosted native resources retain
their ordinary costs; a bounded scalar result does not bound the total heap or
establish a strict freestanding/WCET profile.

See the [verification report](verification/native-factories.md) for finite Go
models, native resource and move counters, separate clients and memory tools.
