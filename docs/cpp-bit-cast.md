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

Supported types are signed/unsigned 8/16/32/64-bit integers and fixed uint8 arrays
of length 1, 2, 4 or 8. Source and destination sizes must match. Aliases of these
types are accepted. Boolean, records, callbacks, pointers, nested arrays and other
array lengths are rejected. Byte literals in array operands need an explicit
uint8 type; this is not an implicit numeric conversion or byte-array coercion.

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

Native tests compare byte manipulation and 8/16/32/64-bit roundtrips with
independently written Go using the native byte order. This does not establish
cross-target compatibility or permission for arbitrary object reinterpretation.
