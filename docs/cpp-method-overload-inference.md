# Generic method overloads in array callbacks

Synchronous array algorithms can select a direct class or extension method
from a group containing generic overloads:

```ts
class Mapper {
  owner: Box<int64>;
  Copy<T extends integer>(value: T): T {
    boxWrite(this.owner, boxRead(this.owner) + 1);
    return value;
  }
  Copy<T extends floating>(value: T): T {
    boxWrite(this.owner, boxRead(this.owner) + 1);
    return value;
  }
}
let mapper = new Mapper(box(0));
const values: [2]int64 = [20, 22];
const copied = values.map(mapper.Copy);
```

The integer constraint admits exactly one candidate. Its `T = int64`
specialization receives the original borrowed receiver. The
[executable example](../examples/method-overload-inference.kirsrc) returns `42`.
Copy-value receivers instead retain their ordinary independent receiver snapshot.

## Selection

Every candidate is checked against receiver, element, optional int64 index and
reduction-seed evidence. Generic deduction is followed by exact specialized
parameter matching: `[2]T` cannot match `Array<T>`, nor can a concrete int8
parameter match an int64 operand. Explicit prefixes, dependent defaults and
constraints retain the [single-target inference rules](cpp-borrowed-callback-inference.md).
Explicit type arguments exclude candidates that cannot accept them.

A reduction's seed is checked once. Candidates supply context only when all
viable candidates agree on a known accumulator type. Otherwise the seed is
typed independently and its resulting type narrows the candidate set. An
implicit accumulator default alone does not force the seed's type. Candidate
testing never executes or speculatively lowers caller expressions.

Selection requires exactly one candidate. Result type, declaration order,
generic/non-generic preference and C++ implicit-conversion ranking do not break
a tie. Both `(value: T)` and `(value: U, index: int64)` may match an array
callback, so their group is ambiguous even if one would return a more useful
result. A unique candidate still undergoes the algorithm's ordinary callback
result and ownership checks.

All twenty borrowed array families participate. Owner-bearing
elements/results, general callable ABI and runtime overload dispatch are not
added. Resource lifetime, completed operand evaluations, final receiver-alias
checks, bounded comparator sorting and cached key evaluation retain their
existing contracts. No receiver clone, heap closure, reference count or KIR
schema field is introduced.

This profile handles immediate synchronous array callback positions. Ordinary
member calls, saved overloaded method values, generic free-function overload
declarations and generic static overload groups retain their separate
restrictions. General rest/variadic callback selection and symbolic owning
caller specializations remain separate work.

See [executed verification](verification/method-overload-inference.md).
