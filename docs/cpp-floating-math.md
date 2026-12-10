# Typed floating numeric utilities

The following APIs accept `float32` or `float64` and return the same width.
They do not introduce JavaScript numbers, coercion or a dynamic math object.

| Source operation | Behavior |
| --- | --- |
| `abs(value)` | Absolute value; either signed zero becomes positive zero. |
| `floor(value)` | Round toward negative infinity. |
| `ceil(value)` | Round toward positive infinity. |
| `trunc(value)` | Discard the fractional part, toward zero. |
| `round(value)` | Round to the nearest integer-valued float, with halfway cases away from zero. |
| `min(first, ...)` | Smallest value; at least one argument. |
| `max(first, ...)` | Largest value; at least one argument. |

These are floating results, not integer conversions. Use `tryInteger<T>` when
an integer is required. `round(-0.5)` returns `-1.0`; this is deliberately not
JavaScript `Math.round`'s tie rule. Finite non-NaN results, including signed
zeros, follow the selected IEEE profile. NaN payload/sign propagation is not
specified. Infinities remain infinities except that `abs` removes their sign.
For sign transfer and adjacent representable values, see
[`copySign`, `nextAfter`, `nextUp` and `nextDown`](cpp-floating-neighbors.md).

```ts
const Snapped: float32 = floor(abs(float32(-12.75)));

function snap(value:float32):float32 {
  return max(0.0, min(round(value), 255));
}

function pixel(value:float64):int64 {
  const integer = tryInteger<int32>(floor(value));
  return integer.ok ? int64(integer.value) : -1;
}
```

## Extrema, NaN and zero

Floating `min` and `max` propagate NaN if any argument is NaN. For zero ties,
`min(-0.0,+0.0)` is negative zero and `max(-0.0,+0.0)` is positive zero,
regardless of argument order. A single argument is returned unchanged.
All arguments are evaluated left-to-right, exactly once, even after a NaN is
observed. This is a documented high-level numeric contract; it is not an alias
for C++ `std::min`/`std::max` or NaN-suppressing `std::fmin`/`std::fmax`.
Native C++ APIs remain separately accessible through checked imports.

Typed operands must have one matching width. Integer variables and differently
typed floating variables require explicit conversions. Untyped integer and
floating literals use the concrete operand width, then a numeric contextual
type, otherwise `float64` when any floating literal is present (and the existing
`int64` default for all-integer literals). Literal overflow/underflow remains a
diagnostic. A floating literal is not silently converted to a typed integer.

Ordinary named functions and local callables take precedence over these
unqualified builtins. Builtins do not accept explicit generic type arguments.
Integer `min`/`max` behavior and constant folding remain supported; integer
`abs` and integer-returning rounding are not enabled by this feature.

## Implementation and boundaries

Five unary operations lower to `float-math` KIR and typed `<cmath>` calls.
Extrema reuse numeric `minmax` KIR with sequential scalar temporaries and an
explicit NaN/signed-zero helper. Nested calls retain checked ownership modes;
staging a scalar result does not copy or extend the lifetime of its owner.
No allocation, reference count or manual memory operation is added.

Transient borrows end at each staged argument. Nested extrema and a final
consuming call can therefore follow earlier scalar observations of the same
owner. The checker still retains the strongest ownership use for the enclosing
expression and processes moved state in source order. Double consumption,
use after consumption, conflicting parameters within one call, mutation through
const owners and mutation while a lexical read-only reference is live remain
rejected. This does not relax the conservative alias rules for general enclosing
operators/calls that lack this dedicated staging analysis.

Aliases, fixed-array algorithms, synchronous callbacks, relative source modules,
native C++ functions and scalar C ABI wrappers compose. The five unary
operations and extrema are supported in [module constants](cpp-floating-constants.md).
NaN/Infinity source identifiers, broader math/transcendentals,
foreign FP environments and floating freestanding support remain separate work.
The existing IEEE and fast/finite-only-math guards still apply. No cross-target
execution or non-default trapping FP environment is promised by host tests.

`TestCPPFrontendFloatingMathDifferential` compares handwritten Go `math`
functions and builtin `min`/`max` at both widths. It observes exact bits for
non-NaNs and NaN classification separately, with all ordered pairs of explicit
IEEE cases, half-integer neighbors and seeded random bits. A base-11 mutation
trace checks ten calls, including operands after NaN and every unary operation.
Separate library/module, compiler-memory and rejection tests exercise the
integration. Executed tool modes and limitations are recorded in
[the verification log](koichiro-compiler-verification.md).
