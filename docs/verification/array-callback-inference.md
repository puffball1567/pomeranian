# Array callback inference verification

Date: 2026-11-10.

This records the [generic array callback profile](../cpp-array-callback-inference.md).
The frontend derives specialization from checked element, index/comparator and
reduction-seed types. Explicit selections, constraint checks, copy proofs and
callback result validation remain ordinary compiler responsibilities. A seed
checked before specialization retains a private wrapper until its original
argument position; the wrapper cannot enter KIR. There is no KIR schema,
allocation policy or public native generic ABI change.

## Corpus and independent model

A five-file reexport diamond publishes generic named callbacks and an arrow.
The matrix uses **1,024 distinct inputs × twelve element families**: eight
integer widths, bool, float32/float64 and owning byte strings. Dynamic lengths
range from zero to five. Each family returns **nine complete dynamic arrays,
four scalar/string values and eight integer metrics**, followed by **three
complete fixed arrays, two values and three metrics**. Across an executed mode,
that is **110,592 dynamic arrays, 36,864 fixed arrays, 73,728 scalar/string
values and 135,168 metrics**. These are observations, not unique feature goals
or a language coverage percentage.

The independent handwritten Go model implements generic map and left/right
folds over independently constructed Go values. Predicate/filter/find and flattening models
iterate Go values directly; output neither parses generated C++ nor derives
from KIR. Strings compare every byte and floats preserve exact bits. Cases
include missing/present fallbacks, duplicate elements, empty inputs, selected
IEEE bit patterns and heap-backed NUL/multibyte strings. An all-equal comparator
retains the current small-array behavior, while unique descending index keys
exercise actual reverse sorting. No general ordering guarantee for arbitrary
equal-key sorting is inferred from that comparator case.

Callbacks cover inference without explicit arguments, a required explicit
prefix, input evidence overriding an unused default, index-only generic
parameters, fixed and owning flatMap returns, generic comparators/keys,
predicates, void visitation and both reduction directions. Reduction accumulator
evidence includes an independent uint8 seed. The fixed profile uses three
values per row, with separate empty fixed-array composition checks. KIR
encoding must be canonical and frontend checking wrappers cannot escape.

Composition checks owning structural records with nested string arrays and
callback fields, independent result mutation, builtin methods, constrained
symbolic forwarding, context-typed empty reduction seeds, narrow literals,
ordinary captured callbacks and return-only fallback type defaults. Direct
find/findLast result records and empty fixed find retain their normal shape.
A defaulted accumulator infers int64 from an explicitly typed 300 seed instead
of prematurely selecting uint8. The executable example and CLI return 42.

A handwritten Go effect trace checks input/seed/body order and exact call counts
for both reduction directions, forEach and map. Concrete C++ and C ABI clients
compare 64 input pairs × two complete uint64 results, including wraparound.
Private specialization machinery cannot escape public headers.

Eighteen rejected source graphs cover unresolved return-only/unused parameters,
constraint and explicit/default conflicts, conflicting index evidence, wrong
arity/results, incompatible reductions, empty seeds without evidence, unproved
symbolic copyability, rest callback values and unresolved standalone polymorphic
references. The compiler memory corpus contains the valid five-file graph,
a second valid composition program and all eighteen normal failures. Invalid
sources must produce no C++ and exit normally with status 1; they are never
compiled as native programs.

## Verification policy

A fresh checker built from current Kenbi sources must pass before C++ compilation.
Static-only positive controls detect double free, unchecked indices and
uninitialized reads. Ownership, bounds and initialization are required file-wide
for every frontend and native test unit, with zero findings and no unsafe vouches.
Reported modeled-function counts are not allocations or proofs of all paths.

Generated programs use Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan and full
Valgrind. Compiler memory checks compare exact ordinary KIR or diagnostics under
ASan/UBSan and full Valgrind, including normal rejection paths. Valgrind enables
all leak kinds and treats them as errors. ASan leak detection is disabled; an
independent usable runtime control is required for standalone LSan credit.
No intentional native crash, concurrency test or TSan result is added.

## Executed results

Accepted evidence comes from focused groups after fixture syntax and observation
formatting corrections. An earlier grouped invocation is not counted as an
all-pass package result. The production frontend was held fixed for the
accepted ordinary snapshot, native comparisons and instrumented compiler build.

| Group | Accepted result |
| --- | --- |
| 1,024-input twelve-family matrix | All five executed modes pass; group 115.05s, invocation 228.388s including the fresh static gate |
| Owning composition, fixed empties and reduction contexts | All five executed modes pass; 12.94s |
| Independent Go effect trace | All five executed modes pass; 7.04s |
| CLI example | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 188.95s including ordinary frontend compilation |
| Separate C++/C scalar clients | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 8.84s |
| KIR transport and retained generic/default/rest/collection checks | Pass; focused transport 0.32s and legacy declarations 0.63s |
| Eighteen rejected sources | All reject normally without C++ output |
| Compiler ASan/UBSan | All 20 inputs match baseline KIR/diagnostics; 224.10s including a fresh instrumented build |
| Compiler full Valgrind | All 20 inputs match baseline KIR/diagnostics; 28.57s |
| Progress/evidence/generated-document tests | Pass; 16.524s; source compiler/CLI tests also pass |
| Scoped Go vet | Pass for KIR, reporting and source drivers |

The final composition/effects/transport/legacy/compiler-memory invocation
passes in **394.985s**. Native memory checks report no errors; invalid sources
exit normally with status 1. Group times include checking/compilation where
applicable and are not application runtime benchmarks. Four accepted LSan
groups skip after independent controls report ptrace incompatibility; **no LSan
leak-free credit** is assigned.

Fresh source-built Kenbi checks **167 translation units / 553 reported
function-name entries**. Ownership, bounds and initialization are `mode=file`
for every unit, with zero findings and no unsafe vouches. Positive controls
for all three axes pass. The scope count describes the analyzer report and is
not an allocation count or an unrestricted proof of memory safety.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Checker revision observed during revalidation:
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. All **21** current Nim/nimble CLI
files, including working-tree contents, match the copied source-built checker.
Commit identity alone is not used to determine recency.

The accepted ordinary frontend snapshot matches all **298** current C++
source/header files. A fresh complete Kenbi gate precedes reuse, and source,
compiler, flags and executable hashes must match. Instrumented builds never
reuse the ordinary executable. Inventory hashes use sorted project-relative
paths and SHA256 values as sorted, two-space JSON without a trailing newline.
The ordinary build uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.

Production changes are isolated in `array_callback_inference.cpp/.hpp`, the
argument-checking hook in `check.cpp` and CMake registration. Generic resolution
and specialization reuse the established helpers; no backend emitter changes
are required.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `9bd0f2bfe0172defb3f0514e44b3082b502826ccd8c575da91a2aa7a296d79d1` |
| Frontend source inventory | `450eefa35f05c8bc55f81ae888d3560f8c2283978fbccee3a23c0412f9ad8599` |
| Ordinary frontend executable | `242aa8baaea77ec449eca07693c15b2cc5789010289aa63bf03656bc814de1c6` |

## Progress accounting

Source goals remain **2 supported / 46 partial / 0 pending**: 48/48 have a usable
scope and 2/48 meet the full declared goal. Selected low-level correspondence
remains **6 supported / 22 partial / 9 pending**, or 28/37 usable. All **18**
managed families remain partial. Existing scopes expand without changing their
status, denominator or version-2 goal fingerprint:
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These are explicit goal checklists, not complete C++/TS/npm compatibility or
remaining-effort estimates.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayCallbackInference.*$' -count=1 -v -timeout=25m
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable, Nim
cache, ordinary frontend snapshots, Go build cache, source/KIR probes, manifests
and logs were removed: **3,288 files / 477,290,800 logical bytes**. The locator
was also removed. Per-test generated native programs and compiler directories
are cleaned by the harness. No persistent application/compiler cache is added.
