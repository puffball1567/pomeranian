# Numeric type-parameter conversion targets

A numeric type parameter can be the target of an explicit constructor-style
conversion. Its constraints must justify the conversion for every permitted
specialization, even if the declaration is unused or currently called only
with a narrower set of types. Here `number` means the eight fixed-width
integers and float32/float64; complex values and booleans are not admitted.

| Target | Source | Accepted behavior |
| --- | --- | --- |
| `integer`, `signedInteger`, `unsignedInteger` parameter | Concrete integer or integer-constrained parameter | Existing fixed-width wrapping cast |
| `floating` parameter | Concrete numeric value or numeric-constrained parameter | Existing float32/float64 conversion rules |
| `number` parameter | Concrete integer or integer-constrained parameter | Integer wrapping or floating conversion, selected at C++ instantiation |
| Same `number` parameter on both sides | That same typed value | Identity, preserving the represented value |

```ts
function floating<F extends floating, S extends number>(value: S, shape: F): F {
  return F(value)
}

function numeric<N extends number, I extends integer>(value: I, shape: N): N {
  return N(value)
}

function offset<F extends floating>(value: F, unit: F = F(1)): F {
  return value + unit
}

function result(): int64 {
  const value = floating(41, float32(0.0))
  const byte = numeric(258, uint8(0))
  return offset(value) == float32(42.0) && byte == uint8(2) ? 42 : 0
}
```

The `shape` values provide ordinary argument inference; explicit type arguments
can instead select the target. The values themselves do not carry a runtime
type descriptor. `F(1)` and `N(1)` construct typed units using the same checked
conversion rules as other expressions. [Numeric increment/decrement statements](cpp-generic-steps.md) use typed
synthetic units; expression-valued forms remain separate work.

## Universal checking

A generic floating target is safe for all supported numeric sources. A generic
number target can be an integer, so it only admits integer sources, or an
identity conversion from the exact same type parameter. A different number
parameter or a floating source is insufficient, even when current calls choose
floating destinations.

```ts
// Rejected: N might be an integer while S might be a float.
function invalid<N extends number, S extends number>(value: S): N {
  return N(value)
}
```

Use a floating target constraint for ordinary float conversion, or the existing
`tryInteger<I>` operation for checked floating-to-integer conversion. No
implicit narrowing, silent change to a checked-result API, generic cast to
unknown owned resources, or runtime fallback is introduced. A number identity
conversion requires the same parameter identity, not merely equal constraints
or default type arguments.

## Code generation and composition

The C++ cast helper uses `if constexpr` to select the existing integer or
floating conversion implementation. Integer-only instantiations do not refer
to the optional floating definition and can compile without the IEEE profile
or floating runtime. Number/floating declarations retain that profile because
they permit float instantiation, even when present calls use only integers.

Integer results keep destination width and signedness. Floating results retain
nearest-even integer conversion, guarded float64-to-float32 narrowing, NaN
classification, infinities, subnormals and signed zeros. No numeric type tag,
boxed value, new opcode, manual lifetime or ownership override is added.

Source imports/re-exports, type defaults, concrete contextual function values,
scalar/fixed-array results, numeric discards and value defaults such as `F(1)`
compose with the new targets. The established same-name callable lookup and
other unresolved generic sibling-order limits are unchanged. The retained KIR
Go emitter keeps its independent specialization policy: actual float lowering
remains unsupported; no source-language Go backend is introduced.

## Verification

`TestCPPFrontendNumericTargets` compares 2,276 input groups with handwritten Go:
twenty floating-target source/target pairs, eighty number-target integer-source
pairs, ten identity/unit pairs and six floating default/unit/callback values.
Every non-NaN result bit is compared; NaN results compare by classification.
Inputs include integer boundaries, rounding thresholds, both floating zeros,
NaNs/infinities, subnormals and deterministic random bit patterns.

Sixteen separate reached/unreached rows check trace 12345 through symbolic
casts, identity, discarded conversion and a typed-default call. Twenty-one
accepted/rejected compiler inputs receive memory checks. The native suite
requests Clang O0/O2 UBSan, GCC UBSan, ASan/UBSan, LSan subject to an independent
runtime control and full Valgrind, with float-cast-overflow instrumentation.
See [executed results](koichiro-compiler-verification.md).
