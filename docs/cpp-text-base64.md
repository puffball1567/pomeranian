# Checked Base64 byte conversion

Byte strings expose four conversion methods. The same names are exported as
ordinary functions from `std/text`. Every operation returns an automatically
owned `{ok: boolean, value: string}` record.

| Method | Alphabet | Padding |
| --- | --- | --- |
| `encodeBase64()` | `A`–`Z`, `a`–`z`, `0`–`9`, `+`, `/` | Writes `=` where required. |
| `decodeBase64()` | Standard alphabet above | Requires exactly the canonical padding. |
| `encodeBase64Url()` | `A`–`Z`, `a`–`z`, `0`–`9`, `-`, `_` | Writes no padding. |
| `decodeBase64Url()` | URL alphabet above | Rejects padding. |

```ts
import {encodeBase64, decodeBase64Url} from "std/text"

function result(): int64 {
  const standard = encodeBase64("\xff")
  assert(standard.ok && standard.value == "/w==")
  const url = "\xff".encodeBase64Url()
  assert(url.ok && url.value == "_w")
  const decoded = decodeBase64Url(url.value)
  assert(decoded.ok && decoded.value == "\xff")
  assert(!"Zh==".decodeBase64().ok)
  return 42
}
```

See the [runnable example](../examples/text-base64.kirsrc).

## Strict byte contracts

Encoding preserves every source byte, including NUL and invalid UTF-8.
Standard output has length `4 * ceil(n / 3)`; unpadded URL output omits the
unused final one or two padding characters. The implementation derives length
from the quotient and remainder, checking native string capacity and the int64
length contract before multiplication, addition or output allocation. An
unrepresentable result returns `{ok: false, value: ""}`.

Decoding checks the whole input before allocating a payload. Standard input
must have a length divisible by four, with zero, one or two final `=` characters
as appropriate. URL input must contain no `=` and cannot have a length whose
remainder modulo four is one. Both decoders reject whitespace, CR/LF, NUL,
non-ASCII bytes, the other alphabet's special characters, embedded padding,
excess padding and nonzero unused tail bits.

For example, `"Zg=="` is canonical standard encoding of `"f"`, and `"Zg"` is
its unpadded URL encoding. `"Zh=="` and `"Zh"` have nonzero unused bits and are
rejected by their respective decoders. Uppercase and lowercase letters denote
different sextets; no case folding or implicit trimming occurs.

Every failed conversion returns an empty value, never a partially decoded
prefix. Empty input succeeds in all four operations. Checked results cover
format and representable-length errors, not allocator exhaustion; hosted
allocation-failure behavior is unchanged. These allocating APIs are rejected
by the freestanding source profile and do not imply a bounded heap guarantee.

## Composition and evaluation

Receivers run once and temporary input storage remains alive throughout the
conversion. Results own independent bytes and use existing automatic cleanup.
Checked records can be stored in supported arrays/Maps, returned and passed
through callbacks or checked generic value copies. Standard-module functions
support imported aliases and typed function references; they delegate to the
same native conversion operations as the methods.

Literal selectors such as `text["decodeBase64"]()` use the same checks as dot
syntax. Declared extensions retain priority; private extensions in another
module do not intercept the caller's builtin method. Saved builtin references,
optional builtin calls, explicit builtin type arguments and explicit runtime
arguments are rejected. See [collection lookup](cpp-collection-methods.md#lookup-and-evaluation).

## Implementation and evidence

Four KIR operations independently validate argument/result types, arity and
metadata. C++ performs linear byte processing with one sized output string;
no repeated string concatenation, runtime method table or manual memory API is
added. Decoder accumulator arithmetic is unsigned; output sizes are derived
without overflowing length multiplication. Helpers are emitted only for
modules using these operations. These are implementation properties, not
measured throughput or constant-time cryptographic guarantees.

The focused native tests compare full values with handwritten Go code using
strict `encoding/base64` decoders. The Go reference explicitly rejects CR/LF,
which those decoders otherwise ignore, and clears partial output on every
failure to match the documented API. Tests cover all 65,536 two-byte payloads,
all 4,096 two-sextet tails in each alphabet, additional three-sextet tails,
binary/long values, invalid characters/padding, callbacks and ordered effects,
separate C++ clients and C ABI wrappers. Compiler-self memory checks include
accepted and rejected modules. See [executed verification](koichiro-compiler-verification.md)
and [hexadecimal conversion](cpp-text-hex.md).
