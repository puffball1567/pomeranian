# Strict UTF-8 verification

Date: 2026-11-11.

This records the [explicit UTF-8 APIs](../cpp-text-utf8.md). Four checked KIR
operations connect source methods and std/text wrappers to the C++ backend.
Strict scalar validation rejects malformed input before output allocation.
Decoding reserves the exact scalar count and encoding reserves exact bytes
with checked capacity arithmetic. One read-only operand is staged once with a
local const reference; results remain independent owning values. Byte semantics,
ASCII behavior and memory/ABI profiles are unchanged.

## Independent Go model and corpus

The model uses Go `unicode/utf8`: `ValidString`, `DecodeRuneInString`,
`RuneCountInString`, `ValidRune` and `AppendRune`. Validation precedes decoding
and encoding wrappers, so invalid inputs expose no partial value. Expected
results are built from independent input fixtures; they do not parse generated
C++ or derive outputs from KIR. The model accepts literal U+FFFD and noncharacters
as valid data and rejects invalid code points before any narrowing to Go rune.

The main matrix contains **69,762 byte-string/code-point rows**, each evaluated
through both method and std/text surfaces. It includes **all 65,536 two-byte
strings**, the complete second-byte range for selected three/four-byte leaders,
all **2,048 surrogate code points**, out-of-range uint32 values, truncated
prefixes, overlong/surrogate/out-of-range encodings, embedded NUL, literal U+FFFD,
multibyte payloads and valid long strings of 4,095/4,096/4,097/65,536 cat scalars.
Each surface compares all seven fields: validity, count status/count, decode
status/full code-point array and encode status/full byte string.

A second mode compares **every one of the 1,112,064 Unicode scalar values** in
**272 complete blocks**. Encoding, decoding and counting compare three status
flags, the exact count, all encoded bytes and every decoded uint32 value.
No checksum, output prefix or sampled element stands in for full comparison.
All scalar values include NUL, BOM, noncharacters, unassigned points and U+FFFD;
only the surrogate range is omitted. These observations establish the finite
codec corpus, not all Unicode algorithms or a language coverage percentage.

Composition covers fixed/owning uint32 arrays, zero length, typed/contextual
literals, complete function-value annotations, source diamonds, nested owning
records, generic value copies, independent result mutation, callback mapping,
invalid-after-prefix output and unchanged byte length. A handwritten Go effect
trace checks receiver factories and discarded results exactly once, comparing
trace **111212**, decoded/count values **2/2**, validity **1** and encoded byte
length **5**. The CLI example returns 42. Separate C++/C clients compare full
owning strings and C byte lengths for thirteen signed int64 inputs, including
both extremes and invalid uint32 encodings behind public scalar signatures.

Twenty-three invalid source programs cover wrong operand widths/kinds, arity,
explicit type arguments, stored/optional builtin calls and wrong result types.
Invalid sources must produce no C++ and exit normally with status 1. They are
never compiled as native programs. The compiler memory corpus contains **26
graphs**: the valid source/module matrix, composition and effect programs plus
all 23 normal rejections. KIR tests reject malformed metadata/arity/types and
check canonical transport, conditional helper emission and single operand
staging without an extra owning snapshot. The std/text inventory independently
checks all **26** source-derived export names.

## Verification policy

A fresh current-source Kenbi must pass before C++ compilation. Static-only
positive controls detect double free, unchecked indexing and uninitialized
reads. Ownership, bounds and initialization are file-wide for each frontend and
integration unit, with no findings or unsafe vouches. Scope counts are not
allocation counts or unrestricted proofs of memory safety.

Generated programs use selected Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan and
full Valgrind checks. Compiler checks compare exact ordinary KIR/diagnostics
under ASan/UBSan and full Valgrind. All leak kinds are enabled and treated as
errors. ASan integrated leak detection is disabled; LSan receives credit only
when an independent runtime control succeeds. No intentional native crash,
concurrent workload or TSan result is added.

## Executed results

Accepted results span focused groups. An initial fixture used a reserved source
identifier and was corrected. The first large matrix then matched every result
but full Valgrind reported retained C++ stream buffers after its harness disabled
stdio synchronization. The harness now retains default stream ownership; no leak
kind, suppression or checker condition was relaxed. The final complete matrix
passes all five executed modes. The earlier grouped invocation is not counted
as an all-pass package result.

| Group | Accepted result |
| --- | --- |
| Complete byte/point/scalar matrix | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan and full Valgrind pass; group 45.41s, invocation 136.663s including the fresh static gate |
| Owning copies, fixed arrays and callback composition | All five executed modes pass; 9.78s |
| Independent Go effect trace | All five executed modes pass; 6.96s |
| CLI example | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 6.66s |
| Separate C++/C string/scalar clients | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 10.40s |
| Canonical source/KIR transport | All three valid graphs pass; 0.14s |
| Rejected sources | All 23 reject normally without C++ output; 0.06s |
| Compiler ASan/UBSan | All 26 graphs match ordinary KIR/diagnostics; 218.51s including a fresh instrumented build |
| Compiler full Valgrind | All 26 graphs match ordinary KIR/diagnostics; 44.10s |
| KIR contract/staging/helper-scope tests | Pass; 0.010s |
| Progress/evidence/generated-document and source-driver tests | Pass; reporting 20.066s |
| Scoped Go vet | Pass for KIR, reporting and source drivers |

All accepted native memory checks report no errors. Invalid source graphs exit
normally with status 1. Four accepted LSan groups skip after independent controls
report ptrace incompatibility; **no LSan leak-free credit** is assigned. Group
times include checking/compilation where applicable, not just program runtime.

Fresh source-built Kenbi checks **171 translation units / 558 reported
function-name entries**, with ownership, bounds and initialization `mode=file`,
zero findings and no unsafe vouches. Positive controls for all three axes pass.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on Linux
amd64. Kenbi revision observed at source revalidation:
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. All **21** current Nim/nimble CLI
files, including working-tree contents, match the copied source-built checker.
Commit identity alone is not used to establish recency.

The ordinary frontend snapshot matches all **305** current C++ source/header
files. Reuse requires a fresh complete static gate, matching source, compiler,
flags and executable hashes. Instrumented builds never reuse the ordinary
executable. Inventories use sorted project-relative paths and SHA256 values as
sorted, two-space JSON without a trailing newline. The ordinary build uses
C++20 with `-Wall -Wextra -Werror -O1 -gdwarf-4`.

The backend inventory covers `kir/text_utf8.go`, `kir/text_utf8_cpp.go`,
`kir/emit_cpp.go`, `kir/emit_cpp_expression.go`, `kir/validate_expression.go` and
`kir/string_staging.go`. Source changes add `text_utf8.cpp/.hpp`,
`source_stdlib_text_utf8.cpp`, ordinary operation/method registration and CMake
sources. The stdlib declaration/source registry is extended without changing
existing byte/ASCII contracts.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `4d96327ddeab711db5999cbbd371743ea0d0526a868cfe7d3ccdfdb82ee490bd` |
| Frontend source inventory | `0bf257c250323fcd8e9bb2163dd6921305d9ca91dfbd92d2ee1f33fcb80ce726` |
| Ordinary frontend executable | `d52052d452da07e238ee471fd7b60f4299fd0892a8a61c15dcd7ac1230bc6bcd` |
| UTF-8 backend production-source inventory | `32a2334366f52120ae4b15351f1a3c8cb6dfdc520a1a11d511c53f3dd120a25d` |

## Progress accounting

Source goals remain **2 supported / 46 partial / 0 pending**, with **48/48**
having usable scope and **2/48** meeting the full declared goal. Selected
low-level correspondence remains **6 supported / 22 partial / 9 pending**, or
**28/37** usable. All **18** managed families remain partial. String, array,
callable, record and stdlib scopes expand without changing their statuses,
denominators or version-2 goal fingerprint:
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These work lists are not exhaustive C++/TS/npm compatibility or effort estimates.

Reproduce with a current-source checker from the project root:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendTextUTF8.*$' -count=1 -v -timeout=25m
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable, Nim
cache, ordinary frontend snapshot, Go build cache, manifests and logs were
removed: **3,267 files / 373,145,948 logical bytes**. The locator was also
removed. Per-test generated programs and compiler directories are cleaned by
the harness. No persistent application/compiler cache is added.
