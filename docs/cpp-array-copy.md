# Non-mutating fixed-array operations

```ts
function result(): int64 {
  const original = [10, 20, 30];
  const reversed = toReversed(original);       // [30, 20, 10]
  const updated = withElement(original, 1, 7); // [10, 7, 30]
  return original[1] + reversed[0] + updated[1];
}
```

`toReversed(array)` returns a copy with the top-level element order reversed.
`withElement(array, index, value)` returns a copy with one element replaced.
Neither modifies its input; both preserve the input's fixed length and element
type. Scalars, records, nested fixed arrays and function-pointer elements are
supported within the existing value-type limits. Nested arrays and records use
value copies. Function pointers are copied, not invoked or cloned.

Reversal accepts empty and singleton arrays. It reverses the outer dimension
only, rather than recursively reversing nested arrays. Replacement requires an
integer index in `0 <= index < length` and a value of the element type. Negative
indices do not count from the end. Direct literal out-of-bounds indices are
rejected during validation; invalid computed indices trap at runtime using the
same bounds check as ordinary indexing. Replacing an element of an empty array
cannot succeed. This is not JavaScript Array.prototype.with coercion semantics.
For checked replacement with relative indices, use [`.with`](cpp-sequence-access.md#checked-replacement).

Operands evaluate once in source order. For replacement, the array is copied,
then the index and replacement value are evaluated, then bounds are checked.
Thus an invalid computed index does not skip evaluation of the replacement.
Ordinary functions and local callables with these names shadow the builtins.

Both operations are O(N) in copied value storage and introduce no heap allocator.

## Range edits for fixed and owning arrays

`toFilled(values, value, start?, end?)` returns an independent array with
the half-open range `[start, end)` filled with copies of `value`.
The replacement must have the element type. `start` defaults to zero
and `end` to the array length.

`toCopiedWithin(values, target, start, end?)` returns an independent
array with `[start, end)` copied to `target`. The copy uses the original
range values even when source and destination overlap. The copy stops
at the end of the array. Both operations preserve length and element type.

```ts
const values: Array<int64> = [1, 2, 3, 4]
const filled = values.toFilled(9, -2)        // [1, 2, 9, 9]
const copied = values.toCopiedWithin(1, 0)   // [1, 1, 2, 3]
```

All positions are `int64`. Negative positions count from the end, and
positions are then clipped to the interval from zero to the length.
An empty or reversed range produces an unchanged copy. The receiver
and arguments evaluate once, left to right, including on empty ranges.
The generated C++ edits a private result in place and copies overlapping
ranges in the direction that preserves the original source values.

These operations accept copyable elements, including strings and nested
owning values. Numeric and boolean fixed arrays can use the freestanding
profile with an explicit array budget. See the [verification](verification/array-range-edit.md).
Optimizations may remove copies, but the language does not promise they are
eliminated. Reversal uses one temporary element in addition to the result array;
replacement stages one replacement value. Existing rank/storage limits still
apply, and target stack budgets remain a separate concern.

The frontend and KIR validate shapes, indices and replacement types separately.
The retained Go emitter rejects these operations. Tests cover Go-reference
results, independent copies, nested records/arrays, function pointers, empty and
singleton reversal, invalid arguments, runtime traps and operand call counts.

## Fixed-shape insertion, removal and range replacement

For runtime-sized `Array<T>` inputs, see the separate
[clipped dynamic splice contract](cpp-dynamic-collections.md#runtime-insertion-deletion-and-replacement).
The fixed-array rules below are unchanged.

`toSpliced(array, start, deleteCount, ...items)` returns an independent fixed
array, preserving the source element type. It copies the prefix, inserted
values and surviving suffix in that order. The source is not mutated.

```ts
const original = [10, 20, 30];
const inserted = toSpliced(original, 1, 0, 7, 8); // [10, 7, 8, 20, 30]
const removed = toSpliced(original, 1, 1);         // [10, 30]
const replaced = toSpliced(original, 1, 2, 7);    // [10, 7]
const empty = toSpliced(original, 0, 3);           // [0]int64
```

Both bounds are required pure compile-time integer expressions in 0..4096,
using the same evaluator as fixed-array slicing. The range must satisfy
`0 <= start <= start + deleteCount <= length`. Negative/oversized bounds are
rejected rather than clamped; local variables and function calls cannot decide
a result shape. This is not JavaScript dynamic-array coercion or omitted-bound
semantics. Results have length `N - deleteCount + insertedCount`, subject to
the existing rank/storage limits. At most 64 values may be inserted per call.
Zero insertions, zero removals, insertion at the end and empty typed sources
are allowed. An untyped empty source remains an error.

Each inserted value must have exactly the source element type. Contextual
checking handles narrow literals, records, nested arrays and function values;
for example, inserting 256 into a uint8 array is rejected. Call-argument spread
syntax is not supported. Scalar, boolean, owning string, record, nested-array
and supported function-pointer elements retain their existing value semantics.

The complete source expression is evaluated once into a snapshot before all
inserted values are evaluated once, left to right. Removing every source element
or discarding the result does not skip source evaluation. Output construction
begins only after the inserted values are staged. Every result element is
assigned before it is read; zero-length arrays have no element access. No new
dynamic container or user-managed allocation is introduced, but copying owning
string elements may allocate. Work/storage remains proportional to source and
result values; element copy cost and target stack budgets are separate concerns.

Pure module constants use the same splice operation and can feed array extents.
The freestanding profile supports it for its existing bounded nonallocating
values, checking every source, inserted and result type against its caps. Empty
results do not admit owned/callback values or conceal an oversized source.
Generated copy loops are bounded by array shapes, not source-loop counters.

Implementation is separated into `frontend/cpp/array_splice.cpp` and
`kir/array_splice.go`; both layers check bounds, shape and element types.
Executed comparisons, memory checks and object audits are recorded in
[compiler verification](koichiro-compiler-verification.md).
