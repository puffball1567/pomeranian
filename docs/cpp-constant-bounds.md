# Compile-time fixed-array bounds

The source frontend accepts pure integer constant expressions for fixed-array
type extents, `stringToBytes` lengths, `repeat` counts, fixed-array `slice`
endpoints and explicit `flat` depth. Expressions use
the same typed evaluator as module constants; no new runtime operation is added.

```ts
const WIDTH: uint8 = 3;
const DEPTH: uint16 = 2;
type Row = [uint8(2) + uint8(1)]int64;
const DEFAULT: Row = repeat(7, WIDTH);

function result(): int64 {
  const rows = repeat([4, 5], WIDTH);
  const tail = slice(rows, uint8(1), WIDTH);
  const values = flat([tail], DEPTH);
  const flags = repeat(true, len("abc") + 1);
  return values[3] + len(flags);
}
```

## Evaluation contract

- Signed/unsigned 8/16/32/64-bit expressions retain their width while folding.
  Range checking happens afterward, before normalization to an `i64` KIR bound.
  Narrowing and wrapping follow ordinary fixed-width semantics: for example,
  `uint8(255) + uint8(2)` produces a count of one.
- Repetition and slice endpoints must be in `0..4096`; slicing additionally
  requires `start <= end <= source length`. Flatten depth must be in `1..7`
  and must fit the available nesting. Existing rank/storage limits still apply.
- Pure arithmetic, conversions, comparisons, lazy conditionals, supported
  integer intrinsics, string constant operations and comparable aggregate
  constant operations may compose. Named module constants may be forward
  references. Type extents use `[expression]T`, including aliases, module
  constant declarations, inline records, function types, arguments and results.
- All branches are type checked and inspected for runtime dependencies before
  lazy folding. `true ? 2 : 1/0` is accepted, but `true ? 2 : getCount()` is not.
  Runtime names, local `const` snapshots, callbacks, layout queries and arbitrary
  user-function calls do not become compile-time expressions. Even
  `len([getValue()])` is rejected as a bound.
- The value passed to `repeat` and the source passed to `slice` or `flat` remain
  runtime expressions evaluated exactly once. Zero-sized results do not remove
  their side effects or errors; slicing evaluates elements outside the selected
  interval as well. Copies remain independent values, not aliasing views.

String `slice` retains its existing runtime endpoint support. These compile-time
restrictions concern fixed-array shapes, not string slicing.

## Type extents and byte conversion lengths

```ts
type Samples = [COUNT + 1]int64;
type Bytes = [len(TEXT)]uint8;
const COUNT: uint16 = 2;
const TEXT: string = "abc";

function copy(samples: [COUNT + 1]int64): Samples {
  return samples;
}

function result(): int64 {
  const bytes: Bytes = stringToBytes<len(TEXT)>(TEXT);
  const checked = stringToBytes<(parseInteger<uint8>("3").value)>(TEXT);
  return int64(bytes[0]) + int64(checked[2]);
}
```

Every extent must fold to an integer in `0..4096`. Existing rank, total storage
and freestanding configuration limits apply to the resulting concrete shape.
Type spelling is erased to the same KIR shape as a literal extent: public C++
headers expose `std::array<T, N>`, not an unevaluated source expression.

For generic byte lengths, put comparisons using `>` or nested generic operations
inside parentheses, as above: a top-level `>` closes `stringToBytes<...>`.
Arithmetic and ordinary calls such as `len(TEXT)` need no extra parentheses.
The parser never executes user code to discover a length. Type/value dependency
cycles, including unused aliases, are rejected rather than evaluated at runtime.
Type extents reject calls to source or imported functions shadowing builtin
names, even in dormant branches and regardless of declaration order. Module
constants with those names can still be read as values. Unreferenced module
aggregates are not copied into each extent's evaluation environment.
Type aliases used for integer conversions, such as `[Count(3)]int64`, resolve
jointly with extent dependencies even when declared later. Cycles involving
these conversions are rejected, including conversions in unselected branches.
Nested type-expression parsing is bounded separately from ordinary expression
depth, preventing recursive byte-conversion extents from exhausting the stack.

The bounded freestanding profile admits these builders for its scalar and
opt-in record/array types. Inputs, intermediate values and outputs must all fit
the configured caps. Emission does not zero scalar output storage before
overwriting every element; class elements still receive ordinary default
construction. The target object audit remains necessary to detect native
compiler-generated runtime dependencies.

## Verification

The constant-bound and extent-expression tests cover all eight integer widths, forward constants,
aggregate/string expressions, dormant and executed errors, invalid runtime
dependencies, maximum capacity, empty outputs and imported-call evaluation order.
Hosted and freestanding output is compared with independent handwritten Go.
Compiler success/rejection paths and generated programs are checked with
sanitizers and Valgrind; executed results are recorded in
[compiler verification](koichiro-compiler-verification.md).
