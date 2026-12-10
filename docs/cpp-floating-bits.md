# Floating bit patterns and native layout

`bitCast<T>(value)` now accepts `float32` and `float64`, alongside existing
fixed-width integers and fixed `uint8` arrays. Source and target must have the
same byte width. This is representation transport, not a numeric conversion:

```ts
function decode(bits: uint64): float64 {
  return bitCast<float64>(bits)
}

function encode(value: float64): uint64 {
  return bitCast<uint64>(value)
}
```

The backend emits `std::bit_cast`, not pointer punning, a union or a numeric
cast. Booleans, arbitrary records/owners, complex values and differently sized
values remain rejected. In particular `bitCast<float32>(float64Value)` is not a
way to narrow a floating value; use the documented `float32(value)` conversion.
No allocator, reference count, manual release or reference escape is introduced.

Runtime construction from explicit IEEE integer patterns can represent zeros,
infinities and NaNs without adding source NaN/Infinity literals. Existing
floating arithmetic, constants and conversion rules are unchanged. Ordinary
numeric operations can change or canonicalize NaNs; this API does not promise
payload preservation across arbitrary arithmetic, foreign implementations,
changed floating environments or untested target ABIs. Native tests exercise
bit transport, copies and the supported native interfaces on the host toolchain
under its default nontrapping floating-point environment.

## Bytes and wire order

`bitCast<[8]uint8>(value)` for a `float64`, and the four-byte counterpart for
`float32`, expose native representation order. That is not a portable wire
encoding. Use explicit integer-bit transport when an endian format is required:

```ts
function encodeLE(value: float64): [8]uint8 {
  return toBytesLE(bitCast<uint64>(value))
}

function decodeLE(bytes: [8]uint8): float64 {
  return bitCast<float64>(fromBytesLE<uint64>(bytes))
}
```

`toBytesLE`/`toBytesBE` and their decoders remain integer-only. They do not
silently adopt floating conversion or NaN-normalization semantics.
Native-layout `bitCast` remains a runtime operation in this source profile,
not a new module-constant folding engine.

## Layout queries

`sizeOf<T>()`, `alignOf<T>()` and checked nested `offsetOf<T>(field.path)` now
accept floating values, fixed arrays of them and structural value records
containing them. Existing `staticAssert` target-layout checks compose:

```ts
type Sample = { value: float64; weight: float32 }

function layout(): int64 {
  staticAssert(sizeOf<float32>() == 4 && sizeOf<float64>() == 8)
  return sizeOf<Sample>() + alignOf<Sample>() + offsetOf<Sample>(weight)
}
```

These query generated C++ value layout. They do not certify a foreign C/C++ ABI,
packed layout, serialized size, total allocation budget or Go/C++ layout parity
on every platform. The target compiler supplies alignment and offsets. Even a
type-only floating query retains the IEEE/fast-math profile checks. Floating
freestanding and cross-target environment contracts remain separate work;
adding a layout query is not permission to bypass a target restriction.

Source, library/client, byte-order and compiler-memory results are recorded in
[compiler verification](koichiro-compiler-verification.md).
