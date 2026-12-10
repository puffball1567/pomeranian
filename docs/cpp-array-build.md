# Fixed-array repetition and slicing

For element transformation and reduction, see [callback algorithms](cpp-array-algorithms.md).
For fixed-shape insertion, removal and range replacement, see
[`toSpliced`](cpp-array-copy.md#fixed-shape-insertion-removal-and-range-replacement).

`repeat(value, count)` creates a fixed array containing value copies of one
evaluated expression. `slice(array, start, end)` copies the half-open range
`[start, end)` into a new fixed array.

```ts
function result(): int64 {
  let rows = repeat([1, 2], 3);
  rows[0][0] = 9; // Other rows remain [1, 2].
  const middle = slice(rows, 1, 3);
  return middle[0][0]; // 1
}
```

Counts and bounds must be compile-time integer expressions in 0..4096.
Literals, typed module constants and pure constant arithmetic are supported;
local variables (including local `const` snapshots) and function calls are not.
See [constant bounds](cpp-constant-bounds.md) for evaluation rules. Slicing requires
`0 <= start <= end <= source length`. Bounds are strict: there is no negative
indexing or JavaScript-style clamping. `repeat` preserves the value's type;
`slice` preserves the source element type and gives length `end-start`.

Results are independent values, not views. Integers, booleans, records, nested
arrays and capture-free callback values use existing copy semantics. Expected
types supply context for narrow literals and empty arrays:

```ts
const bytes: uint8[3] = repeat(7, 3);
const empty: int64[0] = slice([], 0, 0);
const part = slice(concat([1], repeat(2, 3)), 1, 3);
```

The source/value expression is evaluated exactly once, even when the result has
zero elements or is discarded. Slicing evaluates the complete source expression,
including elements outside the selected range. Bounds do not suppress argument
errors. `const` remains deeply read-only; expected shapes must match exactly.
Existing rank-eight and 4,096-storage-unit source limits apply, including nested
values. These are not target stack budgets or execution-time guarantees.

KIR validates `array-repeat` and `array-slice`, including canonical constant
bounds and result element/length agreement. C++ emission uses a local value
snapshot and `std::array::fill` or a bounded copy loop. No dynamic allocation or
manual release is introduced. Large copies remain an optimization concern.
The retained Go emitter rejects these operations; handwritten fixed-array Go
implementations provide independent test oracles. These builtins do not add
dynamic slices, aliasing views, runtime lengths or compile-time user functions.

[Internal read borrowing](cpp-array-read-borrowing.md) avoids redundant copies
of stable inputs while repeat/slice construct independent results. Temporary
inputs retain their snapshots, and empty outputs still evaluate the source.
