# UTF-8 splitting verification

Run date 2026-11-11.

`splitUtf8` and `splitNUtf8` validate the full text and separator and return
checked owning string arrays. An empty separator splits at scalar boundaries.
Nonempty separators match exact scalar sequences from left to right and
preserve leading, adjacent and trailing empty fields. A positive int64 limit
keeps the remaining text in the last field. A zero limit returns an empty
array after validation. [API reference](../cpp-text-utf8.md)

The backend reuses the byte delimiter helper for valid nonempty separators
because UTF-8 preserves scalar boundaries in exact byte matches. For empty
separators, the strict scanner counts scalars before output allocation and
provides the byte width of each field. It reserves only the number of fields
allowed by the limit. KIR staging snapshots the text and separator when a
later operand can affect their storage.

The independent Go model validates both operands with `utf8.ValidString`
and computes fields with `strings.Split` and `strings.SplitN`. It compares
status flags, array lengths and every field byte through methods and typed
`std/text` function values. The matrix covers every two-byte input, mixed
scalar widths, embedded NUL, empty fields, overlapping delimiter candidates,
malformed input in both positions, int64 extrema and long inputs. The
evaluation trace covers an observed split and a discarded split. The CLI
example checks that fields survive reassignment of the input string.
[Example](../../examples/text-utf8-split.kirsrc)

Run the split suite with a source-current Kenbi executable.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendTextUTF8Split.*$' \
  -count=1 -v -timeout=25m
```

The regression workload covers the existing text module, UTF-8 search and
transport. It runs the text module's transport, rejection, matrix, composition
and library groups. The split suite separately instruments the compiler's
normal and rejection paths.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TextUTF8(Search|SearchRejections|Transport)|StandardText)$' \
  -skip '^TestCPPFrontendStandardText$/^CompilerMemory$' -count=1 -v -timeout=25m
```

## Results

The corrected split suite passed in **349.720s**. All **74,927 rows** matched
Go for unlimited and bounded splitting through both source surfaces.
Clang O0 and O2 with UBSan, GCC with UBSan, ASan/UBSan and full Valgrind
passed. The evaluation trace matched **123123** with two fields and a
five-byte final field. The CLI example returned **42**.

Kenbi's ownership, bounds and initialization positive controls passed
before compilation. All **171 translation units** and **558 reported
function-name entries** had file-wide scope on the three axes, zero
findings and zero unsafe vouches.

The instrumented compiler passed **14 graphs**, including two valid
modules and 12 normal source rejections. Both ASan/UBSan and full
Valgrind matched the ordinary compiler's KIR or diagnostics and exit
status. The ASan group took **210.96s**, including its instrumented
compiler build. Valgrind took **17.66s** and treated all leak kinds as
errors.

The separate regression batch passed in **139.362s**. It covered the
384-row byte-text matrix, composition, C and C++ library clients,
201,067 UTF-8 search rows, search rejections and KIR transport.
Six LSan groups across the two accepted batches were skipped after
independent runtime controls reported ptrace incompatibility.

Initial invocations found a stale standard-library declaration-count
assertion and a split fixture using unsupported dynamic-array indexing.
The transport assertions now verify required declaration names and
declaration uniqueness. The effect fixture uses checked `arrayRead`.
The pass counts above refer to the corrected suites.

KIR text and byte-order tests passed in **0.030s**. Coverage-report,
source compiler and source CLI tests passed. Scoped Go vet passed for
KIR and those three packages. Package-wide frontend-test vet reports
three existing findings in the destructuring and constant-expression
oracles, covering one self-assignment and two large-shift checks.

## Inventory

The source plan contains **48 usable goals**, including two complete and
46 partial. The selected C++ low-level inventory contains **six complete,
22 partial and nine pending** goals. The managed inventory contains
18 partial families. The text module now exports **32 functions**, and the
collection method table has **41 string spellings**.
[Source plan](../cpp-source-progress.md) · [Correspondence](../cpp-hakuryu-correspondence.md)

## Provenance

The Linux amd64 run used Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and
Go 1.26.10. The checker was built from the current local Kenbi sources at
revision `c279cdab9655a1dff90b8cf203672fbb55fdb204`, including its local
package manifest changes. All 21 copied checker files matched the checkout.
The ordinary frontend snapshot matched all 305 C++ source and header files
and the Clang executable hash.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Checker executable | `397d38595257a9224b4ecbd2327182e775aa4b4990c3afc324808fdeb5c6c295` |
| Frontend source inventory | `dbbfdb7cbba05d881c67b9ac877a0411838d811134a1666bd33b06cbf56c1919` |
| Ordinary frontend executable | `cb313568256bcec7dedb7ebdcdcb23c3a80709708803b0b7dc7eebaf03be2ad0` |
| UTF-8 split backend inventory | `4f50d32527bb3324e60d61f9e14eb1f07d6a3fc3de8a194bd74dd4a5cbe01cc1` |

## Temporary files

The run removed 3,364 task-owned files totaling 419,936,025 bytes, including
the checker build, frontend snapshot, Go cache and logs. Test helpers
cleaned their generated native programs and per-test directories.
