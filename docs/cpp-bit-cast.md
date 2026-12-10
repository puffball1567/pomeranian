# Checked native bit-representation conversion

`bitCast<Target>(value)` preserves an operand's native object representation
while producing a new value of the target type:

```ts
function result(): int64 {
  let bytes = bitCast<[8]uint8>(int64(42));
  bytes[0] ^= uint8(255);
  return bitCast<int64>(bytes);
}
```

Supported types include signed and unsigned 8-, 16-, 32- and 64-bit integers,
`float32`, `float64`, and fixed `uint8` arrays of length 1, 2, 4 or 8.
Aliases are supported. The source and destination must have the same size.
A boolean source can expose its representation on targets with a unique
one-byte boolean representation. A boolean result requires a boolean source.
Byte literals in an array operand need an explicit `uint8` type.

The operand runs exactly once. The result is an independent value, not an alias
or pointer into the operand. C++ emission uses `std::bit_cast`; its size and
trivial-copyability checks also apply to the target toolchain's representation.
No pointer casts, raw allocation or user-managed release are introduced.

Byte order is native to the target. This operation is not portable serialization
and does not promise a fixed network/file byte order. For byte-order-independent
formats, use [explicit LE/BE byte conversion](cpp-byte-order.md), explicitly
arrange bytes or use shifts/masks. Ordinary integer casts
retain their existing numeric conversion semantics. Retained Go emission rejects
the KIR bit-cast operation rather than silently substituting a different layout.

Native parity tests compare floating-point bit patterns, individual bytes
and boolean representations with handwritten C++.
[Low-level C++ parity audit](cpp-parity-audit.md)
