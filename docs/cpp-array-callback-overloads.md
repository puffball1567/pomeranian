# Array callback overloads and static references

Array algorithms can select a named, ordinary source overload from their typed
operands. Both fixed arrays and owning `Array<T>` use the same rules. A selected
function becomes an ordinary concrete function reference before KIR emission;
there is no runtime overload dispatcher.

```typescript
function duplicate(value: int64): int64[2] { return [value, value]; }
function duplicate(value: string): string[2] { return [value, value]; }
function sum(total: int64, value: int64): int64 { return total + value; }
function sum(total: string, value: string): string { return total + value; }

class Helpers {
  marker: int64;
  static identity<T>(value: T): T { return value; }
}

const values: Array<int64> = [7, 14];
const copies = map(values, Helpers.identity);
const total = reduce(flatMap(copies, duplicate), sum, 0); // 42
```

The [executable example](../examples/array-callback-overloads.kirsrc) returns 42.
Named, default and namespace source imports retain the original overload group;
source star reexports do not clone candidates. Supported static references
retain ordinary class-qualifier shadow checks. Static generic functions reuse
[generic callback deduction](cpp-array-callback-inference.md), including required
explicit prefixes and the established explicit/default selection policy.

## Selection rules

The input element supplies exact parameter evidence. Indexed callbacks receive
`int64` evidence, comparators receive two elements, and reductions also use the
checked initial accumulator type. Only fixed, ordinary non-generic overload
candidates participate. Generic overload groups and rest function values retain
their existing restrictions.

When all remaining reduction candidates agree on the accumulator type, that
type provides literal/empty-array context to the seed. Otherwise the seed is
checked independently once, then candidates are filtered by its exact type.
For example, a typed `uint8(7)` seed can distinguish uint8 and uint64 accumulator
candidates. An untyped `7` keeps ordinary int64 typing when those candidates
disagree; it does not guess the smallest fitting width.

A callback accepting just an element and another accepting an element plus an
index are both callable by an indexed array API. If both match, the use is
ambiguous. Neither arity, declaration order nor the algorithm's desired result
breaks the tie. A complete function annotation can select one explicitly:

```typescript
function keep(value: int64): int64 { return value; }
function keep(value: int64, index: int64): int64 { return value + index; }

const exact: (value: int64) => int64 = keep;
const copies = map(values, exact);
```

The selected callback's result still has to satisfy the algorithm: predicates
return boolean, forEach returns void, reductions preserve the accumulator type
and sorting/flatMap retain their normal key/result restrictions. Result types
do not rank overload candidates. No implicit numeric conversions are added.

## Evaluation and ownership

Checking the seed before final target selection does not move its runtime
position or duplicate its evaluation. Input, callback expression, seed and
capture snapshots retain source order. An indexed callback with a defaulted
index receives the algorithm's actual index; its default expression is not
executed. A static getter producing a nullable function remains a normal getter
call, evaluated once, and dynamic algorithms still require non-null evidence
or an explicit fallback. It is not treated as a named static function.

Ordinary copy-value and ownership checks remain in force for arrays, owning
strings, structural records and callback fields. Source overload publication
is separate from public native C++/C ABI wrappers. This feature adds no public
template ABI, manual memory operation, allocation mode or KIR schema change.

See [verification evidence](verification/array-callback-overloads.md) for the
independent Go comparison, source-order traces and memory checks.

[Immediate instance/extension method callbacks](cpp-array-method-callbacks.md)
add a checked receiver snapshot and reuse exact selection for the remaining
callback operands.
