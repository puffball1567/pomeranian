# Numeric increment and decrement statements

Prefix and postfix `++`/`--` statements work with concrete numeric values and
parameters constrained by `integer`, `signedInteger`, `unsignedInteger`,
`number` or `floating`. The supported positions are mutable local variables,
fixed-array elements, nested fixed arrays, local record fields and mixed
field/index paths. These forms also work in `for` update clauses.

```ts
function advance<T extends number>(seed: T): T {
  let state = { value: seed, history: [seed] }
  ++state.history[0]
  state.value++
  for (let count = 0; count < 1; ++state.value) {
    count++
  }
  return state.value
}

function result(): int64 {
  return advance(float32(40.0)) == float32(42.0) ? 42 : 0
}
```

Prefix and postfix are equivalent in these statement positions because their
values are discarded. Expression-valued forms such as `return value++` or
`const old = value++` remain unsupported; this increment does not define an
old-value/new-value expression API.

## Typed units and arithmetic

The parser marks the synthetic unit of an increment/decrement. Once checking
knows the destination type, that private marker becomes an ordinary explicit
numeric conversion of one. The resulting KIR uses existing conversions,
binary operations and indexed/mixed updates. No new opcode or public literal
kind is introduced, and the private marker never reaches KIR or generated C++.
The lowering is based on the checked type, not a particular function, input or
instantiation.

Integer updates retain defined fixed-width wrapping, including signed maxima
and unsigned zero. Floating updates use the existing operation-level rounding
helpers, including when adding one has no representable effect. NaNs compare
by classification in the verification protocol; all other specified result
bits, including zeros, are compared directly. A sequence of float increments
and decrements is not replaced by an algebraic identity.

Only the compiler-generated unit gains this treatment. An arbitrary literal
such as `value += 1` with an unresolved parameter keeps the existing explicit
typing requirement; `value += T(1)` is an explicit alternative. Unconstrained,
ordered/comparable, boolean, string, aggregate and resource destinations do
not acquire numeric update semantics.

## Evaluation and composition

Selectors retain the existing address-preserving evaluation: each selector
executes once before the update. Copies of local fixed arrays and records
remain independent. A `for` update executes after ordinary iterations and
`continue`, and is omitted after `break`. The tests bound iteration count
with a separate concrete counter, including for NaN and wrapping inputs;
there is no intentional loop exhaustion or trap test.

Source imports/re-exports, type defaults, concrete contextual callbacks,
fixed-array results and constraint forwarding compose normally. Const roots,
unknown fields and statically out-of-bounds indices reject before native
execution. [Generic record signatures](cpp-generic-records.md) separately
support constrained copyable fields. Generic record declarations, dynamic-container indexed
increment/decrement and expression-valued increments remain separate work.
Other unresolved sibling-effect and ownership checks remain in force.

Automatic value ownership is unchanged. Units are scalar values, with no
runtime type dictionary, allocation or manual lifetime. Number/floating
constraints retain the IEEE compilation profile; an integer-only function
does not acquire that profile.

## Verification

`TestCPPFrontendGenericSteps` compares 2,276 input groups across ten numeric
types with handwritten Go. Each integer type exposes 39 complete observations
and each float width exposes 35, including local prefix/postfix statements,
fixed/mixed writes, independent copies, contextual callbacks, constraint-specific
helpers and bounded for updates with continue/break. Every non-NaN result bit
is compared; NaN outputs use classification.

Sixteen reached/unreached effect rows check indexed updates as trace 12,
mixed paths as 1234 and for updates as 1112. Twenty accepted/rejected compiler
inputs receive memory checks. The suite requests Clang O0/O2 UBSan, GCC UBSan,
ASan/UBSan, LSan subject to an independent runtime control and full Valgrind.
See [executed results](koichiro-compiler-verification.md).
