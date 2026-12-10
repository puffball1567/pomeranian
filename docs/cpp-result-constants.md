# Checked result records in constant expressions

`checkedAdd`, `checkedSub`, `checkedMul` and `parseInteger<T>` can participate
in module constant initializers and pure fixed-array bound expressions. Their
result records have the same fields and fixed-width semantics as at runtime.

```ts
type Parsed = { ok: boolean; value: uint16 };
const INPUT: Parsed = parseInteger<uint16>("+03", 16);
const CAPACITY: uint16 = INPUT.ok
  ? checkedAdd(INPUT.value, uint16(1)).value
  : 0;
type Buffer = [CAPACITY]uint8;
const EMPTY: Buffer = repeat(uint8(0), CAPACITY);

function result(): int64 {
  staticAssert(INPUT.ok);
  return len(EMPTY);
}
```

Checked arithmetic returns `{overflow: boolean, value: T}`. Overflow reports
whether the exact result fits T; `value` always contains the wrapped fixed-width
result. Overflow is data, not a compile-time error. The compiler uses unsigned
bit patterns and bounded magnitudes, without signed overflow or a dependency on
extended-width integer types. The three operations cover all eight signed and
unsigned 8/16/32/64-bit types.

Integer parsing returns `{ok: boolean, value: T}`. Empty, malformed, partially
consumed or out-of-range text produces `{ok: false, value: 0}`. Parsing accepts
one leading plus, and a leading minus only for signed targets; whitespace,
embedded zeroes, numeric separators and automatic radix prefixes are not
accepted. Radices are explicit integers from 2 through 36, defaulting to 10.
An evaluated invalid radix remains a compile-time error, just as a runtime
invalid radix traps. This is distinct from ordinary text-parse failure.

Both result kinds support aliases, forward constant dependencies, field access,
record copies, aggregate nesting and subsequent constant expressions. Scalar
projections can determine array types and `repeat`/`slice`/`flat` bounds. Fully
folded string parsing does not require a runtime string allocator in freestanding
output; any records or arrays retained at runtime still require the normal
profile opt-ins and caps.

All branches are type checked and dependency checked; evaluation follows lazy
conditional/boolean rules. An invalid operation in a well-typed unselected
branch is not executed. Runtime names, arbitrary function calls, cycles and
shadowed checked-arithmetic builtins remain forbidden in module constants.
No compile-time execution of user functions is introduced.

Tests compare folded records, ordinary runtime operations and handwritten Go
(`math/big` for overflow, `strconv` for parsing). They cover width boundaries,
full unsigned-64 values, failure flags/zero values, malformed text, lazy branches,
named types/extents, freestanding composition and compiler failure cleanup.
Executed results are recorded in [compiler verification](koichiro-compiler-verification.md).
