# Bit shape and transforms in generic functions

Eight existing builtins accept `unsignedInteger` parameters. The resulting
C++ operates on the actual uint8/uint16/uint32/uint64 specialization, without
boxing, runtime type dispatch or a floating-point compilation profile.

| Builtins | Input constraint | Result |
| --- | --- | --- |
| `bitWidth` | `unsignedInteger` | int64; zero has width zero |
| `bitFloor`, `bitCeil` | `unsignedInteger` | Same type as the input |
| `hasSingleBit` | `unsignedInteger` | boolean; zero is false |
| `reverseBits`, `reverseBytes` | `unsignedInteger` | Same type as the input |
| `rotateLeft`, `rotateRight` | `unsignedInteger` value and integer count | Same type as the value |

```ts
function rotate<T extends unsignedInteger, C extends integer>(value: T, count: C): T {
  return rotateLeft(value, count)
}

function ceiling<T extends unsignedInteger = uint64>(value: T): T {
  return bitCeil(value)
}

function result(): int64 {
  const roundByte: (value: uint8) => uint8 = ceiling
  return rotate(roundByte(uint8(21)), int8(-1)) == uint8(16) ? 42 : 0
}
```

Rotation counts can have a concrete fixed-width integer type or an independent
`integer`, `signedInteger` or `unsignedInteger` parameter. Positive counts
rotate in the named direction and negative counts reverse direction. Counts
reduce modulo the value width before conversion to the C++ rotation API's
`int`. Signed minima and uint64 maximum are valid counts; the implementation
does not negate or narrow those original values.

Bit and byte reversal use the value's instantiated width. For example,
reversing the bits of uint8(1) yields uint8(128); reversing its single byte
leaves it unchanged. Reversing twice restores every input bit. `bitFloor(0)`
is zero, `bitCeil(0)` is one, and representable powers of two are unchanged.
Ceiling retains the concrete operation's representability precondition and
pre-call overflow guard; no wrapping ceiling is introduced. The tests only
execute representable ceiling inputs.

## Composition and validation

Source imports and re-exports, type defaults, concrete contextual function
values, fixed-array results and constraint forwarding compose with these
operations. The enclosing function's constraints are checked even for an
unused declaration. `integer`, `number`, `ordered`, `comparable` and absent
constraints cannot justify an unsigned value operation. `number` and
`floating` cannot justify a rotation count. Builtin type arguments, incorrect
arity, mismatched KIR result types and unrelated metadata reject.

Use an explicit local to stage an effectful generic operand before a
multi-operand operation when the existing generic sibling-sequencing guard
requires it. This increment does not change that guard, generic record
signatures, arbitrary-width integer support, the retained Go emitter's
unsupported-bit diagnostics, or automatic value ownership.

## Verification

`TestCPPFrontendGenericBits` compares 6,406 input groups at all four unsigned
widths with handwritten Go. Every width exposes 27 complete values, a bit
width and a single-bit predicate. Rotation counts cover all eight signed and
unsigned fixed-width types and the value's own unsigned width. The inputs
include every one-bit position and its neighbors, zero, alternating patterns,
width boundaries, signed minima, uint64 maximum and deterministic random data.
Ceilings of floors and right-shifted values exercise only representable inputs.

A separate trace model checks eight operand effects, concrete rotation actuals
and unreached branches. The suite requests Clang O0/O2 UBSan, GCC UBSan,
ASan/UBSan, LSan subject to an independent runtime control and full Valgrind.
Twenty accepted/rejected compiler inputs receive additional memory checks.
KIR round trips and function-aware/context-free validation are checked separately.
Executed tool results are recorded in [the verification report](koichiro-compiler-verification.md).
