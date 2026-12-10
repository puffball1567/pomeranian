# Generic numeric arithmetic

`T extends number` admits the eight fixed-width integer types and
`float32`/`float64`. `T extends floating` admits only `float32` and `float64`.
These are constraints on explicitly typed native values, not a JavaScript
number representation, an implicit conversion or a boxed numeric runtime.

```ts
function add<T extends number = int64>(left: T, right: T = left): T {
  return left + right
}

function product<T extends floating>(left: T, right: T): T {
  return left * right
}

function result(): int64 {
  const wide = add(20, 22)
  const narrow = product(float32(6.0), float32(7.0))
  return narrow == float32(42.0) ? wide : 0
}
```

Both constraints enable unary `+`/`-`, matching-type binary `+`, `-`, `*`, `/`
and the six comparison operators. Local arithmetic compound assignments and
[`fixed-array and mixed-field updates`](cpp-generic-updates.md) also work.
Remainder, shifts, bit operations and logical operations are not common
numeric capabilities: use an integer constraint where those operators are
required. [Increment/decrement statements](cpp-generic-steps.md) obtain a
typed synthetic unit for these numeric parameters. Native floating remainder/bit operations
and complex arithmetic are separate capabilities.

Integer constraints imply `number`; `floating` implies `number`; `number`
implies `ordered`, which implies `comparable`. Reverse forwarding is rejected.
For example, an ordered parameter may be a string, so it cannot be forwarded
to a number-constrained function. A number parameter may be an integer, so it
cannot be forwarded to a floating-only function.

[`Generic numeric builtins`](cpp-generic-builtins.md) add typed min/max,
floating rounding/classification and unsigned bit-count operations under
the corresponding constraints. [Explicit numeric conversions](cpp-generic-conversions.md)
include fixed-width integer casts, concrete float targets and checked
float-to-integer results under independent source/target constraints.
[Symbolic numeric targets](cpp-numeric-targets.md) add universally checked
constructor-style conversions and typed units/defaults.
[Generic integer text conversion](cpp-generic-integer-text.md) provides
formatting and checked full-string parsing with independently constrained
radices.
[Generic layout queries](cpp-generic-layout.md) expose target sizes, alignments
and checked record offsets for numeric parameters and their fixed value shapes.

Booleans, byte strings, complex numbers, containers, callbacks and resource
handles do not themselves satisfy either new constraint. Arrays may contain
a constrained parameter in the existing supported positions. Type/value
defaults, direct argument inference, concrete contextual function values,
rest packs, copyable loops and source exports/re-exports preserve constraints.
Generic declarations remain universally checked even when unused. There is
no inference from the result context of an ordinary direct call, implicit
numeric widening, polymorphic function value, generic record declaration or
generic overload group. [Generic record signatures](cpp-generic-records.md)
support recursively copyable constrained fields.

## Arithmetic and compilation profile

Integer instantiations retain the existing fixed-width wrapping operators,
including signed minimum divided by minus one. Floating instantiations use
the same helpers as concrete float expressions, storing a result at each
arithmetic operation to preserve binary32/binary64 rounding. Floating division
by zero retains IEEE infinities/NaNs; integer division still requires a nonzero
divisor. The two cases are not substituted for one another.

The C++ backend resolves constrained helper overloads at compile time. No
runtime type tag or arithmetic dispatch object is introduced. Defaults,
callbacks and arrays retain the existing automatic value ownership policy.

A `number` or `floating` declaration retains the existing IEEE profile checks
even when all current calls use integers: the declaration permits future
floating instantiation. Fast/finite-only math flags are rejected; contraction
flags alone do not remove operation-level rounding. The host must retain the
documented floating-point environment. Signed zeros and non-NaN result bits
are specified; arithmetic NaN payload/sign are not specified.

## Verification

`TestCPPFrontendNumericConstraints` compares 1,097 input pairs across all ten
types against handwritten Go. Each type has fifteen complete numeric values
and three flags; each float width has four additional observations, including
IEEE zero division. Inputs include integer boundaries, wrapping and signed
division overflow, subnormals, maximum finite values, signed zeros, infinities,
quiet/signaling NaNs, explicit cancellation pairs sensitive to fused operations
and 256 deterministic random pairs.

The native suite requests Clang O0/O2 UBSan, GCC UBSan, ASan/UBSan, LSan subject
to an independent runtime control and full Valgrind, with contraction enabled.
Arithmetic NaNs are normalized by classification only in the test protocol;
all other result bits are compared directly. KIR round trips, invalid
operations/constraints, source imports, defaults and concrete callbacks are
checked before native execution. Twenty accepted/rejected compiler inputs
receive separate memory checks. See [executed results and tool limitations](koichiro-compiler-verification.md).
