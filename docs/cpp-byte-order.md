# Explicit integer byte order

Four operations encode or decode fixed-width integer values without depending
on host byte order:

```ts
function result(): int64 {
  const bytes = toBytesBE(uint32(0x12345678));
  const value = fromBytesBE<uint32>(bytes);
  return int64(value);
}
```

`toBytesLE(value)` and `toBytesBE(value)` produce a fixed uint8 array whose length
is the integer width divided by eight. `fromBytesLE<Integer>(bytes)` and
`fromBytesBE<Integer>(bytes)` require exactly that number of uint8 elements.
Both signed and unsigned 8/16/32/64-bit integers are supported. Signed values use
their two's-complement bit representation, including minimum values. Boolean,
records, pointers, dynamic buffers and wrong-sized or non-uint8 arrays are
rejected; decoding does not truncate, extend or consume a prefix implicitly.

LE stores the least-significant byte first; BE stores it last. For the example,
BE is `[0x12, 0x34, 0x56, 0x78]` and LE is its reverse. Decode and encode may be
composed in either order, including deliberate byte reversal by mixing orders.
Each operand is evaluated once; arrays are independent value copies. No pointer
cast, raw allocation, alias or user-managed release is introduced.

The KIR operations are distinct from native `bitCast`. C++ emission assembles
bytes with bounded unsigned shifts and uses the existing checked integer
conversion semantics. The retained Go emitter rejects the operations; handwritten
Go using encoding/binary supplies independent native-test references.

These operations define integer byte encoding, not a complete serialization
format: callers still choose field order, framing, validation and buffer layout.
They neither expose a record's padding nor change its native C++ layout.

All four operations also support [module constant evaluation](cpp-byte-constants.md)
and pure array-builder bounds, with the same exact-width and byte-order rules.
