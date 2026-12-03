# Owned array extraction verification

Run date: 2026-11-12. [API reference](../cpp-owned-arrays.md).

This workload covers `arrayBoxPop`, `arrayBoxShift` and `arrayBoxRemove` from
TS-like source through the C++ frontend, checked KIR ownership and native C++.
All three mutably borrow the vector, return independent scalar payloads and
release removed Box storage automatically. No user allocation/free operation
or escaping reference is introduced.

## Workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayExtraction` | 512 input pairs × 11 payload types = 5,632 cases; 61,952 payload observations and 5,632 twelve-bit operation masks per native configuration |
| `TestCPPFrontendOwnedArrayExtractionShapes` | Six source graphs: temporary arrays, mutable record fields, transitive function borrowing, draining loops, receiver-dependent indices and type/function re-export across three modules |
| `TestCPPFrontendOwnedArrayExtractionRejections` | Ten invalid programs: const mutation, mutation forwarded through a read-only local, use after move, conflicting exclusive aliases, wrong receiver/arity/index/payload/generic arguments |
| `TestCPPFrontendOwnedArrayExtractionAllocations` | 128 complete lifecycles × two three-element drains; failed empty removals and refilling a retained vector buffer |
| `TestCPPFrontendOwnedArrayExtractionCompilerMemory` | 18 compiler graphs: 8 valid programs, 4 downstream ownership rejections that emit frontend IR, 6 frontend type/syntax rejections |

The independent handwritten Go oracle stores pointers in an ordinary slice and
uses Go slice removal. It does not reproduce C++ iterator erasure, owner move
assignment or destructor behavior. Values cover signed/unsigned 8-, 16-, 32-
and 64-bit integers, booleans, binary32 and binary64. Floating-point comparisons
retain all bits, including NaNs and signed zeros. The sequence tests ordered
pop/shift/indexed removal, unsuccessful negative/maximum-uint64 indices, all
three operations on an empty vector and refill after emptying.

The native matrix uses Clang O0/O2, GCC, ASan/UBSan and full Valgrind Memcheck.
The six composition graphs use Clang O0/O2, ASan/UBSan and Valgrind. The counted
allocator workload is isolated from sanitizer/Valgrind interposition and runs
with Clang O0/O2 and GCC. It requires zero new allocations during extraction,
three owner releases per drain containing three successes and three failed
empty/invalid operations, retained vector capacity through refill, and balanced
complete lifecycles. The separately checked scalar results distinguish each
success from failure. Pop is constant time;
shift/remove preserve order by moving subsequent handles and are linear time.

The C++ frontend itself runs all 18 graphs under ASan/UBSan and Valgrind, comparing
IR or rejection diagnostics and exit status with the ordinary compiler. The
previous six owning-array groups also run in the same invocation, including
another 29 instrumented compiler graphs and 5,632 differential cases.

KIR tests additionally check binary transport, mutable-borrow inference,
mutation/effect propagation, read-only rejection, malformed operation metadata
and prohibiting owner/reference payload escape. Kenbi checks the complete C++
frontend before either ordinary or instrumented compilation, with static
positive controls for ownership, bounds and initialization. Generated native
programs have separate Kenbi gates. No finding suppression or safety vouch is
added.

## Results

All eleven groups passed in the source-current batch (1,171.467 seconds):
five new extraction groups and six previous owning-array groups. This includes
both C++ frontend builds, native checks and all 47 compiler graphs under
ASan/UBSan and full Valgrind. The two differential workloads total 11,264 typed
cases per native configuration; 5,632 of them exercise the new extraction APIs.

| New group | Result | Duration |
| --- | --- | --- |
| Counted allocations | PASS | 265.17 s, includes ordinary frontend build |
| Eleven-type differential matrix | PASS | 53.05 s |
| Six source compositions | PASS | 65.69 s |
| Ten source rejections | PASS | 0.04 s |
| Compiler memory, 18 graphs | PASS | 416.91 s, includes ASan/UBSan frontend build |

KIR ownership/borrow/record regression tests passed (13.449 s), including
extraction contracts and effect propagation. Coverage
report, source compiler and source CLI tests passed. Production-package
`go vet` passed for KIR, the report generator, source compiler and CLI. Broader
vetting of the frontend test package reports three existing oracle diagnostics:
one self-assignment in `destructuring_test.go` and two intentional 65-bit shifts
in `constant_expressions_test.go`. These are not new production diagnostics;
no vet analyzer was disabled.

LeakSanitizer's positive control reported the active ptrace limitation and its
jobs were explicitly skipped. No leak-free result is claimed from LSan. Working
ASan/UBSan and full Valgrind remained required for native programs and compiler
inputs. Test durations include checking, compilation and runtime controls and
are not application performance benchmarks.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArray.*$' -count=1 -timeout=30m
```

This focused batch does not imply that the complete project regression suite
passes. The previously recorded returning-branch Kenbi finding is documented
[separately](kenbi-returning-branch.md); its test and gate remain intact.

The fixed catalogs retain their existing totals and goals: original plan
48 entries (2 complete, 46 partial); low-level correspondence 37 (6 complete,
22 partial, 9 pending); managed correspondence 18 (all partial). Destructive
extraction expands existing ownership/collection entries without changing these
classifications or presenting test-case counts as whole-language coverage.

## Build identity

The initial full batch used a checker rebuilt with `-d:release` from revision
`ff75a5db81d1badb37a546f8efb104499653bb28`. Its 21 source/package inputs were
compared with the checkout after the frontend gate. The required ownership,
bounds and initialization axes ran file-wide for all 181 frontend translation
units and 589 reported function-name entries. Positive controls passed.

Checker source inventory SHA-256:
`01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60`.

Checker binary SHA-256:
`79e0a2e33895044224c0a1025b956ee66a35179e6b503c596767aa06594f5550`.

C++ frontend source/header inventory (325 files) SHA-256:
`06dd7ee76eb228c17f67fe2b34d32b0c2694078433017e946744611fadf6b41a`.

Ordinary frontend binary SHA-256:
`f924541e698b90363bbff25200422dd05efc22401f64b0268139237cc909f816`.

Frontend build manifest SHA-256:
`cf1df9712f3e9c127963f017808decd7e09964d1f6370453612aef41e7064a73`.

KIR production Go inventory (235 files, excluding tests) SHA-256:
`4b6a6a1e2e93b044ce6f36cf798514ce3c32b13433948d37ea9c706139c74127`.

CLI binary SHA-256:
`4739fc68558c77131674f8b408d877b77936d03602dbefec79cbdad1881bc1af`.

Inventory hashes use UTF-8 JSON, sorted relative filename keys (basenames
for flat C++/KIR directories), two-space indentation and no trailing newline.
Artifact fingerprints identify the executed build rather than proving checker
soundness. Tools are Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1
on Linux amd64.

The CLI example `examples/owned-array-stack.kirsrc` returned `42` under
ASan/UBSan and an ordinary UBSan build. Full Valgrind reported zero errors,
zero bytes/blocks in use at exit and nine allocations/nine frees. Its generated
C++ passed separate file-wide ownership, bounds and initialization gates, with
zero findings/vouches. The checker records four verified flows out of five,
with `push_back` in its trusted frontier; this local checker summary is not
whole-language implementation coverage.

## Checker dependency update

After the complete batch, the Kenbi checkout changed while retaining the same
base commit: deprecated `std/sha1` imports migrated to `checksums/sha1`, a
`checksums >= 0.2.2` dependency was added, and an unused import was removed.
No checking logic was altered in that diff. A fresh release checker was built
from the updated working-tree snapshot with installed `checksums` 0.2.2.
No Kenbi source changes or findings suppressions were made in this project.

Updated checker source/package inventory SHA-256:
`83400a992cbb8acceed9d22e0e50b56a1879ab57f60cbe068207be263b4ba7ea`.

Checksums 0.2.2 source/package inventory SHA-256:
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Updated checker binary SHA-256:
`8aa80965c05064c54cbcfc38be4d596652e6d57db24e9dcc3f75db1f883ad1bf`.

The updated checker passed the full frontend gate, all three positive controls,
and the KIR ownership/borrow/record tests (32.671 s). The four extraction native
and rejection groups all passed again (267.950 s, including the renewed complete
frontend gate), using the unchanged ordinary frontend snapshot. The harness
checks source/compiler/flags/binary fingerprints before reuse. This rerun
retained the scalar matrix, six source compositions, allocation probes and ten
rejections under the updated checker. The earlier 47 compiler-memory graphs retain their initial
checker identity above; they are not presented as a second instrumented compiler
build with the updated checker. The CLI example was separately rechecked with
the updated checker and rebuilt for ASan/UBSan and ordinary UBSan/Valgrind runs:
`42`, zero Valgrind errors and zero bytes/blocks remaining at exit.

Updated checker results: all four focused groups PASS; KIR regression PASS.
The updated 21-file checker inputs and the 325-file C++/235-file KIR production
inventories were compared again with the live checkout after the final run;
no newer source was substituted into these results.

## Temporary artifacts

The task-owned temporary tree, copied checker/dependency sources, generated
programs, Go/Nim caches and raw working logs were removed after recording the
results: 3,409 regular files, 289,661,942 logical bytes (0.27 GiB).
Reproduction uses the repository tests and examples rather than retained binaries.
