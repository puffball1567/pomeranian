# Fixed-width bit transformations

For bit widths and rounding to powers of two, see [bit-shape operations](cpp-bit-shape.md).

The source frontend supports `rotateLeft(value, count)`, `rotateRight(value,
count)`, `reverseBits(value)` and `reverseBytes(value)`. Input values must be
`uint8`, `uint16`, `uint32` or `uint64`; the result preserves that exact type.
Signed values require an explicit unsigned conversion.

```ts
function result(): int64 {
  const value = uint16(0x1234);
  return int64(rotateLeft(value, 4)) + int64(reverseBytes(value));
}
```

Rotation counts accept any fixed-width signed or unsigned integer. Counts are
reduced modulo the input width before conversion to the C++ rotation API's `int`
parameter. Negative counts rotate in the opposite direction; zero and multiples
of the width preserve the input. Minimum signed integers and maximum `uint64`
counts do not require negation or narrowing before normalization.

`reverseBits` reverses all bits within the selected width. `reverseBytes` reverses
the order of its 8-bit groups, independent of host byte order; for `uint8` it is
the identity operation. Neither operation reads memory through a cast or changes
the representation of an object in place.

Arguments are evaluated once, value before count. Existing lazy branches and
argument traps remain effective. The operation can be nested, used in callbacks,
or discarded as a call statement. Ordinary function/local callable bindings
continue to take precedence over builtin names.

KIR validates the `bit-transform` operation. Generated C++20 uses `std::rotl` and
`std::rotr` for rotations. Reversal uses fixed-width unsigned loops, with 8–64
iterations for bits and 1–8 for bytes; it does not require C++23 `std::byteswap`.
Compiler optimization may replace these with instructions, but instruction
selection, constant-time execution and WCET are not promised. No allocation or
manual release is introduced. The retained Go emitter rejects the operation;
handwritten Go `math/bits` is used only as the independent test oracle.
