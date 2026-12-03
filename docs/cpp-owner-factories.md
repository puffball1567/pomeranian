# Owner-taking bounded snapshot factories

An ordered call can observe a bounded owner returned by a direct factory that
borrows, mutates or consumes an existing resource. Closed generic factories use
the same rule:

```ts
function Pass<T>(owner: BoundedBox<int64>, hint: T): BoundedBox<int64> {
  return owner
}
function Observe(owner: Box<int64>, value: int64): int64 {
  return boxRead(owner) + value
}
function result(): int64 {
  let owner = box(40)
  let token = tryBox(2)
  return Observe(owner, boxReadChecked(Pass<int64>(token, 0)).value)
}
```

The [complete example](../examples/owner-factories.kirsrc) returns 42 with
`-box-slots 1`, or 40 with capacity zero. Exhaustion is a checked result.

## Accepted factory arguments

Resource arguments are existing Box variables, supported flat owning records,
bounded variables, native C++ object variables, or direct Box fields borrowed
from a stable owning record. [Native-backed factories](cpp-native-factories.md)
also compose with selected Box and owning-record results.
Their inferred readonly/mutable/consume modes remain authoritative. Consuming
an individual owning field is rejected; transferring the entire record is
supported. Copy-value arguments use the existing stable operand proof.

Generic arguments must be closed and recursively copyable, using the same
[concrete generic proof](cpp-generic-owners.md). This does not specialize a type
parameter into ownership. Symbolic stateful calls inside a generic body still
need a separate proof, even when a caller later instantiates that body.

`boxHas` copies a boolean and `boxReadChecked` copies `{ok, value}`. A factory's
temporary returned owner ends with the staged full expression. Its slot is
released before later operands and before the outer callee. Existing variables
passed to a borrowing factory keep their slots; consuming factories move them.
The ordinary ownership checker retains constness, live-reference, moved-state
and whole-expression alias checks. Reading an outer borrowed owner is allowed;
mutating or consuming that same owner from a sibling remains rejected.

## Capacity-sensitive behavior

A factory that clones a borrowed token needs an additional slot while the input
remains alive. A replacement factory with an owning local also retains that
local during return-value allocation. These can fail at capacity one and succeed
at capacity two. In contrast, a forwarding factory returns the existing token;
observing the result releases it before a later allocation. Conditional
selection evaluates only the selected branch, while an unselected existing
binding retains its runtime lifetime. Static joins reject later uses of a
possibly transferred binding.

## Boundaries and cost

[Independent temporary and selected resources](cpp-owner-temporaries.md) may
feed supported concrete factories. [Temporary field borrows](cpp-temporary-fields.md)
retain an independent whole-record base. Named-record partial field moves,
reference, shared, task or channel factory parameters, resource/symbolic generic
arguments and indirect owner signatures remain outside it. Native **outer**
calls and nested bounded factories can use stable native variables with checked
inferred ownership modes. [Native rvalues](cpp-native-arguments.md) may also feed checked direct factories
with a concrete staged signature. Foreign contracts
retain their explicit trust boundary.

The change extends [eligibility](../kir/stable_bounded_snapshots.go). Existing
operand staging, inferred ownership flow and native C++ calls supply execution.
There is no new allocator, reference count or runtime ownership representation.
Scalar staging does not allocate on the heap; copied collection/string values
retain ordinary costs. Hosted Box/record/native owners remain hosted, so bounded
snapshots do not establish a total-heap limit, freestanding profile or WCET.

See the [verification report](verification/owner-factories.md) for finite Go
comparisons, rejection cases, allocation observations and memory-tool results.
