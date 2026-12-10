# Independent dynamic-array transformations and search

`Array<T>` values support the following operations for scalar, byte-string and
concrete structural record/fixed-array element types. Results remain independently owned values, not
borrowed views or JavaScript arrays.

[Nested Maps](cpp-nested-maps.md) also compose with owning arrays, generic
records and supported value algorithms, without shared backing storage.

[Owning Map values](cpp-map-values.md) may themselves contain arrays and
copyable records. Their snapshots preserve complete independent payloads.

Map snapshots [`mapKeys` and `mapValues`](cpp-source-overview.md#key-and-value-snapshots)
also produce ordinary independently owned arrays. All operations below compose
with their supported element types. Snapshot order remains unspecified unless
explicitly sorted. `table.pairs().unzip()` keeps keys and values aligned by
taking both arrays from one snapshot. [Array pairing](cpp-collection-methods.md#pairing-arrays)

Associated typed key/value arrays can be consumed by
[`mapFromArrays`](cpp-source-overview.md#bulk-construction-and-merging).
Length mismatch returns a checked failure with an empty Map; equal lengths
produce independent storage with last-duplicate-key replacement. Unrelated
`mapKeys`/`mapValues` snapshots must not be paired by index.

| Source form | Result and behavior |
| --- | --- |
| `values.length` | Read-only `int64` length, like `len(values)`. |
| `toReversed(values)` | Independent reversed copy. |
| `flag ? left : right` | Evaluate the boolean condition once and only the selected array branch; independent value result. |
| `toSorted(values)` | Independent ascending copy for concrete integers, booleans or byte strings. |
| `arrayPop(values)` | Checked extraction of the last element and an independent remainder. |
| `arrayShift(values)` | Checked extraction of the first element and an independent remainder. |
| `arrayRemoveAt(values, index)` | Checked extraction at a signed/unsigned fixed-width integer position. |
| `arrayInsertAt(values, index, item, ...)` | Checked insertion of one to 64 items at a position from zero through the length. |
| `arrayInsertAllAt(values, index, items)` | Checked insertion of a same-element fixed or owning array at a position from zero through the length. |
| `toSpliced(values, start, deleteCount, ...items)` | Independent deletion/insertion/replacement with clipped runtime positions; 0..64 individual inserted values. |
| `toFilled(values, value, start?, end?)` | Independent same-length result with the clipped range filled. |
| `toCopiedWithin(values, target, start, end?)` | Independent same-length result with a clipped range copied within it, including overlapping positions. |
| `slice(values[, start[, end]])` | Independent copy of a clipped half-open range. |
| `indexOf(values, needle[, start])` | First matching index, or `-1`. |
| `lastIndexOf(values, needle[, start])` | Last matching index at/before the inclusive start, or `-1`. |
| `includes(values, needle[, start])` | Whether a matching value exists at/after the start. |
| `concat(left, right, ...)` | Independent concatenation of 2..64 same-element fixed/dynamic arrays in any order; at least one owning operand gives an owning result. |
| `map(values, callback)` | Independent dynamic array of the callback's supported value-element result type. |
| `flatMap(values, callback)` | Concatenate independent fixed/dynamic array chunks in input order; supported result elements may differ from input elements. |
| `filter(values, predicate)` | Independent same-element array of all matches, preserving input order. |
| `reduce(values, callback, seed)` / `reduceRight(...)` | Fold left-to-right / right-to-left, with an explicit eager seed. |
| `every(values, predicate)` / `some(...)` | Short-circuit boolean results. |
| `findIndex(values, predicate)` / `findLastIndex(...)` | First matching index in forward / reverse traversal, or `-1`. |
| `find(values, predicate)` / `findLast(...)` | Checked `{ok: boolean, value: T}` for the first match in forward / reverse traversal. A miss has `ok: false` and a default value. |
| `findOr(values, predicate, fallback)` / `findLastOr(...)` | Matching element or exactly typed, eagerly evaluated fallback. |
| `countIf(values, predicate)` | Number of matches, without short-circuiting. |
| `forEach(values, callback)` | Ordered synchronous void calls; no escaping iterator. |
| `toSorted(values, comparator)` | Independent stable ordering by a signed-integer comparator; bounded merging, not native user-comparator sorting. |
| `toSortedBy(values, key)` | Independent stable ordering by cached integer/boolean/string keys; extract each key once in original order. |

```ts
function example():int64 {
  const original:Array<string> = ["first", "middle", "first"];
  const tail = slice(original, -2);
  const reversed = toReversed(tail);
  return original.length * 100 + reversed.length * 10
    + indexOf(reversed, "first") + lastIndexOf(original, "first");
}
```

All eight integer types, `boolean`, `float32`, `float64` and `string` are
supported. Generic wrappers over `Array<T>` compose when instantiated with
these valid element types. Explicit type arguments on the builtin names are
not accepted; ordinary source functions with those names retain normal lookup
precedence. Contextually typed dynamic literals can be used directly, such as
`function copy():Array<int64>{return slice([1,2,3]);}`.

[Mixed concatenation](cpp-mixed-concat.md) preserves nested value boundaries and
fixed-only result shapes, with recursive generic copy bounds and ordered
operand snapshots.

[Checked access](cpp-checked-array-access.md) also accepts fixed arrays with
the same `{ok, value}` style of result. Fixed writes retain their fixed shape;
fixed access with integer/boolean leaves can use the explicitly bounded
freestanding profile.

## Aggregate element values

```ts
type Item = { data: int64[2], text: string }
function sample(): Array<Item> {
  const original: Array<Item> = [
    { data: [4, 2], text: "first" },
    { data: [1, 3], text: "second" }
  ]
  const changed = arrayWrite(original, 0, { data: [9, 8], text: "changed" }).value
  return toSortedBy(changed, (item: Item): int64 => item.data[0])
}
```

Structural record fields and fixed-array elements may recursively contain the
twelve scalar/string families. `Array<string[2]>` and an array of records with
fixed-array fields own their complete payload, including every string. Reads,
copies, transforms and checked extraction return values, never aliases into a
vector. A failed read/extraction defaults each leaf recursively. A failed write
still returns an unchanged independent copy. Empty records and zero-length
fixed arrays are valid value elements.

`indexOf`/`lastIndexOf`/`includes` require recursively comparable element
fields, independently of storage/copy support. Generic searches need declared
comparability bounds. Floating
leaves use IEEE equality: a NaN does not equal itself, and positive/negative zero
compare equal. Copying and output observations still preserve floating payload
bits. This is not JavaScript object identity or `SameValueZero` semantics.
Default `toSorted` does not infer an aggregate order: supply an explicit
comparator or integer/boolean/string key. Typed callback algorithms retain
their existing argument/result restrictions; accepting an aggregate element
does not by itself add generic callback collection algorithms or new
reduce-accumulator shapes. [Generic value APIs](cpp-generic-callbacks.md) may
receive and return callbacks with constrained symbolic value slots.

[Nested owning arrays and capture-free function values](cpp-nested-owning-arrays.md),
[nested Maps](cpp-nested-maps.md) and [native enum leaves](cpp-enum-containers.md)
can also be stored under recursive copy proofs. Move-only owners,
references, capabilities and nominal class elements remain rejected, including
when hidden in zero-length fixed arrays. [Symbolic aggregate payloads](cpp-aggregate-generics.md) require a
recursive value proof against the enclosing constraints. Root `Array<T>`
generic wrappers retain their existing checked specialization rules. This is ordinary
hosted RAII value storage, not a new lifetime or sharing policy. Copies have
payload-dependent cost and strings may allocate; there is no constant-time
copy, bounded heap, recoverable allocation failure or public container ABI.

## Conditional values and default ordering

```ts
function choose<T>(flag:boolean, left:Array<T>, right:Array<T>):Array<T> {
  return flag ? left : right;
}
function ordered(flag:boolean):Array<string> {
  const left:Array<string> = ["z", "", "a"];
  const right:Array<string> = ["other"];
  return toSorted(choose(flag, left, right));
}
```

Conditional results work for all 12 supported element families, including
generic wrappers, nested conditionals and fixed/dynamic callback composition.
An expected `Array<T>` type supplies the context for empty or nonempty literal
branches. The condition finishes once before the chosen branch starts; the
other branch is not evaluated or allocated. The selected value is copied or
moved into independent result storage. Updating or sorting it does not change
either source array. Owner-bearing argument trees are still rejected, including
owner reads inside the condition; general conditional lifetime joins are not
implemented.

The generic example uses a private named function; generic module exports are
not enabled by conditional-array support.

This laziness belongs to the `?:` expression, not to ordinary function calls:
both array arguments passed to `choose(flag, makeLeft(), makeRight())` are still
evaluated before entering `choose`. Use `flag ? makeLeft() : makeRight()` when
the array-producing calls themselves must be conditional.

One-argument `toSorted` accepts the eight integer widths, `boolean` and
`string`. Ordering is ascending numeric value, `false` before `true`, or
lexicographic byte-string order, respectively, with no JavaScript string
coercion. Strings retain embedded NUL and UTF-8 bytes. Empty input is ordinary;
the input expression runs once and only the independent copy is sorted.
Floating-point arrays require an explicit comparator or an integer/boolean/string
key, so NaN order is not silently chosen. Default generic ordering is not inferred
from type constraints; use a concrete wrapper or an explicit typed callback. These hosted
operations do not publish vector storage or provide bounded/recoverable
allocation.

## Checked element extraction

```ts
function remaining():Array<string> {
  const original:Array<string> = ["first", "second", "third"];
  const {ok, value, rest} = arrayShift(original);
  // original still contains all three values; rest owns ["second", "third"].
  return arrayPop(rest).rest;
}
```

The three extraction operations return `{ok: boolean, value: T, rest: Array<T>}`.
Success copies the removed element and preserves all other elements in their
original order. Empty input, a negative signed index or an index at/past the end
returns `ok: false`, the ordinary zero/false/empty-string value and an unchanged
independent copy in `rest`. Check `ok` to distinguish absence from a valid zero,
false or empty string. Unlike relative `slice` positions, remove indices are
not clipped or counted backward. All eight concrete integer widths are accepted;
explicit numeric conversions retain their ordinary width/sign behavior before
the range check. No JavaScript coercion or bounds trap is introduced.

All 12 scalar/string element families compose, including raw floating values.
Input and index are evaluated once, left-to-right, even on failure; temporary
owner borrows end at their staged boundary, while consumes still update moved
state and enclosing alias conflicts remain rejected. Values and remainders are
independent owners, not references, iterators or boolean proxies. Discarding the
record releases both fields automatically. Private generic wrappers can project
the remainder; generic record-returning source APIs are not added by this change.

These names deliberately differ from JavaScript's mutating array methods.
For example, use `values = arrayPop(values).rest` to replace a variable with the
remaining value. The complete operation copies O(n) storage, even though native
end erasure itself is O(1); strings can allocate per copied element. Repeated
draining is not promised to be linear or allocation-free. There is no general
buffer-reuse optimization, bounded allocator, recoverable allocation failure or
public vector ABI here. A full result-record type supplies context for direct
literals, such as
`const item:{ok:boolean,value:int64,rest:Array<int64>} = arrayShift([]);`.
An uncontextualized fixed-array literal is not silently changed into `Array<T>`.
Explicit builtin type arguments are rejected; ordinary declared functions with
these names retain normal lookup precedence.

## Checked range removal

`arrayExtractRange(values, start, count)` returns the removed span in `value`
and the remaining array in `rest`. `arrayEraseRange(values, start, count)`
returns only the remainder in `value` and avoids building the removed span.
Both return `ok` and accept a zero count at any valid position, including the
end of the array. An invalid range keeps the original contents. See
[the checked range methods](cpp-checked-value-methods.md#array-methods).

## Checked range replacement

`arrayReplaceRange(values, start, count, items)` exchanges that span for a
fixed or owning segment and returns the edited array. Use `arrayExchangeRange`
to keep the removed span as well. Stable replacement segments are borrowed for
the operation. Same-length replacements leave the suffix in place, and direct
self-assignment can reuse the receiver's buffer when the remaining operands
cannot observe the old value.

[`chunks` and `windows`](cpp-checked-value-methods.md#chunking-and-sliding-windows)
build independently owned rows from either fixed or owning arrays. They accept
runtime widths and check nonpositive parameters before allocating the result.

## Runtime insertion, deletion and replacement

```ts
function revise():Array<string> {
  const source:Array<string> = ["first", "middle", "last"];
  const inserted = toSpliced(source, 1, 0, "new");
  const deleted = toSpliced(inserted, -2, 1);
  return toSpliced(deleted, 0, 1, "replacement", "extra");
}
```

Dynamic `toSpliced` requires the array, an `int64` start and an `int64` delete
count. Zero through 64 individual inserted values must exactly match the
element type. The notation `...items` in the table describes those repeated
arguments, not dynamic argument-spread support. All 12 supported scalar/string
families and private generic `Array<T>` wrappers compose. A result annotation
can provide context for a direct empty or nonempty array literal.

A negative start counts backward from the end, then clips to `[0,length]`;
positive starts at/past the end insert at the end. Negative delete counts remove
nothing, and positive counts are limited to the suffix after the clipped start.
`INT64_MIN/MAX`, empty arrays and oversized ranges are ordinary inputs, with no
signed endpoint overflow or bounds trap. Both positions are required; omitted
arguments, implicit numeric coercion and builtin type arguments are rejected.

The array, start, delete count and inserted values finish once in left-to-right
order, even when no elements are removed. Existing staged borrow/consume checks
apply. The result owns its storage, and input/result modifications cannot affect
one another. Strings preserve NUL and UTF-8 bytes, floating values retain their
bits, and boolean elements do not expose native proxy references. Discarded
results and temporaries clean up automatically.

This is an O(n + inserted-count) value operation, not a mutating JavaScript
`splice` or an exposed C++ iterator. The output reserves its checked final size
when representable; native growth retains its ordinary size checks. This does
not add recoverable allocation failure, a bounded allocator, general resource
elements or public vector ABI. Fixed-array `toSpliced` still uses compile-time
checked nonnegative ranges and a statically computed output extent; runtime
clipping here does not change that separate contract.

## Positions and equality

Positions are `int64`; explicitly convert other typed integer widths. Negative
positions count backward from the end. Slice defaults to start zero and end
length, clips either endpoint into `[0,length]`, and returns empty when the
normalized start is not before the end. `slice(values)` is a full independent
copy. Empty input and extreme `int64` endpoints are ordinary cases, not traps.

Forward search defaults to zero; a start before the beginning searches from
zero and a start at/past the end is missing. Reverse search defaults to the
last position, clips a positive start past the end to the last position, and
returns missing when a negative relative start precedes the beginning. No
implementation negates `INT64_MIN` or adds to an unbounded signed endpoint.

All three search helpers use ordinary element `==`. Consequently either signed
zero matches the other, but a floating NaN does not match any value, including
itself. `includes` deliberately does **not** adopt JavaScript SameValueZero NaN
matching. Strings compare complete byte sequences, including embedded NUL;
Unicode character interpretation is not introduced.

The slice semantics above apply to dynamic arrays. Existing fixed-array slice
uses compile-time checked extents and string slice retains its existing byte
range contract; they are not silently changed into clipped dynamic slices.
Direct dynamic indexing/writes and assignment to `.length` remain diagnostics.
Use checked `arrayRead`/`arrayWrite` for element access and copy-producing writes.
Record fields genuinely named `length` retain ordinary record behavior.

## Snapshot iteration and concatenation

Concrete scalar/string arrays support value and indexed iteration:

```ts
function exampleLoop():int64 {
  let values:Array<string> = ["first", "second"];
  let total = 0;
  for (let [index, value] of values.entries()) {
    values = append(values, "later");
    index += 1;
    value = value + "!";
    total += index + len(value);
  }
  return total + values.length;
}
```

`for (const value of values)` and `.entries()` each evaluate the input once,
copy an independently owned snapshot, then visit its original elements in
order. Appending, replacing or clearing the original array does not extend or
change that loop. Empty input executes no body. `let` element/index bindings
are independent values, not references to storage or the internal cursor;
`const` binding updates are rejected. Indexed positions are `int64`. Nested
loops, labeled/unlabeled break/continue and early return retain ordinary scope
and automatic cleanup. `.entries()` is a loop form, not a first-class iterator.

An internal range-access marker lowers to the existing checked `dynamic-read`
operation followed by its value projection, behind a snapshot-length guard.
This does not enable direct dynamic indexing or introduce an unchecked native
read. Eligible reads borrow the snapshot rather than copying its whole buffer
per element; each returned string/element still has value semantics. The initial
snapshot is an O(n) copy and may allocate. This is not a zero-copy native view.

Generic loops accept value parameters constrained by `comparable`, `integer`,
`signedInteger` or `unsignedInteger`. The constraint supplies the missing proof
that a loop-carried parameter cannot be a move-only owner, shared handle, task
or lifetime-bearing reference. This applies recursively to supported array and
record storage, not just the loop's visible element binding. For example:

```ts
function copy<T extends comparable>(values: Array<T>): Array<T> {
  let result: Array<T> = [];
  for (const value of values) {
    result = append(result, value);
  }
  return result;
}
```

All 12 supported dynamic element families satisfy this constraint. Owning byte
strings, fixed arrays of strings and comparable string records use typed value
equality, not JavaScript coercion or storage identity. `.entries()`, nested and
labeled jumps, early returns, constraint-preserving generic forwarding, and
integer accumulators in `while`/`for` compose with this rule. An unconstrained
`T` still fails ownership validation; this is not general owner-loop analysis.
An owning argument may be used to create the snapshot before loop entry;
ownership-bearing operations inside the loop retain existing restrictions.

`concat` uses the existing `dynamic-concat` KIR operation. Operands must have
identical array element types; a fixed-array variable is not silently converted.
An expected `Array<T>` type, or a preceding dynamic operand, gives literals
dynamic context: `concat(values, [], [item])` and
`const copy:Array<int64> = concat([], [1,2]);` are supported. An uncontextualized
empty first operand still requires a type annotation. Generic concat wrappers
also compose with constrained value loops. Ordinary user
function lookup takes precedence over this builtin, and builtin type arguments
are rejected. All operands finish once, left-to-right, before concatenation;
transient owner borrows end per copied operand, while moved/const/live-reference
and enclosing alias checks remain active. Discarded concatenation results also
clean up automatically.

Unused element/index bindings are legal. Generated C++ locals carry the same
`[[maybe_unused]]` intent as generated parameters, preserving initialization,
side effects and scope-end RAII cleanup. Native checks still compile with
`-Wall -Wextra -Werror`; warning flags are not disabled for this case.

## Typed callback algorithms

```ts
function decorate(values: Array<string>): Array<string> {
  const suffix = "!";
  return map(values, (value: string, index: int64): string =>
    formatInteger(index) + ":" + value + suffix);
}

function totalBytes(values: Array<string>): int64 {
  return reduce(values,
    (sum: int64, value: string): int64 => sum + len(value), 0);
}

function firstNonempty(values: Array<string>): string {
  const selected = filter(values, (value: string): boolean => len(value) > 0);
  return findOr(selected, (value: string): boolean => true, "missing");
}
```

The input must already have an `Array<T>` type. A bare fixed-array literal
continues to select the existing fixed-array algorithms, not a dynamic array
based on a desired result type. All 12 supported dynamic element families work
with concrete typed callbacks. [Generic collection APIs](cpp-generic-collections.md) use constrained named
callbacks, typed folds and explicit non-null fallbacks. Source generic
closures remain separate work.
`map` can change between these element families. Reduce accumulators may be
supported concrete copyable scalar/string, array or record values; callbacks
must return exactly the accumulator type. Owned resources and lifetime-bearing
references do not become loop-carried accumulator types through this API.

Callbacks take `(element[, index: int64])`, or
`(accumulator, element[, index: int64])` for reduce. Indices always refer to the
original input positions, including reverse traversal. `forEach` requires a
void result and predicates require boolean results. Named functions and inline
arrows support the existing immutable nonescaping capture environment, including
saved capturing arrows and nested synchronous algorithms. Capture copies are
private to the invocation; no source callback environment escapes.

Each operation first owns an independent input snapshot, evaluates its callback
and capture environment, and then evaluates any reduce seed or value-search
fallback exactly once. Seeds and fallbacks are eager even on empty input or
when a match is found. Callbacks run at most once per visited
element: `every` stops at the first false result, `some` at the first true result,
and both index and value searches at the first match in their traversal direction.
Filtering visits every element and preserves the order of matches. Empty input
yields an empty map/filter, the reduce seed, `true` for every, `false` for
some, `-1` for index searches, zero matches, and no forEach calls. Checked value
search returns `{ok: false, value: default}`; fallback search returns its eager
fallback. A valid zero, `false` or empty string is distinguished from absence
by `ok`. The matched value is a copy, not a reference into the input. A boolean
element is materialized as an ordinary value, never an escaping vector proxy.

The missing checked value is zero for numeric types, `false` for boolean and
an empty string for string. A fallback literal is checked in the array element
type's context: `7` can initialize an `int8` fallback, but `128` is rejected.
Already typed fallback expressions must match the element type exactly; this
does not introduce implicit numeric conversion or JavaScript coercion.

Dynamic-array-valued conditional results (`flag ? leftArray : rightArray`)
compose with these algorithms under the independent-value rules above. Scalar
conditional slice bounds and conditional callback references remain separate
uses; each callback branch still needs a non-null proof.

Dynamic algorithms require the callback to be structurally non-null. Direct
function references and lowered arrows satisfy this rule; so do conditional
branches that are both non-null, and coalescing with a proven non-null fallback.

[Immutable saved callbacks](cpp-callback-proofs.md) also retain evidence from
checked initializers through aliases and supported value captures. Their actual
saved pointer is used, with no replay of initialization effects.

An unknown callback parameter can use an explicit fallback:

```ts
function identity(value: int64): int64 { return value; }
function copy(values: Array<int64>, callback: (value: int64) => int64): Array<int64> {
  return map(values, callback ?? identity);
}
```

An unproven callback variable, null callback, nullable branch or nullable-only
fallback is a compile-time diagnostic, even for an empty dynamic array. The
compiler does not insert an algorithm-specific null trap or silently skip
elements. This does not change the existing fixed-array nullable-callback
contract. Ordinary callback-body validation still applies; this non-null proof
is not a proof of termination or of every possible operation in the body.

Snapshot and result storage use automatic RAII cleanup. Mapping reserves an
output buffer sized for the input; strings and value parameters may still copy
or allocate. Filtering grows its output only when a value matches; it does not
reserve the entire input length for a possibly empty result. Aggregate
accumulator calls can copy their values on each step.
These are value APIs, not zero-copy native iterator/range adapters. Runtime/unbounded
flattening, recoverable allocation failure and bounded/freestanding
allocators remain separate work. [Nested owning elements](cpp-nested-owning-arrays.md)
use separate recursive copy/storage proofs.

`filter` also accepts [fixed-array input](cpp-fixed-filter.md), returning an
owning `Array<T>`; a runtime-dependent match count is not a fixed result extent.
[`partition` and `groupBy`](cpp-collection-methods.md#grouping-values) also
accept both input shapes. They classify every element once and grow only
populated output groups.
`find` and its three value-search variants
continue to support their existing fixed-array forms as well. Any of these
calls may be used as a statement: the callback still runs with the documented
ordering, and unused arrays, checked records, strings and eager fallbacks are
destroyed automatically at the end of the full expression.

## Mapping to variable-length output

```ts
function nonemptyTwice(values: Array<string>): Array<string> {
  const suffix = "!";
  return flatMap(values, (value: string): Array<string> => {
    if (len(value) == 0) { return []; }
    return [value, value + suffix];
  });
}

function duplicate(values: Array<int64>): Array<int64> {
  return flatMap(values, (value: int64): int64[2] => [value, value]);
}
```

The input must already be a dynamic `Array<T>`. Its callback returns either a
fixed array of 0..4096 supported scalar/string values or a dynamic `Array<U>`
with the same supported element profile. `U` may differ from `T`. Callbacks take
`(element[, index: int64])`; indices are original input positions, not output
positions. Concrete aliases, immutable captures, saved capturing arrows,
non-null conditional function references, proven coalescing fallbacks and nested
synchronous calls retain their existing contracts.

After input snapshot and callback/environment evaluation, each input element is
visited once in forward order. Its returned chunk is appended in chunk order,
then destroyed before invoking the next callback. An empty chunk adds no output
but still executes its callback, including side effects. Empty input invokes no
callback but still evaluates the callback/environment. No result capacity is
reserved merely for potential empty chunks. Boolean input elements are ordinary
materialized values, and boolean chunks copy their contents without exporting
vector proxies. Results may be discarded with normal automatic cleanup.

This expands exactly one callback chunk. Ordinary `map` can also produce
[nested owning arrays](cpp-nested-owning-arrays.md) under separate storage
proofs. [Explicit flat depths](cpp-dynamic-flat.md) also flatten owning and
mixed array shapes.
The frontend does not build an intermediate nested array for dynamic `flatMap`.
Existing fixed-array `flatMap` retains its fixed map/flatten lowering. Runtime/unbounded
flattening, resource/reference elements, escaping callbacks,
generic source closures, bounded allocators and public vector ABI remain
separate work. Captures/input/chunks may copy and allocate. The result grows as
values are appended, under the existing hosted `noexcept` allocation-failure
policy; this does not make allocation exhaustion recoverable or impose a heap,
work or stack bound.

## Stable dynamic-array sorting

```ts
function ordered(values: Array<int64>): Array<int64> {
  return toSorted(values, (left: int64, right: int64): int8 =>
    left < right ? -1 : (left > right ? 1 : 0));
}

function bySize(values: Array<string>): Array<string> {
  return toSortedBy(values, (value: string): int64 => len(value));
}
```

Both forms accept the 12 concrete dynamic element families and return the same
array type without modifying input. Comparators take two elements and return
`int8`, `int16`, `int32` or `int64`; only the result's sign matters. They do not
receive indices. Avoid subtracting full-width operands merely to compare them:
the comparison form above does not depend on subtraction overflow.

`toSortedBy` accepts all eight integer key widths, boolean, byte strings or
[scoped native enums](cpp-enum-ordering.md).
The key callback takes `(element[, index: int64])`. Every key is extracted
exactly once in original input order, even for a singleton; indices refer to
the original positions. Only cached keys participate in comparisons. Equal
keys retain input order. String keys compare complete byte sequences, including
NUL and non-ASCII bytes. Floating elements are supported, but floating keys are
not: use an explicit comparator or an integer bit key with the desired policy.
There is no implicit NaN total order imposed on user comparators.

The input snapshot is constructed before callback/environment evaluation.
Immutable captures and structurally proven non-null callbacks use the same
rules as other dynamic algorithms, including on empty input. A comparator is
not invoked for zero or one element; the key callback is invoked once for one
element. Results may be discarded without manual release calls.

Sorting uses bottom-up merging of bounded index runs. Comparisons consume an
index on either outcome, so contradictory or stateful comparators do not
violate a C++ standard sorting algorithm's strict-weak-order precondition.
Such comparators still have no meaningful sorted-order guarantee; traversal is
deterministic and returns a permutation, with left selection for results
`<= 0`. The comparison schedule merges adjacent runs of width 1, 2, 4, etc.,
in increasing base order. Run endpoints use remaining-size bounds, and width
doubling stops before overflow. This bounds the sorting machinery's comparison
count, not the time or safety of arbitrary callback bodies.

Two index buffers, the input snapshot and the result use automatic RAII storage;
key sorting also owns a cached key buffer. String elements/keys and by-value
callback arguments may copy and allocate. This is not zero-copy, bounded-heap,
recoverable-allocation-failure or WCET support. The default one-argument
`toSorted(values)` form instead uses native sorting of a private value copy for
the totally ordered concrete integer/boolean/string and native enum families
described above. Generic callback
signatures, custom allocators and public native vector transport remain
pending. Existing fixed-array sorting forms are unchanged.

## Ownership and implementation

The transformation/search frontend lowers six operations to `dynamic-reversed`, `dynamic-sorted`,
`dynamic-slice`, `dynamic-index-of`, `dynamic-last-index-of` and
`dynamic-includes` KIR. Property
length reuses `dynamic-len`. Validation checks arity, exact element/result types,
position width and unrelated metadata before code generation.
Extraction has its own checker/emitter files and lowers to `dynamic-pop`,
`dynamic-shift` and `dynamic-remove`. Its exact structural result fields are
resolved by name, not by source declaration order.

Operands finish exactly once, left-to-right, before the operation runs. The
emitter retains a read-only receiver reference only when later operands are
structurally read-only; otherwise it snapshots the input before those effects.
No vector reference, iterator or `vector<bool>` proxy escapes as a source value.
Reversal uses proxy-aware native iterator operations; slices and modified copies
own their storage. Nested scalar-returning owner borrows can end per staged
operand, while moved-state, const and live-reference checks remain active.
Call results may be discarded; an unused copied array still evaluates its
operands and automatically destroys its temporary storage at statement end.

A concrete-valued conditional may inspect these generic values, for example
`includes(values, needle) ? 1 : 0` in an `Array<T>` wrapper. Parameter declarations
are checked in the enclosing function, and generic call validation still rejects
unmodeled owner specializations. Concrete string-specialized generic calls also
work as conditions, including `equal<string>(left, right) ? 1 : 0` when `equal`
has a checked `comparable` constraint. String type arguments follow the same
value-staging policy as string expressions. `Array<T>`-valued conditionals use
the copyable container rules above, but bare `T` conditional results and general
ownership joins remain unsupported, as do resource-bearing generic
specializations. Grouped
conditional arms such as `flag ? (value) : ((value + 1))` are distinguished from
typed arrow parameters before parsing an arrow return type.

Temporary/input/result cleanup is automatic C++ RAII. Reversal/slice allocate
copied storage; search itself does not allocate, although argument snapshots
and ordinary by-value source calls can copy. This is not a no-allocation or
constant-time guarantee. Recoverable allocation failure, bounded/freestanding
storage, shared views, general element types, additional callback algorithms and public
vector ABI transport remain separate work. Native C++/C ABI scalar wrappers may
use these arrays privately; the public headers must not expose vector storage.

Verification includes 12 typed element families, complete returned array
contents, ordinary/missing searches, generic wrappers, copy independence,
contextual literals, relative modules and separate library/client compilation.
The independent Go reference makes explicit copies and checks signed bounds
before addition; it does not reproduce the C++ unsigned-magnitude algorithm.
Seeded random rows and explicit boundary/IEEE/string cases cover empty arrays,
extreme positions, booleans, NaNs and signed zero. Tool execution and limitations
are recorded in [the verification log](koichiro-compiler-verification.md).

[Arrays of Box owners](cpp-owned-arrays.md) additionally provide a move-only
path with checked payload access and owner-preserving transforms.
