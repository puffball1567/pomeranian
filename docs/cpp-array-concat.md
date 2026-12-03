# Fixed-array concatenation

See also [repetition and slicing](cpp-array-build.md) for composing fixed arrays.

`concat(a, b, ...)` combines 2–64 fixed arrays whose element types are identical.
The result length is the sum of the input lengths, determined at compile time.

```ts
function result(): int64 {
  let left = [1, 2];
  let combined = concat(left, [3], [4, 5]);
  combined[0] = 9;
  return left[0] + combined[4]; // 6: left is unchanged
}
```

Inputs are evaluated once, left to right, and copied into snapshots before the
result is assembled. Results are independent values, including nested arrays,
records and capture-free function-pointer elements. Concatenation is also usable
in function returns, callbacks, destructuring and for-of expressions. Discarding
the result does not suppress input evaluation or traps.

Context from an explicitly typed result supplies the element type to array
literals, with each literal retaining its own length. Without such a context,
later literal inputs use the first argument's element type:

```ts
const bytes: [3]uint8 = concat([1], [2, 3]);
const empty: [0]int64 = [];
const values = concat([1], [], [2]);
const stillEmpty = concat(empty, []);
```

An initial empty literal without an element-type context is rejected. Different
scalar widths, record shapes, nested-array shapes and callback signatures cannot
be mixed implicitly. Expected result lengths must match exactly. Existing
rank-eight and 4,096-storage-unit source limits apply to the composed result;
the total outer length may not exceed 4,096.

The frontend emits validated KIR `array-concat`. C++ output uses `std::array`
snapshots and bounded copy loops, without a dynamic allocator or user-managed
release. Large value-copy and stack costs remain relevant; these compiler limits
are not target stack budgets or WCET guarantees. The retained Go emitter rejects
the new operation. Handwritten Go fixed-array copies provide test oracles.
Ordinary functions and local callable bindings named `concat` take precedence
over the builtin. This does not add dynamic slices, array-method syntax or spread
arguments.

[Stable input paths may be borrowed internally](cpp-array-read-borrowing.md)
when all later operands are provably read-only. Later calls or unknown
operations retain earlier snapshots. Results keep their independent values.
