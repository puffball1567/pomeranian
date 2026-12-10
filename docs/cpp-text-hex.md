# Checked hexadecimal byte conversion

Byte strings provide `encodeHex()` and `decodeHex()`. Both return an
automatically owned `{ok: boolean, value: string}` record. The same operations
are exported as `encodeHex(value)` and `decodeHex(value)` from `std/text`.

```ts
import {decodeHex} from "std/text"

function result(): int64 {
  const encoded = "A\0\xff".encodeHex()
  assert(encoded.ok && encoded.value == "4100ff")
  const decoded = decodeHex("4100FF")
  assert(decoded.ok && decoded.value == "A\0\xff")
  const invalid = "41g0".decodeHex()
  assert(!invalid.ok && invalid.value == "")
  return 42
}
```

See the [runnable example](../examples/text-hex.kirsrc).

## Exact contracts

Encoding writes two lowercase ASCII hexadecimal digits for every source byte,
including NUL and invalid UTF-8. Encoded length must fit both the native string
capacity and the signed int64 string-length contract. Otherwise encoding returns
`{ok: false, value: ""}` before multiplying the length or allocating output.

Decoding accepts an even number of ASCII `0`–`9`, `a`–`f` or `A`–`F` bytes.
It accepts mixed case and preserves decoded bytes exactly. Odd length, invalid
characters, whitespace, signs and `0x` prefixes fail. No Unicode normalization,
locale conversion or implicit trimming occurs. The complete input is checked
before allocating the output; a failure returns an empty value, never a valid
prefix. Empty input succeeds in both directions.

| Expression | Result |
| --- | --- |
| `"".encodeHex()` | `{ok: true, value: ""}` |
| `"".decodeHex()` | `{ok: true, value: ""}` |
| `"fF00".decodeHex()` | `{ok: true, value: "\xff\0"}` |
| `"abc".decodeHex()` | `{ok: false, value: ""}` |
| `"00ffGG".decodeHex()` | `{ok: false, value: ""}` |

Encoding and decoding require the hosted profile. The checked result covers
format and representable-length failures, not allocator exhaustion. Existing
hosted allocation-failure behavior is unchanged. The API does not promise
bounded heap use or permit allocating strings in the freestanding core.

## Evaluation, storage and lookup

Receivers run once. Method chains preserve temporary lifetimes and independent
owning results. The records can be stored in supported arrays and Maps, passed
through callbacks and copied under the existing value bounds. The `std/text`
functions are ordinary source functions, supporting imported aliases and typed
function references; they delegate to the same checked conversion operations.

Literal method selectors such as `text["decodeHex"]()` follow the same checks as
dot syntax. Declared extensions retain priority and their existing diagnostics.
Private extensions in another module do not intercept a caller's builtin method.
Builtin saved references, optional builtin calls, explicit builtin type arguments
and explicit runtime arguments are rejected. See
[collection lookup](cpp-collection-methods.md#lookup-and-evaluation).

## Implementation and evidence

Two KIR operations independently validate input/result shapes, arity and
metadata. C++ performs linear byte processing with one sized output string;
there is no repeated string concatenation or runtime method table. The helper
is emitted only for modules containing conversion operations. This describes
the implementation, not a measured throughput claim.

The focused native tests compare full byte results and success flags with
handwritten Go code using `encoding/hex`, including every possible two-byte
decoder input. Separate checks cover late invalid characters, long owning
strings, method/standard-module surfaces, callbacks, effect order, libraries
and C ABI wrappers. Compiler memory checks include accepted and rejected
module graphs. Executed checks and environment-specific skips are recorded in
[compiler verification](koichiro-compiler-verification.md).
