# Bit width and power-of-two operations

These builtins accept exactly one unsigned 8/16/32/64-bit integer:

| Builtin | Result type | Meaning | Zero input |
| --- | --- | --- | --- |
| `bitWidth(x)` | `int64` | Bits required to represent x | 0 |
| `bitFloor(x)` | Same as x | Greatest power of two no larger than x | 0 |
| `bitCeil(x)` | Same as x | Least power of two no smaller than x | 1 |
| `hasSingleBit(x)` | `boolean` | Whether x is a nonzero power of two | false |

```ts
function result(): int64 {
  const size = uint16(300);
  const capacity = bitCeil(size); // 512
  return bitWidth(capacity);     // 10
}
```

`bitCeil` traps if its result would exceed the input type's representable range.
For `uint8`, inputs through 128 are supported and 129 through 255 trap. The same
highest-power boundary applies to wider types. This check precedes C++20
`std::bit_ceil`, whose out-of-range precondition must not be violated. There is
no silent wrap to zero or implicit widening. Explicitly convert to a wider type
before calling when that is the intended behavior.

Each argument is evaluated exactly once, including when a result is discarded.
Ordinary function/local callable lookup takes precedence over these builtin
names. Signed values, untyped integer literals, booleans, aggregate inputs and
incorrect arity are rejected. Conversions remain explicit.

KIR validates the `bit-shape` operation and its operation-specific result type.
C++20 output uses `std::bit_width`, `std::bit_floor`, `std::bit_ceil` and
`std::has_single_bit`, preserving operand width. The retained Go emitter rejects
this operation; independent handwritten Go tests use `math/bits` and explicit
integer logic as oracles. No allocation or manual release is introduced. These
operations do not configure resource capacity, guarantee constant-time behavior
or establish target WCET.
