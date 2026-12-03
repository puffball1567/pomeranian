# Console input and output

`std/console` is available in hosted Pomeranian executables and libraries.
It uses the process's standard streams. Import functions directly or use a
namespace import.

```ts
import * as console from "std/console"
import { print, println } from "std/console"

function main(): void {
  print("Hello, ")
  println("世界")
  console.log("Ready")
  console.warn("Using local settings")
}
```

| Function | Stream | Adds a newline |
| --- | --- | --- |
| `print(text)` | stdout | No |
| `println(text)`, `log(text)` | stdout | Yes |
| `warn(text)`, `error(text)` | stderr | Yes |

Direct calls accept 1–64 arguments and can mix strings, booleans, and
fixed-width integers and floats.

```ts
console.log("Items:", 42, "complete:", true)
console.warn("Threshold:", 0.75 as float32)
```

The functions write one ASCII space between arguments. Strings retain their
exact bytes, including embedded NUL bytes, and percent signs remain literal.
Booleans print as `true` or `false`, and integers print in decimal. Floating
values use locale-independent, shortest round-trip general decimal formatting
at the input width. Special values print as `-0`, `inf`, `-inf`, and `nan`.
The line functions append one LF byte even to an empty string or a string
that already ends with LF. Saved function references keep the one-string
signature `(text: string) => boolean`.

Arguments evaluate once from left to right before the first write. The result
is `true` when the C standard stream has accepted all bytes for the call.
A short write or failed newline write yields `false`. A failed
write can leave a partial message, and an accepted buffered write may still
fail when the stream flushes. Call `console.flush()` for stdout or
`console.flushError()` for stderr to flush the selected stream. Each takes
zero arguments and returns whether the flush succeeded.
Use [`formatInteger`](cpp-strings.md) to choose an integer base other than 10.

## Reading stdin

```ts
import * as console from "std/console"

function main(): void {
  console.print("Name: ")
  if (!console.flush()) { return }
  const line = console.readLine()
  if (line.ok) { console.log("Hello, " + line.value) }
}
```

- `readByte()` returns `{ok, eof, value: uint8}`. A successful read returns a
  byte in the range 0 through 255. Read `value` when `ok` is true.
- `readLine(maxBytes = 4096)` returns `{ok, eof, tooLong, value: string}`.
  LF ends the line and is consumed. The returned bytes preserve CR, NUL,
  and byte sequences that are invalid UTF-8. An empty line succeeds with an
  empty string. A final line without LF also succeeds if it contains bytes
  within the limit.

For `readByte` and `readLine`, `eof` is true when the stream ends before any bytes can be
read for that call. `ok` is false at EOF and on failure. If a line is too long,
`readLine` consumes its remaining bytes through LF or EOF and returns
`tooLong: true` with an empty value. A zero limit accepts an empty line.
An invalid limit fails without consuming input. A stream error, invalid
limit, or storage failure returns all flags false and the type's zero value.
A stream error can occur after consuming part of a line. The limit bounds
the number of bytes retained for a line. Reading or discarding input can
wait for more bytes.

## Binary streams

- `readBytes(maxBytes: int64)` reads up to the requested byte count from stdin.
  It returns `{ok, eof, value: Array<uint8>}`. A short read at clean EOF
  succeeds if it returned bytes. The next positive request reports EOF with
  an empty value. A zero request succeeds with an empty value and does no I/O.
- A negative or unrepresentable count fails before reading. If the stream
  fails or storage allocation fails after bytes were read, the call returns
  those bytes with both flags false. The buffer grows in blocks as input is
  read. The call can wait until the requested count, EOF, or a stream error.
- `writeBytes(bytes)` writes to stdout and `writeErrorBytes(bytes)` writes to
  stderr. Both accept `Array<uint8>` and return `{ok, written: int64}`.
  `written` counts bytes accepted by the stream, including a partial write
  when `ok` is false. An empty input succeeds with zero bytes written.
  Buffered writes can still fail on a later flush.

These operations preserve raw bytes. A newline, CR, or NUL is part of the
binary payload.

## Reading all of stdin

```ts
import * as console from "std/console"

function main(): void {
  const input = console.readAllText(65536)
  if (input.ok) {
    console.print(input.value)
  } else if (input.tooLong) {
    console.error("Input exceeds 64 KiB")
  } else {
    console.error("Could not read stdin")
  }
}
```

`readAllBytes(maxBytes = 1048576)` and `readAllText(maxBytes = 1048576)`
return `{ok, tooLong, value}`. The value owns an `Array<uint8>` or a `string`,
respectively. Both preserve bytes exactly, including embedded NUL, newlines,
and invalid UTF-8. Clean EOF within the limit succeeds, including empty input
and an exact fit. A zero limit succeeds only on empty input.

When the input exceeds the limit, the call consumes one extra byte to detect
overflow, returns `tooLong: true` with an empty value, and leaves the rest of
the stream unread. Negative or unrepresentable limits fail without consuming
input. An I/O or buffer allocation failure returns both flags false and an
empty value. An I/O failure can occur after part of the stream has been
consumed. The call can wait until EOF, overflow or an error, so use
`readBytes` when processing input incrementally.

`main(): void` exits with status 0 on normal return. Its output comes from the
program's writes. The `result()` entry convention prints a scalar result.
Console operations use hosted streams and are outside the freestanding and
task-worker profiles.

See the [write verification](verification/standard-console.md),
[console entry and flush verification](verification/console-main.md),
[input verification](verification/console-input.md),
[binary I/O verification](verification/console-bytes.md),
[whole-stream verification](verification/console-read-all.md), and
[mixed-value verification](verification/console-values.md).
