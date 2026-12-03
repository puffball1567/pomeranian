# Native C++ owner selection

Conditional expressions can produce a move-only C++ object directly:

```ts
import cpp { Create, Read } from "counter";
type Counter = CppObject<"native_counter.hpp", "native_fixture::Counter">;

function Choose(flag: boolean, left: Counter, right: Counter): Counter {
  return flag ? left : right;
}
function result(): int64 {
  let left = Create(20);
  let right = Create(42);
  const selected = Choose(false, left, right);
  return Read(selected);
}
```

The [complete example](../examples/native-selection.kirsrc) uses the explicit
counter test binding catalog and returns 42. `counter` is not a built-in module;
native imports keep their existing contract and catalog requirements.

## Transfer and lifetime rules

A branch may be a whole native variable, a constructor/direct factory call, or
another eligible selection. Only the reached branch runs. Selecting a variable
transfers its resource once, including when both alternatives name that same
variable. Every potentially transferred input becomes unavailable statically
until reinitialised. Borrowed parameters cannot be transferred; ordinary const
rules still prohibit mutation, while a whole const owner can be transferred.

Direct selection and a selecting function have different resource boundaries:

```ts
const selected = flag ? left : right;
// The unselected caller binding remains alive until ordinary scope exit.
```

`Choose(flag, left, right)` infers consuming parameters for both inputs. Both
resources enter the function; its unreturned parameter is destroyed by the end
of the selecting call's full-expression, before the next caller statement. This is ordinary parameter ownership, not a special conditional
release policy. Callers cannot reuse either transferred input.

Nested selections, selected factories that borrow or consume stable inputs,
closed generic factory calls with concrete native types, return statements,
local callback owners and replacement of an independent destination compose.
Replacing an existing owner destroys its previous resource exactly once.
Self-dependent replacement such as `a = flag ? a : other` remains rejected.
No user move or release operation is required.

## Calls and boundaries

[Native rvalue arguments](cpp-native-arguments.md) now materialize selected or
constructed native objects through checked direct calls. Existing variables
still use references; the selected result has its own call lifetime. Partial native field moves,
resource/lifetime-bearing generic arguments, outer-owner captures, native
containers and public ownership ABI retain their restrictions. Supported C++ and
scalar C ABI wrappers may keep native ownership private.

Checked bounded snapshots can independently observe stable selected objects.
Their existing release convention frees temporary bounded slots before later
operands and callees. Native objects themselves remain hosted resources;
combining selection with a fixed scalar pool does not bound their total heap or
establish a strict freestanding/WCET profile.

## Implementation and cost

[Eligibility](../kir/owner_selection.go) includes native object result types and
uses native call inputs with stable bindings or proven independent rvalues.
[Consumption inference](../kir/ownership.go),
[branch joins](../kir/lazy_ownership.go) and
[typed C++ branches](../kir/conditional_expression.go) provide the existing
moves and runtime lifetimes. A selected variable uses `std::move` only at its
transfer point. No allocator, reference count, join flag or new owner
representation is added. Native constructors and copied value hints retain
their ordinary costs.

The [verification report](verification/native-selection.md) includes handwritten
Go models, exact native resource counts, a direct handwritten C++ move/allocation
baseline, separate clients, rejections and memory-tool evidence.
