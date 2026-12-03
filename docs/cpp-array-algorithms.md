# Fixed-array callback algorithms

For equality-based search without callbacks, see
[fixed-array value search](cpp-array-value-search.md).
For ascending scalar/string copies, see [fixed-array sorting](cpp-array-sort.md).

Twenty callback forms operate on fixed-array value snapshots:

| Call | Callback | Result |
| --- | --- | --- |
| `map(array, callback)` | `(element) => output` | Same-length array of outputs |
| `filter(array, predicate)` | `(element) => boolean` | Owning `Array<T>` of all matches, in input order |
| `partition(array, predicate)` | `(element) => boolean` | Owning `accepted` and `rejected` arrays in input order |
| `groupBy(array, keyFor)` | `(element) => Map key` | Owning Map of arrays, in input order within each key |
| `distinctBy(array, keyFor)` | `(element) => Map key` | Owning array of the first element for each key |
| `flatMap(array, callback)` | `(element) => [M]output` | M outputs per input, flattened by one level |
| `reduce(array, callback, initial)` | `(accumulator, element) => accumulator` | Final accumulator |
| `reduceRight(array, callback, initial)` | `(accumulator, element) => accumulator` | Final accumulator after descending traversal |
| `every(array, predicate)` | `(element) => boolean` | False on the first false result; otherwise true |
| `some(array, predicate)` | `(element) => boolean` | True on the first true result; otherwise false |
| `findIndex(array, predicate)` | `(element) => boolean` | First matching index as int64, or -1 |
| `findLastIndex(array, predicate)` | `(element) => boolean` | Last matching index as int64, or -1 |
| `find(array, predicate)` | `(element) => boolean` | First matching value as `{ok: boolean, value: element}` |
| `findLast(array, predicate)` | `(element) => boolean` | Last matching value as `{ok: boolean, value: element}` |
| `findOr(array, predicate, fallback)` | `(element) => boolean` | First matching value, or the exactly typed fallback |
| `findLastOr(array, predicate, fallback)` | `(element) => boolean` | Last matching value, or the exactly typed fallback |
| `countIf(array, predicate)` | `(element) => boolean` | Number of matches as int64 |
| `forEach(array, callback)` | `(element) => void` | No result; visits each element in ascending order |
| `toSortedBy(array, key)` | `(element) => integer/boolean/string` | Stable, same-shaped array sorted by cached keys |
| `toSorted(array, compare)` | `(left, right) => signed integer` | Stable, same-shaped array sorted by bounded pairwise comparisons |

```ts
function result(): int64 {
  const doubled = map([1, 2, 3], (v: int64): int64 => v * 2);
  return reduce(doubled, (sum: int64, v: int64): int64 => sum + v, 0);
}
```

Except for the pairwise `toSorted` comparator, each callback may additionally
accept a final `index: int64` parameter. It is
the original zero-based input index, including during descending traversal:

```ts
const weighted = map([10, 20, 30], (v: int64, index: int64): int64 => v * index);
const folded = reduceRight(weighted,
  (sum: int64, v: int64, index: int64): int64 => sum + v + index, 0);
```

The index parameter is optional in the callback signature, not a defaulted
parameter. Other index types and extra callback parameters are rejected.

The input, callback and (for either reduction) initial accumulator expressions run once in
that order. They are evaluated before iteration. Callbacks receive value copies
in ascending index order, except findLastIndex, findLast, findLastOr and reduceRight, which visit
descending indices. Pairwise sorting instead follows the deterministic
[merge comparison schedule](cpp-array-comparator-sort.md). FindLastIndex stops at the first match encountered.
FindIndex also stops at its first match; countIf always visits every element.
Reduce is a left fold; reduceRight traverses right to left but keeps the
accumulator as the first callback argument. Both require an initial accumulator.
Predicate short-circuiting skips later callback invocations, not
construction of the input array or evaluation of the callback expression.

Empty arrays produce an empty mapped array, the initial reduction accumulator,
`true` for every, `false` for some, -1 for both index searches and 0 for countIf.
No callback invocation occurs on empty input. Fixed-input `filter` follows
the [owning selection contract](cpp-fixed-filter.md): a non-null predicate or
explicit fallback is required even when the input is empty. For the other
fixed callback algorithms, a typed null callback only traps when an invocation is needed;
it is not called on an empty array. Initializer/argument errors still occur for
empty input. Callback values are checked before invocation.

`forEach` accepts a void callback, optionally with the final index parameter:

```ts
forEach([10, 11, 12], (value: int64, index: int64): void => {
  assert(value == index + 10);
});
```

It runs every callback unless execution traps or terminates. Empty input does
nothing after evaluating both arguments. Its void result cannot be assigned,
passed as an argument or used as an operand. Elements are passed by value;
this is not an in-place mutation API.

Callbacks must have the exact concrete signature shown above. Map results and
reduce accumulators may use existing scalar, fixed-array, record and function
value types. Void map results are rejected. Expected accumulator type supplies
context to either reduction's initial literal. Callback parameters are explicitly
typed; an index is passed only when declared. Existing source storage/rank limits apply to
the mapped result. Capture-free named functions and local arrows are supported.
The synchronous array callbacks, including `partition`, `groupBy` and `distinctBy`, accept
arrows capturing initialized outer `const` values. Use the arrow inline or
through its original scope-bound `const` binding:

```ts
const offset = 10;
const add = (value: int64): int64 => value + offset;
const values = map([1, 2], add); // [11, 12]
forEach(values, (value: int64): void => assert(value > offset));
```

Captures may be scalars, strings, records, fixed arrays, capture-free function
pointers or already initialized scope-bound callables. Bound callable
environments are flattened into immutable value parameters of a private
function; references to the same saved variable share a parameter. Each
algorithm invocation snapshots its environment once before iteration; each
callback invocation receives value arguments. The environment cannot escape
the synchronous operation. A later shadowing declaration cannot redirect a
bound callable's captured names. Mutable or uninitialized captures, capture
writes and storing/returning captured callables remain rejected. Scope-bound
`const` aliases and nested callable composition retain the same nonescaping
rules, with at most 64 unique captured value parameters per lifted function.
General callback parameters do not acquire
closure support. Ordinary functions/local callables shadow builtin names.

KIR appends explicit environment arguments after the ordinary two arguments
(three for reductions and fallback searches). Their types must match a prefix of the callback's
parameter types; the remaining parameters obey the element/accumulator/index
rules above. Evaluation order is input, function pointer, environment values,
then reduction seed or search fallback. Environment evaluation occurs even for empty input.
Defaults are not omitted by algorithms: all element/accumulator/index arguments
in the declared signature are supplied explicitly.

KIR validates operation-specific callback/result contracts. C++ emission uses
the composition of map and [fixed-array flattening](cpp-array-flat.md) for flatMap;
other algorithms use their operation-specific lowering. Emission uses
fixed-array snapshots, native function pointers and ordered loops. The effect
analysis treats these callback invocations conservatively as potentially
stateful, including through callers, so sibling expressions preserve sequencing.
No extra dynamic container, parallel iteration or user-managed release is introduced.
Copying string elements or captures can allocate under the hosted string memory policy.
Large value copies and callback dispatch costs remain optimization concerns.
The retained Go emitter rejects these operations. Handwritten Go loops serve as
independent result oracles. These operations do not establish target WCET or
whole-language memory safety.

## Checked value searches and explicit fallbacks

```ts
const match = find([10, 20, 30], (value: int64): boolean => value > 15);
if (match.ok) {
  assert(match.value == 20);
}
const last = findLastOr([10, 20, 30],
  (value: int64): boolean => value < 30, 0); // 20
```

`find` and `findLast` use the same `ok`/`value` structural result convention as
checked integer parsing, not JavaScript `undefined`. Missing results contain
`ok: false` and a deterministic zero value: zero integers, false booleans,
empty strings, null function pointers, and recursively initialized arrays and
records. A present zero, false, empty string or null element still has `ok: true`.
The ordinary function-call null guard remains necessary if a selected callback
element is invoked. The record result obeys the normal aggregate storage cap,
including its extra boolean field.

Both fallback forms require three arguments. The fallback must have exactly
the element type; literal contextual typing includes narrow integers and
structural aggregates. There is no implicit coercion or lazily invoked default.
Evaluation is the array snapshot, predicate pointer and captured environment,
then fallback, all once and before any predicate invocation. The fallback is
therefore evaluated even when a match exists or the array is empty.

Forward searches stop at the first ascending match. Reverse searches stop at
the first descending match, keeping the original index when the predicate
declares it. Null predicates on empty inputs are not invoked; on nonempty
inputs they fail before invocation. Predicates must return boolean. Scalars,
owning strings, nested fixed arrays, records and function-pointer elements use
independent value results, never borrowed element addresses. Source and result
mutation cannot invalidate each other. These APIs are synchronous, hosted
callback operations; compile-time callback execution and the current
callback-free freestanding profile do not accept them.
