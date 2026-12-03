# Complex values in Pomeranian

`complex64` and `complex128` are non-owning value types containing two IEEE
binary32 or binary64 components respectively. Copies have ordinary value
semantics, require no reference counting, and introduce no heap allocation.

```ts
type Phasor = complex128;

function rotate(z: Phasor): Phasor {
  return z * complex128(0, 1);
}

function result(): float64 {
  const z = rotate(complex128(2, 3));
  return real(z) + imag(z); // -1
}
```

## Operations and composition

- `complex64(real, imaginary)` requires two `float32` components;
  `complex128(real, imaginary)` requires two `float64` components. Numeric
  literals are checked contextually. Typed values require an explicit floating
  conversion when their widths differ. Type aliases can name constructors.
- `real(z)` and `imag(z)` return the corresponding floating component. Like
  other ordinary builtins, these names may be shadowed by a declared function.
- Matching complex widths support `+`, `-`, `*`, `/`, unary `+`/`-`, and
  `==`/`!=`. There is no ordering, implicit real-to-complex conversion, or
  mixed-width arithmetic.
- Typed functions, synchronous callbacks, generic identity/comparable functions,
  conditionals, fixed arrays, structural records, and source-module imports can
  carry complex values. Fixed-array/record arithmetic updates use the same
  operations as local variables.
- [Scope-exit snapshots](cpp-automatic-value-flow.md) retain complex scalars,
  fixed arrays, records/value classes and complex-returning function values.
  Bounded generic callers use the same independent copy proof. This does not
  enable complex elements in dynamic arrays or Maps.
- Operands are evaluated once in source order, including stateful constructor
  components and nested arithmetic.

The C++ representation is a private compiler-owned pair, not `std::complex`.
Neither its layout nor its name defines an external ABI. Libraries may use
complex values internally and expose ordinary scalar APIs, but complex-valued
public library signatures, native imports and C ABI exports are rejected.

## Floating-point rules

The existing floating profile applies: IEEE binary32/binary64, default
round-to-nearest, gradual underflow, and no fast/finite-only math. Altering the
host floating environment is outside the profile. Each scalar step has an
explicit rounding boundary and is not fused with adjacent operations.

Addition/subtraction round components at their declared width. Multiplication
calculates component products and sums in binary64, then rounds to the declared
component width. Division uses Smith's ratio algorithm in binary64, with
signed-zero/infinity recovery for zero, infinite numerator and infinite
denominator cases, then rounds to the declared width. This also applies to
`complex64`; using independent binary32 products would change cancellation and
overflow results. Extreme finite division can still overflow intermediates;
this is not an arbitrary-precision numeric profile.

Zero divisors yield IEEE infinities/NaNs without terminating the process.
Equality compares both components; signed zeros compare equal and any NaN
component makes equality false. NaN payload/sign preservation is not promised.
Differential checks compare NaNs by classification and every other component
by exact bits, including signed zero.

## Current exclusions

Imaginary literal syntax, complex-width conversion, module constant folding,
complex math/formatting, dynamic collections/boxes of complex values, public
complex ABI and `std::complex` adapters remain unsupported. Complex switch
subjects, bit casts and layout queries are also rejected. The freestanding
profile remains closed until target floating-point contracts are available.
The retained Go emitter does not accept complex KIR.
