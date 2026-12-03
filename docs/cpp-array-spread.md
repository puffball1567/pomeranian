# Fixed-array literal spread

Array literals accept fixed-array spread operands:

```ts
const values = [2, 3];
let combined = [1, ...values, 4]; // [1, 2, 3, 4]
combined[1] = 9; // values[0] remains 2
const copy = [...values];
```

Every ordinary element and spread operand is evaluated exactly once, from left
to right. Each spread contributes its elements at that position. The result is
an independent fixed-array value, not a view. Strings, records, nested fixed
arrays and capture-free function pointers follow existing value-copy rules.
Spreading nested arrays copies their rows; it does not flatten recursively.

The result length is the sum of ordinary element counts and spread lengths,
known at compile time. Element types must match exactly. Explicit result types
provide context for literals, including narrow integers and empty literals:

```ts
const bytes: [2]uint8 = [7, 8];
const framed: [4]uint8 = [1, ...bytes, 9];
const empty: [0]int64 = [...[]];
```

Existing typed operands are not implicitly narrowed. Without an explicit
result type, inference proceeds from the first segment; an untyped empty first
segment cannot establish an element type. A typed zero-length array can be
spread without contributing elements, but its expression is still evaluated.
Source construction errors and invalid callback invocations are never skipped
because the resulting spread is empty.

The frontend groups adjacent ordinary elements into array segments and lowers
the result to checked `array-concat`. A lone spread gets an empty tail segment
so the same value-copy path applies. Named functions or locals called `concat`
cannot intercept this internal lowering. No new KIR operation or runtime is
introduced. Existing rank-eight and 4,096-storage-unit limits apply, with at
most 64 concatenation segments per expanded literal. This is a segment limit,
not a 64-element array limit.

String iteration, arbitrary iterables, dynamic-length arrays, sparse holes,
object spread and spread call arguments are not added. A bare array literal
is still not a call statement, even when it contains spreads. Destructuring
rest bindings retain their separate existing rules.

C++ output snapshots the concatenation inputs in order and copies elements
into `std::array`. No dynamic container or manual release is introduced;
owning string copies can allocate. Intermediate segment/value copies remain
optimization opportunities. These limits do not establish target stack budgets
or WCET. The retained Go emitter rejects the underlying concat operation;
handwritten Go value construction supplies the behavioral oracle.
