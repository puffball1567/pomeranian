# Floating signs and adjacent values

Four typed builtins expose IEEE floating-point sign and neighbor operations.
They accept float32 or float64 and return the same width, without a boxed
number runtime or implicit widening.

| Source expression | C++ operation | Result |
| --- | --- | --- |
| `copySign(value, sign)` | `std::copysign` | Magnitude of the first operand with the sign bit of the second. |
| `nextAfter(value, toward)` | `std::nextafter` | Adjacent representable value toward the second operand; equal operands return the second operand. |
| `nextUp(value)` | `std::nextafter` toward positive infinity | Adjacent representable value toward positive infinity. |
| `nextDown(value)` | `std::nextafter` toward negative infinity | Adjacent representable value toward negative infinity. |

```ts
function result(): int64 {
  const negativeZero = copySign(0.0, -1.0)
  assert(signBit(negativeZero))
  assert(nextAfter(1.0, 2.0) == nextUp(1.0))
  assert(nextAfter(1.0, -1.0) == nextDown(1.0))
  return tryInteger<int64>(copySign(-42.0, 1.0)).value
}
```

See the [runnable example](../examples/floating-neighbors.kirsrc).

## Zero, limits and NaN

`nextUp` of either zero is the smallest positive subnormal; `nextDown` of
either zero is the smallest negative subnormal. Moving toward a zero of the
other sign returns that target zero when both operands compare equal.
Moving from a smallest subnormal toward zero produces the correctly signed zero.
This follows C++ `std::nextafter`: Go's standard `math.Nextafter` returns its
first operand on equality instead, so opposite signed-zero operands require
an explicit target-on-equality step in an equivalent Go implementation.

Moving outward from a maximum finite value produces the corresponding infinity.
Moving inward from an infinity produces the corresponding maximum finite value.
Positive infinity remains unchanged under `nextUp`; negative infinity remains
unchanged under `nextDown`.

`copySign` uses the donor sign bit, including signed zero, infinity and NaN
donors. A NaN magnitude remains NaN. Neighbor operations return NaN if an
operand is NaN. Resulting NaN payloads, signs and signaling/quiet encodings
are unspecified; code must not depend on those bits. Ordinary non-NaN
results, including both signed zeros, retain their exact representable values.

## Type checking and composition

Binary operands must have the same type. Transparent aliases and
`T extends floating` are supported. `number`, `ordered`, integer or unconstrained
parameters do not establish the floating contract. Typed integers, booleans, strings
and implicit float32/float64 mixing are rejected.

```ts
function advance<T extends floating>(value: T, toward: T): T {
  return nextAfter(value, toward)
}

function small(value: float32): float32 {
  return copySign(value, -0.0)
}
```

A literal in the second position receives the first operand's type context.
The first operand can use a concrete floating result context; otherwise an
untyped floating literal defaults to float64. Normal declared functions and
local callables take precedence over unqualified builtin names. Builtin names
cannot be saved directly as function values or supplied explicit type arguments;
an ordinary typed wrapper can provide a callback.

These scalar operations compose with checked fixed-array/record values,
nominal value fields, aliases, callbacks, relative modules and separately compiled
public C++/scalar C ABI wrappers. They introduce no dynamic allocation or
reference-count operation. The managed containers or owners surrounding an
operation retain their own storage contracts.

## Evaluation and platform boundaries

Operands are evaluated left-to-right exactly once, into temporaries of their
exact KIR type before the native operation. This avoids C++ argument-order
dependence and accidental float32 widening. Transient owner borrows end after
each scalar snapshot. Transfers still update moved state; use after transfer,
double consumption, same-call conflicting aliases, mutation through const
owners and mutation while a lexical reference is live remain rejected.

These operations use the existing hosted IEEE profile and fast/finite-only-math
guards. Pure calls can also be evaluated in [module constants](cpp-floating-constants.md).
Floating freestanding runtime, trapping floating-point environments and an
errno/fenv API remain outside this profile.
Native neighbor operations may set floating status flags or errno, particularly
at underflow/overflow boundaries; these side effects are not classified as
read-only for operand-borrow optimizations. Subnormal flush-to-zero modes are
outside the tested default environment. No cross-target execution guarantee is
derived from host checks.

## Verification

The source test group compares complete non-NaN bits with handwritten Go
`math.Copysign`, `math.Nextafter` and `math.Nextafter32`, normalizing NaN results
for classification only. Tests cover every exponent transition at both widths,
all ordered pairs of explicit zero/subnormal/finite/infinite/NaN inputs, seeded
bits, direct and generic calls, ordered mutable-owner effects, function lookup,
separate C++/C ABI clients and compiler diagnostics. Static KIR tests also cover
transport stability, constraints, malformed metadata and ownership rejection.
Conditional calls on existing Box variables also compose through
[branch-aware ownership joins](cpp-lazy-owners.md). Owner-valued conditional
results and general native-owner conditional contracts retain their restrictions.
Executed modes, timings and exclusions are recorded in
[the verification report](verification/floating-neighbors.md).
