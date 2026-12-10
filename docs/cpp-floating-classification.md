# Typed floating classification

Four source predicates map directly to native C++ classification operations:

| C++ operation | Pomeranian call | Result |
| --- | --- | --- |
| `std::isfinite(value)` | `isFinite(value)` | Neither NaN nor either infinity. |
| `std::isnan(value)` | `isNaN(value)` | A NaN, regardless of sign or payload. |
| `std::isinf(value)` | `isInfinite(value)` | Positive or negative infinity. |
| `std::signbit(value)` | `signBit(value)` | The floating sign bit, including negative zero and negative NaNs. |

Each call takes exactly one `float32` or `float64` value and returns `boolean`.
For example:

```ts
function nonnegativeFinite(value: float64): boolean {
  return isFinite(value) && !signBit(value)
}

function negativeZero(value: float32): boolean {
  return value == 0.0 && signBit(value)
}
```

`signBit(value)` is not equivalent to `value < 0.0`: the latter is false for
negative zero and all NaNs. NaN payloads are not canonicalized by these
predicates. The tests include signed quiet/signaling NaN bit patterns under the
existing default, nontrapping floating-point environment; changing exception
masks or the floating environment is outside this profile.

Integers, booleans, strings, arrays, explicit type arguments and extra/missing
arguments are rejected.
Explicit conversion such as `isFinite(float64(integer))` is available. These
calls do not implement JavaScript's coercing global functions, the `Number`
object or dynamic number values. No new source NaN/Infinity literal or npm
runtime is introduced. Ordinary source function/binding name resolution remains
in effect; these names are not a separate dynamic namespace.

## Lowering and composition

The frontend emits `float-classify` KIR with a checked predicate and a boolean
result. KIR validation independently requires one binary32/binary64 argument.
The backend emits the corresponding `<cmath>` call with the operand appearing
once. Callbacks, arrays of predicate results, source-module functions and
selected native C++/C public wrappers use the ordinary typed pipeline.
Discarding a predicate result still evaluates its operand, including effects.

No allocation, reference counter, type-erased numeric object or dynamic type
test is added. The same compile-time IEEE profile checks and fast/finite-only
math rejection as existing floating arithmetic remain mandatory. The retained
Go backend rejects floating KIR; this feature does not reintroduce Go output.
Freestanding floating environment/target contracts remain separate work.

Executed source/native comparisons, compiler memory checks and environment
exclusions are recorded in [compiler verification](koichiro-compiler-verification.md).
