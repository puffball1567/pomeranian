# Byte conversions in constant expressions

Six operations support module constant initializers and pure array-builder bounds:
`stringFromBytes`, `stringToBytes<N>`, `toBytesLE`, `toBytesBE`, `fromBytesLE<T>`
and `fromBytesBE<T>`. Their types and results match the runtime operations.

```ts
type Packet = [SIZE]uint8;
const SIZE: int64 = len(TEXT);
const TEXT: string = "A\0\xffZ";
const HEADER: Packet = stringToBytes<SIZE>(TEXT);
const WORD: uint32 = fromBytesBE<uint32>(HEADER);
const MATCH: boolean = stringFromBytes(toBytesBE(WORD)) == TEXT;
function result(): int64 {
  staticAssert(MATCH);
  return int64(WORD);
}
```

String conversion preserves all bytes, including NUL, non-UTF-8 bytes and
multibyte text. `N` is an exact byte count, not a capacity or character count;
conversion never truncates, pads or adds terminators. Empty arrays/strings are
supported. Byte arrays retain the 4096-element limit. Existing string and
aggregate budgets apply to intermediates before a later conversion discards them.

Integer conversions cover signed/unsigned 8/16/32/64-bit types. Decoding requires
exactly width/8 uint8 elements. Signed values use two's-complement bits. Bounded
unsigned shifts avoid host-byte-order dependencies and signed overflow.
Native-layout `bitCast` remains excluded from constant evaluation.

Forward references, named lengths, aliases and projections use the shared
resolver. Unknown dependencies, cycles, runtime calls and invalid types are
rejected even in dormant branches. Evaluation remains lazy: an unselected,
well-typed length mismatch is not executed. Byte-derived integers can supply
`repeat`/`slice` bounds and `flat` depth; arbitrary compile-time calls remain
unsupported.

No runtime global storage is introduced. If no string survives into runtime
code, freestanding output needs no hosted string runtime. Retained arrays still
require normal profile capacity opt-ins.

Tests compare 128 integer-endian expressions and 21 string/array expressions
with runtime operations and handwritten Go, including all 256 byte values,
width extrema, 4096-byte results, rejected growth, copies and freestanding use.
Memory checks and executed results appear in
[compiler verification](koichiro-compiler-verification.md).
