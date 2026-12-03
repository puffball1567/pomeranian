# Floating constant verification

Run dates 2026-11-11–12 (JST). [Language reference](../cpp-floating-constants.md).

The focused workload compares module floating calculations with independent
handwritten Go at binary32/binary64 widths. Non-NaN results use exact bit
observations. Arithmetic NaNs are normalized to a sentinel; explicit stored
representation round trips remain exact. Scalar results and aggregate
composition are checked separately.

Source-current Kenbi precedes compiler/native C++ compilation. ASan/UBSan and
full Valgrind check compiler input graphs and generated programs. LSan requires
an independently working runtime control.

## Results

The corrected native matrix passed **1,086 independently checked observations**
under Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan and full Valgrind.
KIR contained ordinary integer constants for every observed result, and
canonical encode/decode preserved identical bytes.

The workload contains 768 binary arithmetic/comparison/min-max observations
from 32 operand pairs per width, 96 representation/classification/unary
observations, 32 width conversions, 24 binary32 rounding-boundary conversions,
160 fixed-integer conversions and six decimal literals. Operand pairs include
explicit signed zeros, subnormals, finite limits, infinities and NaNs plus
fixed-seed random bit patterns. This is a selected matrix, not an exhaustive
floating-domain test. Arithmetic NaNs are normalized; explicit stored
representation round trips compare their full bits.

All **eight composition cases** passed Clang O0/O2, ASan/UBSan and full
Valgrind. They cover IEEE aggregate equality, NaN non-reflexivity, tuple
transformations, copied arrays, defaults, operation-width rounding, lazy
constants and floating element searches. A three-module export/re-export/
namespace-import workload passed the same modes. All **sixteen invalid
source cases** and the separate correctly typed byte-array constant-cast
boundary produced ordinary compiler errors with empty generated output.

The integer constant `bitCast` regression passed **all eight fixed integer
width/sign combinations** through byte-array representation round trips at
Clang O0/O2, GCC, ASan/UBSan and full Valgrind. Existing floating bit-cast
native differential and invalid-shape groups also passed.

The freestanding scalar workload matched **203 handwritten Go inputs** under
Clang O0/O2, ASan/UBSan and full Valgrind. The generated core object had no
undefined symbols or writable static storage and used maximum array length
two. Floating calculations disappeared before runtime KIR emission; this is
not evidence for a general freestanding floating runtime.

The CLI example returned **42** under Clang O2/UBSan and full Valgrind.
Generated C++ passed file-wide ownership, bounds and initialization checks
before compilation. Valgrind reported **zero errors and zero bytes in use at
exit**.

LSan's independent control reported an unavailable ptrace diagnostic. LSan
was explicitly skipped and provides no leak-free evidence. ASan used
`detect_leaks=0`; full Valgrind with every leak kind treated as an error
supplies the completed leak evidence.

## Compiler and regression checks

The compiler-memory workload passed **26 input graphs: ten accepted programs
and sixteen normal rejections**. ASan/UBSan and full Valgrind reproduced
ordinary KIR, diagnostic text and exit status for every graph. The workload
took **425.41s**: **346.08s** for ASan/UBSan including its compiler build, and
**78.57s** for full Valgrind. No instrumentation findings were observed.
These checks cover the exercised programs rather than proving safety for all
possible inputs.

Both source-current checker builds passed their positive controls before
native compilation. The final release checker confirmed mandatory file-wide
ownership, bounds and initialization scope for **180 translation units and
586 reported function-name entries**, with no findings or unsafe vouches.
These are scope counts, not statement or syntax coverage.

The initial focused package invocation failed three groups and returned a
failed result after **918.626s**. The large matrix hit Nim's debug-build
2,000-call instrumentation limit before a Kenbi report was available. The
composition/module groups exposed a real C++ emission defect: LL/ULL literal
spelling lost an integer constant's checked source width inside `bitCast`.
The [emitter](../../kir/bit_cast.go) now restores that type before converting
its representation. No rejected generated C++ was compiled or executed.

The final invocation used Kenbi's documented release build profile and passed
**all nine selected groups in 236.758s**, including the corrected matrix,
composition, module imports, scalar boundary and integer-width regression.
Compiler C++ inputs were unchanged between invocations; only the KIR C++
emitter and focused verification/reporting configuration were corrected.
The initial compiler-memory and existing aggregate/bound/tuple regression
results remain separately recorded above.

KIR floating/bit-cast/tuple/value-path contracts passed. Full package tests
for `tools/coverage-report`, `internal/sourcecompiler` and `internal/sourcecli`
passed. Scoped `go vet` for those packages and `kir` passed, as did the CMake
translation-unit manifest check. The source progress guard continues to
exclude backend-only implementation credit; source evidence remains the
independent source-to-C++ tests. No full repository regression or separate
CMake build is claimed.

## Reproduction

Use a current-source Kenbi release build (`nimble build -d:release` in the
Kenbi checkout). The package requires all three mandatory check axes before
compiling compiler/native C++.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FloatingConstant.*|ConstantBitCastNative|FloatingBits(Differential|RejectsUnrelatedShapes)|TupleConstant(Bounds|Shapes|Rejections|Budgets)|ConstantAggregates(Rejections|Limits)|ConstantBoundsRejections)$' \
  -count=1 -v -timeout=30m

KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./kir \
  -run '^Test(BitCastContract|FloatingBitCastMatrix|FloatingPoint.*|TupleTransformContracts|TupleSequenceContracts|TupleConcatContract|ValuePathValidation)$'
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
go vet ./kir ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
```

## Build identity

Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**, Go **1.26.10**, Linux
x86-64. Source/checker identities matched the checkout after verification.

| Artifact | SHA-256 or revision |
| --- | --- |
| Kenbi checkout revision | `ff75a5db81d1badb37a546f8efb104499653bb28` |
| Checker inventory, 21 source/package files | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Fresh release checker | `eedf1f6d2b793946c881303e8815a7066d992a501eeb483d890442193e2dc180` |
| Initial debug checker | `40f3a8cc296d4b6f9b5ae6db88efbe66d5b2869b71661e11b69fdaf5d1c61d95` |
| Ordinary frontend binary | `aef3da102b7ff0d28635ea9efeb0bc1c331dacb54ff1aefaae70e68c802c5520` |
| Ordinary frontend manifest, 323 source/header files | `12f892c898e3095eec8c4bfcf47d634b4ff6bfe84d70e1d9907b4d8f8676cd32` |
| Sorted source/header inventory | `c71ba9a17078596b27c6e03cc15d3e7ed1d39e328b284955fd8617c7f05df774` |
| C++ compiler binary | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |
| KIR bit-cast emitter source | `5cf2df41e21b68a6eac38557a928e3ea6b13f0038eab24c1968520f9dec46652` |
| CLI executable | `ea84a9c16f7fae56a98e95ab6b174840cc579d2e074d96b30702e7fe7423aebf` |

Inventory digests use sorted JSON with ordinary Python JSON separators; the
checker inventory additionally uses two-space indentation. The frontend
manifest records source hashes and compiler flags. Ordinary snapshots are
checked for input identity; instrumented compiler builds are separate.
These fingerprints are not artifact authenticity attestations.

## Progress accounting

The original source plan remains **2 complete, 46 partial, zero pending / 48**.
Selected C++ low-level correspondence remains **6 complete, 22 partial,
9 pending / 37**; managed APIs remain **18 partial / 18**. This expands
existing partial constant/numeric/aggregate capabilities, without changing
acceptance goals or denominators. These are selected catalogs, not a whole
C++ syntax coverage percentage. Version 2 fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.


## Temporary artifact cleanup

Removed task-owned compiler/checker builds, native fixtures, instrumentation
binaries, snapshots, logs and Go cache after verification: **4,350 files,
654,680,187 logical bytes**. Project sources, examples and verification
documents remain available.
