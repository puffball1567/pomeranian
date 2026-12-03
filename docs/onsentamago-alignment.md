# OnsenTamago Go compatibility alignment

OnsenTamago is the authoritative product target for Go-to-Nim compatibility.
The primary breadth denominator is OnsenTamago's
`implementedGoCompatibilityContracts` registry, which currently contains 82
independently tested Go-equivalent runtime contract groups.

The general Go 1.23 syntax catalog remains useful for finding parser and
lowering gaps, but it no longer determines implementation priority. Work is
prioritized by the OnsenTamago contract registry.

The product name is not part of the machine-readable schema. Coverage JSON uses
`upstreamCompatibility`; the canonical CLI accepts `-upstream-root` and
`-upstream-label`. `-onsentamago-root` remains only as a deprecated compatibility
alias. A future product rename therefore changes display/configuration metadata,
not compiler target profiles, contract indices, fixture names, or digest rules.

OnsenTamago keeps Go 1.23 as its minimum toolchain and tests the current Go
1.26 and Go 1.27 release families. Go-to-Nim accepts module `go` directives
from 1.23 through 1.27, passes the selected version to `go/types`, and records
the same semantics version in generated Nim and its profile report.

## Latest result

Date: 2026-09-07

Toolchain evidence on Linux AMD64:

| Go family | Tested toolchain | Go vet | Current evidence |
| --- | --- | --- | --- |
| Minimum | Go 1.23.5 | Pass | Pass |
| Current | Go 1.26.0 | Pass | Preceding full baseline passed except standalone LSan environment skip described below |
| Current | Go 1.27.1 | Pass | Affected freestanding, coverage, live registry, and static-analysis gates pass after the preceding full baseline; all five F2b direct-C fixtures have standalone LSan pass evidence |

OnsenTamago additionally tests Go 1.27 on Linux, macOS, and Windows, with the
race suite on Linux. Go-to-Nim does not yet claim that OS breadth: its current
native evidence is Linux AMD64.

| Status | Contracts | Meaning |
| --- | ---: | --- |
| Supported | 6 | The complete OnsenTamago contract is directly gated through Go-to-Nim |
| Partial | 27 | At least one contract component is implemented, but the full upstream behavior is not yet gated |
| Unsupported | 49 | No accepted mapping exists for the contract |
| **Implemented reach** | **33/82 = 40.2%** | Supported plus partial contracts |

KIR version 1 and Direct-C++ add a new post-checking backend path, including
portable generic/C++-template emission and a checked C++ intrinsic fallback.
They do not complete an additional full Kinmokusei Go-compatibility contract,
so the contract numerator and denominator remain unchanged.

The conservative fully-supported result is currently `6/82 = 7.3%`. Contract
4 covers duplicate private dependency types and methods, link-name isolation,
and placement-independent generated names. Contract 12 covers fixed-width and
named-type bitwise/shift operations, signed and oversized shifts, and dynamic
negative-shift failure. Contract 13 covers all compound operators,
increment/decrement, single evaluation of indexed targets, named-type updates,
normal integer division, and dynamic zero-division failure. Other broad
registry rows remain partial until every named behavior in the row is covered.

The upstream registry added contracts 75–81 for generic class static methods,
generic inheritance and virtual dispatch, generic aliases, interface type-set
constraints, JSON field/hierarchy behavior, and distinct native struct
definitions. They are classified as unsupported until direct Go-to-Nim
differential gates exist; overlapping non-generic struct support is not counted
as partial coverage of those broader contracts.

Contract 5 now includes P1 byte-slice `copy`: distinct backing storage, forward
and backward overlap, shorter source/destination, nil slices, returned counts,
discarded results, left-to-right exactly-once operand evaluation, and local
defined byte-slice and string types are independently gated against handwritten
Go. String sources preserve raw bytes including invalid UTF-8; slice sources
switch direction without temporary allocation. General element slices keep the
row partial.

The same built-in contract now directly gates `len(string)` as stored byte
length for empty, ASCII, multibyte UTF-8, invalid-byte, defined-type, and
once-evaluated inputs. The operation performs no decoding or allocation and has
a constant strict-target cost.

The same contract now covers byte-element, slice-spread, and string-spread `append` within
existing capacity and through backing growth, including nil/empty and defined
slices, multiple elements, forward/backward overlap, original descriptor
length, alias visibility/separation, and left-to-right evaluation. String
sources are copied as raw bytes, including invalid UTF-8. Broader element types
keep it partial.

Contract 6 now directly gates ordered `min` and `max` for fixed-width signed
and unsigned values, floating point, strings, and named integer types. The
independent Go/Nim fixture also pins NaN propagation, both signed-zero argument
orders, and left-to-right evaluation. P1 byte-slice and scalar-map `clear`
additionally pin local defined collection types, shared-backing alias
visibility, nil no-op behavior, and length/capacity preservation. The row
remains partial because broader element types and imported standard-library
named collections are not yet mapped.

The latest increment reran every non-LSan package gate with Go 1.23.5. Go
1.27.1 reran the affected freestanding equality, failure, and native-safety
gates, the fixed coverage-report regression, the live 82-contract registry
check, and `go vet` after its preceding full baseline; all five direct-C
fixtures have standalone LSan pass evidence. The Go 1.26
row retains its preceding full baseline. Other full runs can encounter a
silent standalone-LSan process crash; immediate targeted reruns of the same
artifacts identify the runner's `ptrace` limitation and skip. These rows
therefore do not claim a successful LSan leak scan for the remaining artifacts;
Valgrind remains their independent definite-leak gate.

Contract 7 covers package-level and directly bound noncapturing local functions
that shadow collection built-ins. Local literals lower to environment-free Nim
`nimcall` procedures; captures and general function values remain rejected
outside this contract.

Contract 42 covers fixed-width unsigned maximum values, conversion truncation,
wrapping arithmetic, bitwise operators, shifts at and above the type width,
parameter updates, ordering, compile-time overflow rejection, and dynamic
zero-division failure. Generated Nim uses explicit fixed-width literal suffixes
so `uint64` maximum values do not pass through Nim's default integer range.

Go rune literals lower to exact integer constants and have direct Go/Nim
evidence for escapes, non-ASCII values, `U+10FFFF`, defined types, and constant
arithmetic. Go `iota` declarations additionally have direct equality evidence
for sequential and repeated expressions, shifts, multiple names, accepted
defined integers, and declaration-local reset. Contract 72 is now partial:
OnsenTamago-shaped named `int8`, `int16`, and `uint16` types and typed constants
are directly gated for boundaries, conversions, switches, scalar-map keys,
ordering, and value-receiver methods. A same-module dependency also directly
gates imported enum-shaped types, constants, conversions, functions, value
methods, and map keys. Default machine-width `int`, generics, pointer methods,
external modules, and its broader linked-module matrix remain. Contract 54 is
partial: fixed-width signed/unsigned and defined
integer-to-string conversions produce one Go-compatible UTF-8 code point,
including `U+FFFD` replacement for negative, surrogate, and out-of-range
values. Local ordinary and defined byte slices also convert by copying the
visible raw-byte range, including invalid UTF-8, with Go-compatible source
isolation. Local ordinary and defined rune slices encode each value with Go's
replacement rule and the same copy isolation. Imported named-slice conversions
remain. Hosted dynamic conversion passes the native-safety matrix; strict
targets accept constant-folded integer forms but reject dynamic forms until
dedicated rune bounds and fixed-arena strings exist.

Contract 66 is now partial. `break Label` is directly Go/Nim gated when the
label names an enclosing `for`, fixed-array `range`, or expression `switch`.
`continue Label` is independently gated for enclosing `for` and fixed-array
`range`, including nested switch/range paths and exact outer-loop post
execution. `goto` and labels on other statements remain explicitly rejected.

Contract 8 now also includes byte-slice composite literals. Empty non-nil,
positional, keyed and implicit-index, zero-filled, defined-type, independent
backing, and source-order value evaluation cases are directly Go/Nim gated.
Other composite literal types and the remaining upstream array producers keep
the contract partial.

Contract 9 now includes raw-byte string indexing, two-index string slicing, and
two- and three-index byte slicing. Strings use raw byte offsets and preserve
invalid or partial UTF-8; indexing returns a byte rather than a character.
Full byte slices set length to `high-low` and capacity to `max-low` while
retaining the same ARC backing. Independent Go/Nim cases cover nil and defined
values, capacity-limited append growth, omitted bounds, exact operand
evaluation order, and ordered bounds failures. General element slices remain,
so the contract stays partial.

Contract 10 now has direct P1 overlap for byte-slice to fixed-array value and
pointer-view conversion. Ordinary and defined array targets, local defined
byte-slice sources, zero length, nil identity, copy isolation, mutable view
aliasing, ARC-backed view lifetime, and short-input panic are independently
Go/Nim gated. General element slices remain, so the contract is partial.

Contract 11 now includes exact UTF-8 string range, fixed-array, byte-slice, and byte-slice-backed
pointer-to-array range in addition to read-only scalar-map range. Separate P0
and P1 oracles distinguish array-value snapshots from live slice/pointer-view
reads, and pin one-time expression evaluation, slice-header length snapshots,
nil/zero-length/no-variable forms, break/continue behavior, and both `:=`
declaration and `=` assignment iteration variables. Exposed machine-`int`
indexes and broader element slices remain, so the contract is
partial.

The current partial overlap includes core scalar behavior, direct calls and
methods, same-module imports, fixed arrays, byte slices, scalar maps, selected
container built-ins, range over fixed arrays, byte slices, byte-backed array
pointers, and scalar maps, fixed-width bitwise and shift
operations, multiple results, mapped pointers, structs, and non-generic defined
types. Major remaining groups include interfaces, callbacks and closures,
type switches and unsupported expression-switch value forms, error/Result
propagation, general slices and maps, generics,
variadics, external modules, standard-library mappings, tasks, channels,
`select`, exceptions, cgo, and unsafe interop.

Contract 17 is now fully gated with scalar, fixed-array, nil-pointer, and
reference-identity switches: tag evaluation occurs once, case expressions
retain left-to-right short-circuit evaluation, expressionless and initialized
switches are mapped, `break` targets the innermost switch/loop correctly, and
`fallthrough` transfers to the lexically next clause even when `default` is in
the middle. Contract 69 retains direct scalar value-switch overlap: tag
evaluation occurs once, case expressions retain left-to-right short-circuit
evaluation and lexical fallthrough are gated, while its broader upstream
native-switch matrix keeps it conservatively partial.

Strict embedded targets may still reject an otherwise aligned hosted feature
when its memory, stack, or operation bound cannot be proven. Alignment defines
the observable semantic target; the embedded target profile defines whether a
particular deployment is admissible.

## Snapshot synchronization

The local alignment catalog stores one classification for every upstream
contract index and pins the SHA-256 digest of the ordered contract text. The
test suite fixes all 82 indices and status totals. An upstream addition,
removal, reorder, or wording change makes registry verification fail until the
alignment classifications are reviewed.

With sibling checkouts, run from the Go-to-Nim project root:

```sh
go run ./tools/coverage-report \
  -upstream-root=../onsentamago \
  -upstream-label=OnsenTamago
```

The report must print `OnsenTamago compatibility registry snapshot: verified`.
Use `-format=json` to inspect the status and current Go-to-Nim scope for each of
the 82 contract indices.

Promotion from partial to supported requires the complete upstream contract to
have a Go-to-Nim mapping, an independently handwritten Go oracle, generated-Nim
equality, boundary/failure cases, and applicable sanitizer and leak gates.
