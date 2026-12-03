# Checked byte-string repetition and padding

Byte strings provide three direct methods. `std/text` exports the same
operations as named functions with the input string as the first argument.

| Method | Result on success |
| --- | --- |
| `value.repeatBytes(count, maxBytes)` | `count` copies of the input. |
| `value.padStartBytes(width, pattern, maxBytes)` | The input preceded by enough padding bytes to reach `width`. |
| `value.padEndBytes(width, pattern, maxBytes)` | The input followed by enough padding bytes to reach `width`. |

```ts
import { repeatBytes } from "std/text"

const repeated = repeatBytes("ha", 3, 6)        // {ok: true, value: "hahaha"}
const padded = "42".padStartBytes(5, "ab", 5)  // {ok: true, value: "aba42"}
const rejected = "42".padEndBytes(5, "0", 4)  // {ok: false, value: ""}
```

Counts, widths, and limits are nonnegative `int64` values. Padding uses as
many full pattern copies as fit and then the appropriate pattern prefix.
A width at or below the input length returns a copy of the input, provided
it fits the limit. If growth is needed, the pattern must contain at least one
byte. A zero repeat count or an empty repeat input produces an empty string.

Results have type `{ok: boolean, value: string}`. Negative operands, a final
length above `maxBytes` or the native string limit, and empty padding patterns
that would need to grow the string return `{ok: false, value: ""}`. The repeat
implementation checks the quotient before multiplying. Padding checks the
final length before reserving result storage. Embedded NUL and arbitrary bytes
are preserved, and a truncated pattern prefix may end within a UTF-8 sequence.

The receiver and arguments evaluate once in source order, including on a
failed length check. The limit applies to the returned byte count. The
operations use hosted string storage, with ordinary allocation behavior
for argument evaluation and allocation exhaustion. See the
[verification record](verification/text-sizing.md).
