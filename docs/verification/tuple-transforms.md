# Tuple transform verification

Run date 2026-11-11. [Language reference](../cpp-tuple-transforms.md).

The focused workload covers heterogeneous slice/reversal/replacement and
concatenation with independent handwritten Go value observations. It retains
complete scalar results, string bytes and floating-point bits across twelve
scalar families. Separate cases check extreme constant bounds, empty slices,
module constants, owning containers, callback fields and method precedence.

Source-current Kenbi precedes native compilation. Compiler input graphs and
generated code are checked with ASan/UBSan and full Valgrind. LSan requires an
independently working runtime control. Freestanding tests retain explicit
record storage budgets and audit the generated core object.

## Results

The corrected tuple matrix passed **512 input pairs × twelve scalar
families = 6,144 typed cases**, with all ten result positions compared to
independent handwritten Go. Clang O0/O2 with UBSan, GCC with UBSan,
ASan/UBSan and full Valgrind matched all **61,440 scalar observations per
native configuration**, including raw floating-point bits and owning string
bytes. Canonical KIR encode/decode retained identical bytes.

The corrected matrix invocation passed in **126.998s**, including the
source-current Kenbi gate. The first focused invocation stopped that matrix
at the generated-code gate because the shared test writer relied on a
transitive `<vector>` include. Its dependencies are now declared explicitly.
No rejected generated code was compiled or executed. The initial invocation
reported a failure overall; its successful groups are recorded separately
below. The production C++ frontend and its recorded binary did not change
between these runs.

The effects workload passed **17 inputs**, matching trace **12345678** and
all eight observations under Clang O0/O2, GCC, ASan/UBSan and full Valgrind.
It confirms once-only receiver/segment evaluation, preservation of empty-slice
side effects, left-to-right concatenation and receiver-before-replacement
ordering.

All **twelve shape cases** passed Clang O0/O2, ASan/UBSan and full Valgrind.
They include heterogeneous types, optional slice bounds, relative/clamped
positions, reversed ranges, empty results, negative zero, signed-minimum and
unsigned-maximum module constants, narrow literal replacement, fixed-array
segments, extension precedence, nested owning containers, callbacks and
64-position tuples. All **eighteen rejection cases** produced ordinary source
errors with empty generated output, including runtime/noninteger bounds,
invalid replacement positions/types, wrong argument/type counts, dynamic
concat segments, detached methods, capability copies, unproved generics and
65-position concatenation.

Freestanding validation passed **203 handwritten Go inputs** under Clang
O0/O2, ASan/UBSan and full Valgrind. The core object had no undefined symbols
or writable static storage. A three-field record budget was sufficient;
budgets zero, one and two were rejected. No array-storage budget was needed
for the scalar tuple-only workload.

The CLI example returned **42** under Clang O2/UBSan and full Valgrind.
Generated C++ passed file-wide ownership, bounds and initialization checks
before compilation. Valgrind reported **zero errors and zero bytes in use at
exit**.

LSan's independent runtime control reported an unavailable ptrace diagnostic.
LSan checks were explicitly skipped and supply no leak-free evidence. ASan
used `detect_leaks=0`; full Valgrind with every leak kind treated as an error
supplies the completed leak evidence.

## Compiler and regression checks

The compiler-memory workload passed **33 input graphs: fifteen accepted
programs and eighteen normal rejections**. ASan/UBSan and full Valgrind
reproduced ordinary KIR, diagnostics and exit status for every graph.
The workload took **302.66s**: **256.13s** for ASan/UBSan including its compiler
build, and **46.29s** for full Valgrind.

Source-current Kenbi passed positive controls before native compilation.
All **177 translation units** and **569 reported function-name entries**
had file-wide ownership, bounds and initialization scope, with no findings
or unsafe vouches. These are scope counts, not statement or syntax coverage.

Focused KIR transform/tuple/value-path contracts passed. Full package tests
for `tools/coverage-report`, `internal/sourcecompiler` and `internal/sourcecli`
passed, as did scoped `go vet` for those packages and `kir`. The CMake source
manifest check passed. Existing source regressions covered fixed-array
builders/capacity, multiple results, tuple sequence operations, spread/rest,
element writes, effects and freestanding use.

The initial focused package invocation took **910.623s** and retained the
writer-header failure described above. Every other selected group passed;
the corrected matrix was then verified separately. No full repository
regression or separate CMake build is claimed for this run.

## Reproduction

Build Kenbi from current sources. The harness checks C++ before compiling
or executing compiler/native fixtures.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TupleTransforms.*|TupleSequences(Effects|Shapes|Rejections|Freestanding)|TupleWrites(Effects|Shapes|Rejections)|TupleSpread(Effects|Shapes|Rejections)|MultipleResults.*|ArrayBuild(Differential|Rejections|SingleEvaluation|Capacity))$' \
  -count=1 -v -timeout=30m

go test -buildvcs=false ./kir \
  -run '^Test(TupleTransformContracts|TupleSequenceContracts|TupleConcatContract|ValuePathValidation)$'
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
```

## Build identity

Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**, Go **1.26.10**, Linux
x86-64. Source and checker identities matched the checkout after verification.

| Artifact | SHA-256 or revision |
| --- | --- |
| Kenbi checkout revision | `ff75a5db81d1badb37a546f8efb104499653bb28` |
| Checker inventory, 21 source/package files | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Fresh checker binary | `5db57288bb7c2ff5d2c62057d7d2a6d3f0762a5ba60a45cad6d55f61f2be25cf` |
| Ordinary frontend binary | `d5ac68fd1b5af15a20ce96f6924251bd00ab08dec08b0b741ba39db3ce5c8d0d` |
| Ordinary frontend manifest, 317 source/header files | `48cd254d42e1e6dcb425bc08228a2cd520947d6b174d44171ffc501a75ef4d35` |
| Sorted source/header inventory | `bcfa0295c26c69b73c390fd64746b868a6a9b175b331c76204ecfdf4ea955838` |
| C++ compiler binary | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |

Inventory digests use sorted JSON with ordinary Python JSON separators; the
checker inventory additionally uses two-space indentation. The frontend
manifest records individual source hashes and compiler flags.

## Progress accounting

This expands existing partial capabilities. The original source plan remains
**2 complete, 46 partial, zero pending / 48**. Selected low-level correspondence
remains **6 complete, 22 partial, 9 pending / 37**; managed APIs remain
**18 partial / 18**. Version 2 fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
No denominator or goal was changed to earn progress credit.


## Temporary artifact cleanup

Removed task-owned compiler/checker builds, native fixtures, instrumentation
binaries, logs and Go cache after verification: **3,467 files,
368,982,808 logical bytes**. Project sources, examples and verification
documents remain available.
