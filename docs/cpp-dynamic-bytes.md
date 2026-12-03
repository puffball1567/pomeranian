# Owning string and byte-array conversion

`stringToBytes(text)` copies every byte into an automatically owned
`Array<uint8>`. `stringFromBytes(bytes)` accepts either an owning `Array<uint8>`
or a fixed `[N]uint8` array and returns an independent owning byte string.
Runtime-sized data needs no compile-time extent:

```ts
function result(): int64 {
  const text = "Hello\0🐱"
  const bytes = stringToBytes(text)
  const restored = stringFromBytes(bytes)
  let changed = bytes
  changed = arrayWrite(changed, 0, uint8(42)).value
  if (restored != text || arrayRead(bytes, 0).value != uint8(72)) { return -1 }
  return int64(arrayRead(changed, 0).value)
}
```

The [runnable example](../examples/dynamic-string-bytes.kirsrc) returns 42.

## Byte semantics and types

Conversions preserve all 256 byte values, including NUL and invalid UTF-8.
They neither decode Unicode nor use a terminating zero. An empty input produces
an empty owning result. There is no implicit conversion from integer arrays of
another width or signedness. Use an explicitly typed `Array<uint8>` for an
empty array; an untyped empty literal supplies no element type.

The existing `stringToBytes<N>(text)` spelling still returns `[N]uint8` and
requires its exact byte length. Omitting `<N>` always returns `Array<uint8>`;
a fixed-array annotation does not change that choice. The fixed-array extent
limit remains 4096, while owning conversions retain the full runtime length.
This does not introduce dynamically sized fixed arrays or a general byte cast.

Private functions, local arrows, class helpers, module imports/reexports,
collection callbacks and records use ordinary exact value types. Scalar Box
observations can contribute bytes without changing supported owner payloads. A generic array identity can forward already concrete byte
storage; an arbitrary integer-constrained type is not assumed to be `uint8`.
Allocating module constants and freestanding conversions remain rejected.
Native public buffer signatures are unchanged; concrete supported wrappers can
keep dynamic conversions private.

## Evaluation and storage

A conversion evaluates its source exactly once, including when the result is
discarded. The generated C++ stages the source for the conversion's duration,
reserves the destination and traverses its bytes once. Empty inputs require no
null data-pointer arithmetic or dereference. The result owns its storage;
changes to the source, a copied array, a converted string or an owning container
do not mutate the other values. No escaping view or manual release is exposed.

This uses existing `string-from-bytes` and `string-to-bytes` KIR operations with
additional accepted storage shapes. KIR independently checks the exact types,
metadata and hosted memory policy. Generated code retains ordinary value/RAII
cleanup, with no new allocator policy, garbage collector or runtime reference
counter. Allocation/copy cost is linear in byte length; this is not a zero-copy
or bounded-allocation API. Go output remains unavailable for these hosted values.

[Byte conversion methods and std/text functions](cpp-byte-api.md) also expose
these operations through direct chains and ordinary callback/function values.

See the [verification report](verification/dynamic-bytes.md) for full-byte Go
comparisons, native/compiler memory checks and the measured progress scope.
