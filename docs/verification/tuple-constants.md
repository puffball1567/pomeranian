# Tuple constant verification

Run date 2026-11-11. [Language reference](../cpp-tuple-constants.md).

The focused workload compares compile-time tuple transformations with
independent handwritten Go observations for fixed integers, booleans and
byte strings. It checks canonical KIR folding, pure-expression tuple positions,
module-derived array extents, signed/unsigned boundaries and copied-byte limits.

Source-current Kenbi precedes compilation. Generated C++ and compiler input
graphs run under applicable ASan/UBSan and full Valgrind checks. LSan requires
an independently working runtime control. Freestanding scalar cases retain
explicit aggregate budgets and audit their generated core object.

## Results

The final constant matrix passed **8 input pairs × 10 integer/boolean/string
families = 80 typed cases**, comparing all **960 scalar observations per
native configuration** with independent handwritten Go. Clang O0/O2 with
UBSan, GCC with UBSan, ASan/UBSan and full Valgrind produced identical results.
The matrix also confirms that the six tuple operation kinds disappear from
module-constant KIR, and canonical encode/decode preserves identical bytes.
The final matrix took **52.27s**, excluding the shared Kenbi gate.

Pure-expression tuple reads/writes and tuple-derived array extents matched
handwritten Go for **203 inputs**, including signed 64-bit extremes, at Clang
O0/O2 with UBSan. A separate **201-input** run passed Clang O0/O2, ASan/UBSan
and full Valgrind. All **eight shape cases** passed these four native modes.
All **fourteen invalid source cases** produced ordinary compiler errors with
empty generated output. These include runtime dependencies in dormant
branches and declared extension methods in module constants and type extents.

The copied-byte boundary accepted **65,536 bytes** under Clang O2/UBSan,
ASan/UBSan and full Valgrind. Both direct concatenation beyond the boundary
and an oversized intermediate concatenation followed by slicing were rejected
with the **65,536-byte** diagnostic. The latter has a correctly typed
singleton result, so a type mismatch cannot mask the capacity check.

Freestanding generation matched **203 handwritten Go inputs** under Clang
O0/O2, ASan/UBSan and full Valgrind. The core object had no undefined symbols
or writable static storage. The tested configuration used maximum array
length two and maximum record field count three. This is a scalar core
object audit; the comparison harness runs on the host.

The CLI example returned **42** under Clang O2/UBSan and full Valgrind.
Generated C++ passed file-wide ownership, bounds and initialization checking
before compilation. Valgrind reported **zero errors and zero bytes in use at
exit**.

LSan's independent runtime control reported an unavailable ptrace diagnostic.
LSan checks were explicitly skipped and supply no leak-free evidence. ASan
used `detect_leaks=0`; full Valgrind with every leak kind treated as an error
supplies the leak evidence for completed workloads.

## Compiler and regression checks

Compiler-memory checks covered **27 current input graphs: eleven accepted
programs and sixteen normal rejections** under ASan/UBSan and full Valgrind.
Every current graph reproduced ordinary KIR or the expected diagnostic and
exit status. Twenty-six current graphs passed through the package harness;
the corrected intermediate-budget rejection was checked directly against
the same ordinary/instrumented compiler binaries under both tools. The
harness also checked the earlier ill-typed version of that fixture.

The 27-graph harness workload took **335.19s**: **284.84s** for ASan/UBSan,
including its compiler build, and **49.82s** for full Valgrind. The supplemental
intermediate-budget check preserved the **65,536-byte** diagnostic, empty
standard output and exit status one, with no instrumentation findings.
These runs cover the exercised inputs rather than proving memory safety for
all possible programs.

Source-current Kenbi passed its positive controls before C++ compilation.
All **178 translation units** and **573 reported function-name entries** had
file-wide ownership, bounds and initialization scope, with no findings or
unsafe vouches. These are scope counts, not statement or syntax coverage.

Focused KIR tuple/transform/value-path contracts passed. Full package tests
for `tools/coverage-report`, `internal/sourcecompiler` and `internal/sourcecli`
passed, as did scoped `go vet` for those packages and `kir`. The CMake source
manifest check passed. No full repository regression or separate CMake build
is claimed.

The initial focused package invocation reported two failed groups: an existing
task-local snapshot destination prevented export, and the intermediate-budget
fixture declared the wrong tuple result type. Both groups were rerun after
correcting the verification setup. Its **951.958s** result remains a failed
package invocation; its other **26 selected groups** passed. Existing regressions
covered aggregate constants, pure bounds, type extents, tuple transforms and
element writes, including effects, rejection cases and freestanding use.
The final supplementary invocation passed
in **207.393s**, including its current-source Kenbi gate, aggregate composition,
the compact-JSON KIR assertion and the corrected budget fixtures. Production
C++ inputs remained unchanged between these runs.

## Reproduction

Build Kenbi from current sources. The harness requires the source-current
checker and checks compiler/native C++ before compilation or execution.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TupleConstant.*|TupleTransforms(Effects|Shapes|Rejections|Freestanding)|TupleWrites(Effects|Shapes|Rejections)|ConstantBounds(Differential|EvaluationOrder|Rejections|Widths|Freestanding)|ConstantAggregates(Differential|Composition|Freestanding|Rejections|Limits)|ExtentExpressions(Forms|AliasConversions|Rejections|Limits))$' \
  -count=1 -v -timeout=30m

go test -buildvcs=false ./kir \
  -run '^Test(TupleTransformContracts|TupleSequenceContracts|TupleConcatContract|ValuePathValidation)$'
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
go vet ./kir ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
```

## Progress accounting

The original source plan remains **2 complete, 46 partial, zero pending / 48**.
Selected C++ low-level correspondence remains **6 complete, 22 partial,
9 pending / 37**; managed APIs remain **18 partial / 18**. Existing partial
capabilities gained additional constant evaluation and composition support.
These counts describe the declared catalogs, rather than all C++ syntax.
Version 2 fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
No denominator or goal was changed.

## Build identity

Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**, Go **1.26.10**, Linux
x86-64. The ordinary compiler and all recorded inputs matched after building.
The checker was freshly built from the current source/package inventory.

| Artifact | SHA-256 or revision |
| --- | --- |
| Kenbi checkout revision | `ff75a5db81d1badb37a546f8efb104499653bb28` |
| Checker inventory, 21 source/package files | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Fresh checker binary | `248eeeb02958b36bfcedb067a570a5cdab6165d6624a51f8cbd3d0c114d050cf` |
| Instrumented ASan/UBSan frontend binary | `2bb0c5032562b194753a70d0af77d87a2322bf5b036c0d0451b31b08889c3688` |
| Ordinary frontend binary | `c6edba7602492c503b1ae190a9d5cd326d0d5b7324e26e43fe47f40c80e083bf` |
| Ordinary frontend manifest, 319 source/header files | `83ba95dfe77211aa77ec4941bbff027ad696ad414c71a91fe3eb85b52c5805f9` |
| Sorted source/header inventory | `afc8341bb526d0ed7fb29296b0a032b534f653521ffe53d2109716d0a578ad92` |
| C++ compiler binary | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |

Inventory digests use sorted JSON with ordinary Python JSON separators; the
checker inventory additionally uses two-space indentation. The frontend
manifest records individual source hashes and compiler flags. Snapshots
support task-local ordinary-build reuse; instrumented compiler builds are
always separate. Fingerprints establish input identity, not artifact authenticity.


## Temporary artifact cleanup

Removed task-owned compiler/checker builds, native fixtures, instrumentation
binaries, snapshots, logs and Go cache after verification: **4,139 files,
781,150,201 logical bytes**. Project sources, examples and verification
documents remain available.
