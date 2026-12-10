# Array flattening

`flat(array)` copies one nesting level into a new fixed array. An input of type
`T[N][M]` produces `T[N*M]`, in row-major order.

`flat(array, depth)` repeats this operation for a compile-time integer depth in `1..7`.
Typed module constants and [pure constant expressions](cpp-constant-bounds.md)
are accepted in addition to literals.
For example, `flat([[[1, 2]], [[3, 4]]], 2)` produces `[1, 2, 3, 4]`.
Each intermediate shape is checked against the existing fixed-array limits;
the source is evaluated once, including when an intermediate extent is zero.
Runtime depth variables, zero, negative values and depths beyond the available nesting
are rejected. This is statically sized flattening, not JavaScript's permissive
depth coercion. [Owning and mixed arrays](cpp-dynamic-flat.md) use their
independently checked variable-length result path. The default remains one level. KIR uses
nested existing `array-flat` operations; intermediate value-copy optimization
remains future work.

```ts
const rows = [[1, 2], [3, 4]];
let values = flat(rows); // [1, 2, 3, 4]
values[0] = 9; // rows[0][0] remains 1
```

`flatMap(array, callback)` invokes the callback once per input element in
ascending index order, then flattens its fixed-array results by one level:

```ts
const offset = 10;
const pairs = flatMap([1, 2], (value: int64, index: int64): int64[2] =>
  [value + offset, index]); // [11, 0, 12, 1]
```

The callback has an explicit `(element[, index: int64]) => T[M]` signature.
It supports the same synchronous immutable `const` captures as `map`.
Result elements may be integers, booleans, strings, records, fixed arrays or
capture-free function pointers. Fixed callback result lengths are checked by their type.
[Dynamic chunks](cpp-dynamic-flat.md) may be empty or vary in length and produce
independently owned results through fixed mapping and mixed flattening.
Escaping closures remain outside this feature.

The input is evaluated once. For `flatMap`, the callback and its environment
are also evaluated once before iteration. An empty input does not invoke the
callback, so a typed null callback is allowed there. A nonempty input still
invokes its callback when each returned array has length zero: side effects,
null-call errors and traps are not suppressed by an empty final result.
Discarding either builtin's result does not skip its input or callbacks.

Empty dimensions require a concrete source type, for example
`const rows: int64[2][0] = [[], []];`. `flat(rows)` has type `int64[0]`.
The result preserves the input leaf type: an expected narrow result type does
not implicitly narrow an already typed source array. Existing rank-eight and
4,096-storage-unit limits apply to input, intermediate mapped values and output.
The flattening extent must not exceed 4,096 elements. Three-dimensional input
remains two-dimensional after one call.

The frontend lowers `flatMap` into checked `array-map` followed by `array-flat`;
there is no separate callback runtime. KIR validates the flattened extent,
element type, input arity and metadata. For wholly fixed stages, C++ emission stages its input once, then copies rows
into a fixed `std::array` result. [Stable live inputs can be read internally
without a redundant snapshot](cpp-array-read-borrowing.md); temporary inputs
retain owning snapshots. That fixed-shape
lowering needs no dynamic result container; copying owning strings can allocate.
Owning/mixed stages use the separately checked owning result path, with
automatic release in either case.
The mapped intermediate and input/result copies consume storage and remain
optimization opportunities. These are not target stack or WCET guarantees.

The retained Go emitter rejects `array-flat`. Handwritten Go loops provide
independent behavioral comparisons for the C++ output.
