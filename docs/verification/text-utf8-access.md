# UTF-8 scalar access verification

Date: 2026-11-11.

`utf8CodePointAt` and `sliceUtf8CodePoints` accept zero-based int64
positions. Slicing uses a half-open range and accepts empty ranges at scalar
boundaries. Successful results require valid UTF-8 throughout the input.
Lookup returns a uint32 scalar and slicing copies the selected bytes into an
owning string. [API reference](../cpp-text-utf8.md)

Both operations reuse the strict scanner. It reports each completed scalar's
byte width, which lets the slice helper accumulate offsets in one pass. The
C++ emitter evaluates text and positions in order and uses the existing string
snapshot rule when a later operand may change the text's storage.

The Go comparison uses `utf8.ValidString` followed by `[]rune` indexing
and slicing. The matrix checks methods and typed `std/text` wrappers for
every two-byte input at positions 0 and 1, malformed multibyte sequences,
mixed scalar widths, NUL, U+FFFD, empty and reversed ranges, int64 extrema
and strings containing 65,536 scalars. Each comparison checks both success
flags, the exact scalar and every byte of the slice. The effect trace
compares the operand order for lookup, slicing and a discarded slice result.
The CLI example returns 42. [Example](../../examples/text-utf8-access.kirsrc)

KIR tests check the operand types, round-trip transport and expression
staging. The compiler corpus contains two valid graphs and fourteen invalid
source programs. Invalid inputs are compared against the ordinary compiler's
diagnostics and exit status 1.

Reproduce from the project root with a source-current Kenbi executable:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendTextUTF8(Access.*|Transport|Effects|Rejections)?$' -count=1 -v -timeout=25m
```


## Results

The focused batch passed in 641.627s. Clang O0 and O2 with UBSan, GCC with
UBSan, ASan with UBSan and full Valgrind compared all **140,373 rows** through
both source surfaces. The existing UTF-8 matrix also passed its **69,762
rows** and **1,112,064 scalar values** in 272 blocks. The effect trace
matched **12314123**, with a five-byte slice and scalar **128049**. The
CLI example returned 42.

Kenbi passed positive controls for ownership, bounds and initialization.
All **171 translation units** and **558 reported function-name entries**
had file scope on the three axes, zero findings and zero unsafe vouches.
The instrumented compiler passed all **16 graphs** under ASan/UBSan and
full Valgrind. The groups took 214.00s including the instrumented build
and 20.66s for Valgrind. Valgrind treated all leak kinds as errors. Three
LSan groups were skipped after the independent runtime control reported
ptrace incompatibility.

KIR contract and staging tests passed in 0.012s. Coverage reporting,
source compiler and source CLI tests passed. Scoped Go vet passed for
those packages and KIR.

The source inventory has 48 usable items, including two complete and 46
partial. The C++ low-level inventory has six complete, 22 partial and nine
pending items. The source-derived `std/text` inventory contains 28 exports
and the string method table contains 37 spellings.

## Provenance

The Linux amd64 run used Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go
1.26.10. Kenbi was built from 21 CLI source files at revision
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. Their contents matched the
current local checkout. The frontend snapshot matched all 305 C++
source and header files and the Clang executable hash. The backend
inventory covers the UTF-8 validation, scanner, access helpers,
expression emission and operand staging sources.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `a37a4db057a36557a110e032655c8778ab7d39ea8765933b4c8a6f94d4e29d9a` |
| Frontend source inventory | `1694b6bfa948c0dfe91627ea65afc04bbb6592663e54ed908561187e2eeadc68` |
| Ordinary frontend executable | `8d9dcff1e840d00a6d1378279fe308b36a88615e69c50ba12f055a6fe4ea3fec` |
| UTF-8 access backend source inventory | `cb5bb8b57e6f3e5bf8d70b6260f5b54ecde87d581f2caae54ceecda88a8e5cd5` |

## Temporary files

The run removed 3,230 task-owned files totaling 250,397,729 bytes, including
the checker build, frontend snapshot, Go cache and logs. The test harness
cleaned its generated native programs and per-test directories.
