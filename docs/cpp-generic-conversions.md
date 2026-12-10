# Numeric conversions in generic functions

Explicit numeric conversions can use the enclosing function's constraints.
They preserve native fixed-width values rather than introducing JavaScript
number coercion or boxed numeric dispatch.

| Operation | Source | Target | Behavior |
| --- | --- | --- | --- |
| `I(value)` or a concrete integer name | Concrete integer or integer-constrained parameter | Concrete integer or `integer` / `signedInteger` / `unsignedInteger` parameter | Explicit fixed-width wrapping conversion |
| `float32(value)`, `float64(value)` | Concrete numeric value or `integer` / `signedInteger` / `unsignedInteger` / `number` / `floating` parameter | Concrete float32/float64, including aliases | Existing IEEE rounding/narrowing rules |
| `tryInteger<I>(value)` | Concrete float32/float64 or `floating` parameter | Concrete integer or `integer` / `signedInteger` / `unsignedInteger` parameter | `{ok: boolean, value: I}`; checked truncation, zero value on failure |

```ts
function checked<I extends integer, F extends floating>(value: F, fallback: I): I {
  const converted = tryInteger<I>(value)
  return converted.ok ? converted.value : fallback
}

function wrap<I extends integer, J extends integer>(value: J): I {
  return I(value)
}

function asFloat<S extends number>(value: S): float32 {
  return float32(value)
}

function result(): int64 {
  const a = checked(42.75, int8(77))
  const b = wrap<uint8, int64>(258)
  return a == int8(42) && b == uint8(2) ? 42 : 0
}
```

Integer casts retain low result bits and the destination's signedness, with
sign extension when widening a signed source. An explicit generic integer
constructor can therefore create a typed unit such as `I(1)`. An implicit
conversion or untyped literal assigned directly to every possible `I` is not
introduced. Constructor calls can also discard their results as statements.
KIR admits discarded parameter values only when a numeric constraint proves
a scalar result; this does not admit unknown resource ownership.
A runtime callable with the same name takes normal value lookup precedence;
its zero-, one- or multiple-argument call is not reinterpreted as a cast.
The KIR writer normalizes constraint-tagged constructor targets to the same
parameter identity as the expression result.

Integer-to-float conversion resolves nearest-even rounding in the integer
domain, including ties, sticky remainder bits and a carry into the next
exponent. The resulting significand conversion and power-of-two scaling are
exact. This avoids double rounding through an intermediate float64 when the
source integer contains more than 53 significant bits. Signed magnitude uses
unsigned subtraction, so the signed minimum does not overflow. The same
helper serves concrete and generic numeric casts. No runtime allocation or
numeric type dictionary is introduced.

## Checked float-to-integer conversion

`tryInteger` truncates toward zero and checks that the truncated value is
representable before executing a native integer cast. NaN, either infinity
and finite out-of-range values return `{ok:false,value:0}`. Negative fractional
values between minus one and zero can convert to unsigned zero, because the
truncated value is zero. Signed lower bounds are inclusive and upper powers
of two are exclusive; integer maxima are not first rounded to a float bound.
A failed conversion is an ordinary value result and does not execute a trap.

Target and source constraints are independent. `I extends integer` alone is
sufficient for an integer result, while a generic input needs `F extends floating`.
A `number` input might be an integer, and a `number` target might be a float;
neither justifies this operation. Ordinary `I(floatValue)` remains rejected.

Local checked-result records may contain an integer parameter and support
field access, destructuring and conditional fallback. Generic functions can
return the projected scalar, a fixed array or a
[record with constrained value fields](cpp-generic-records.md). Generic record
declarations remain separate work.

## Composition and compilation profile

Type defaults, explicit type arguments, ordinary argument inference, constraint
forwarding, source imports/re-exports and concrete contextual function values
compose with these conversions. For example, a function with defaults
`I=int64, F=float64` can also specialize as a concrete float32-to-int8 callable.

Integer-only casts do not acquire a floating compilation profile. Float-capable
declarations and concrete float targets retain the existing IEEE profile:
fast/finite-only math is rejected, float32/float64 conversions preserve signed
zero, and finite results follow the documented rounding rules. Numeric NaN
payload/sign are unspecified; classification is preserved.

[Numeric type-parameter targets](cpp-numeric-targets.md) include floating
targets from numeric sources and number targets from integer sources or a
same-parameter identity. Dependent byte array extents and arbitrary-width
integers remain separate capabilities. Existing checks on unresolved generic sibling effects
remain in force; use an explicit local to stage such an operand when required.
The retained KIR Go emitter still rejects floating operations and checked native
conversion; integer-only generic casts remain available there.

## Verification

`TestCPPFrontendGenericConversions` compares 2,276 input groups with handwritten
Go. Each group covers sixteen checked source/target pairs with seven integer
observations and one success flag each, all sixty-four fixed-width integer
conversion pairs, twenty numeric-to-float pairs and a default-callback result.
Exact rational/integer arithmetic independently computes checked truncation
and bounds, without invoking an out-of-range Go float-to-integer conversion.
Every non-NaN float result bit is compared; NaN results use classification.

Inputs include signed/unsigned boundaries and their neighbors, zeros,
subnormals, NaNs/infinities, narrowing overflow thresholds, integer-to-float
rounding thresholds and deterministic random bit patterns. Sixteen separate
reached/unreached rows check evaluation trace 12345 and once-only operands,
including failed conversions. Twenty-one accepted/rejected compiler inputs
receive memory checks. The suite requests Clang O0/O2 UBSan, GCC UBSan,
ASan/UBSan, LSan subject to an independent runtime control and full Valgrind,
with float-cast-overflow instrumentation. See
[executed results](koichiro-compiler-verification.md).
