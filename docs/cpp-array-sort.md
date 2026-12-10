# Fixed-array value sorting

`toSorted(array)` returns an independently owned, ascending copy of a fixed
array. The source retains its original values and order.

```ts
const values = [10, 2, -3, 2];
const ascending = toSorted(values); // [-3, 2, 2, 10]
const descending = toReversed(ascending); // [10, 2, 2, -3]
const bytes: uint8[3] = toSorted([255, 0, 10]);
```

Supported elements are fixed-width integers, booleans and owning byte strings.
Integers use their signed or unsigned numeric order; they are not converted to
text. Booleans put `false` before `true`. Strings use the same unsigned-byte
lexicographic ordering as the language's string comparison operators, including
embedded NUL bytes and bytes above 127. There is no locale or Unicode collation.

The result preserves the exact element type and length. Expected types provide
context for narrow literals and empty arrays, for example
`const empty: int64[0] = toSorted([]);`. Zero-length and singleton inputs are
valid. Duplicates are retained. Existing source limits, including the maximum
of 4,096 elements, apply.

The source expression is evaluated exactly once, including when the result is
discarded. An error constructing the input is not hidden by sorting or by
discarding its result. Results follow normal value-copy and `const` rules.
Named functions and local callable bindings can shadow this builtin.

KIR represents this operation as `array-sorted` with one argument and matching
bounded source/result array types. It rejects aggregate and callback elements,
extra arguments and unrelated metadata. The C++ emitter makes one source value
snapshot, then invokes `std::sort` with the element's native less-than operation.
No extra dynamic container is created. Copying owning strings can allocate;
their lifetime follows the hosted string policy. Sorting performs O(N log N)
comparisons, whose individual cost depends on the element type and, for strings,
their lengths. This does not establish stack bounds or target WCET.

User comparators, key functions, record/nested-array sorting and stable sorting
are not supported by the single-argument operation. For those value types and
stable key ordering, use `toSortedBy` below. For pairwise comparisons, use the
[two-argument `toSorted` overload](cpp-array-comparator-sort.md). No unchecked comparator
can violate the C++ algorithm's strict-weak-order requirement. The retained Go
emitter rejects the operation; handwritten Go sorting supplies the independent
behavioral oracle for C++ output.

## Stable sorting by a computed key

`toSortedBy(array, key)` supports any existing concrete fixed-array element
type, including records, nested arrays and function pointers. The callback
returns an integer, boolean or string key. It can optionally accept the original
`int64` index and capture initialized `const` values under the synchronous
[array callback rules](cpp-array-algorithms.md).

```ts
type Row = { score: int64, id: int64 };
const offset = 10;
const rows: Row[3] = [
  { score: 2, id: 0 }, { score: 1, id: 1 }, { score: 2, id: 2 }
];
const sorted = toSortedBy(rows, (row: Row): int64 => row.score + offset);
// IDs are [1, 0, 2]: equal keys retain their original relative order.
```

Input, callback and captured values are evaluated once, in that order. The
callback then runs exactly once per element in ascending original-index order,
unless execution traps or terminates. All keys are computed before sorting;
they are not recomputed by the native comparison algorithm. Key ordering follows
the numeric/boolean/unsigned-byte rules above. Equal keys are ordered by original
index, so stability does not depend on the native sort being stable.

The source remains unchanged and the result has the same type and length.
Empty arrays evaluate arguments but do not invoke the callback; a typed null
callback therefore only traps on nonempty input. Key errors are not skipped
when the result is discarded. [Borrowed retained method environments](cpp-borrowed-sort.md) are supported;
general mutable-variable/escaping captures, custom comparators,
aggregate keys, locale ordering and in-place sorting are not added.

KIR uses `array-toSortedBy` with input, callback and optional environment values.
It validates the callback's element/index/capture parameters, scalar/string key
and unchanged result shape. The C++ emitter stores one key and one index per
element in fixed arrays, sorts indices with `std::sort`, then copies elements
into the result. Callback work is O(N); sorting requires O(N log N) key
comparisons and O(N) auxiliary key/index storage, in addition to input/result
value storage. String keys and owning-string element/capture copies may allocate.
This is not a fixed stack-budget or WCET guarantee. Avoiding repeated key
evaluation is intentional; eliminating extra value copies remains an optimization
task.
