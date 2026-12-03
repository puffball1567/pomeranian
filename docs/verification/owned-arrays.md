# Owned Box array verification

Run date: 2026-11-12. [Language reference](../cpp-owned-arrays.md).

The workload tests move-only `Array<Box<T>>` storage, inferred function effects,
checked payload reads/writes/replacement, whole-array transfers, concat,
reversal, slicing, control flow, record fields and source module aliases.
Independent handwritten Go pointers model payload values and updates; they do
not reproduce KIR ownership analysis or C++ RAII implementation.

Source-current release Kenbi precedes compiler/native C++ compilation, with
ownership, bounds and initialization checks and positive controls. Instrumented
compiler runs and native runs are separate. Allocator interposition is isolated
from sanitizer and Memcheck programs. No safety vouches or finding suppression
were added for this implementation.

## Workloads

| Test | Scope | Configurations |
| --- | --- | --- |
| `TestCPPFrontendOwnedArrays` | 512 input pairs × 11 scalar families = 5,632 cases; 67,584 payload observations and 5,632 checked-operation masks per configuration; bitwise floating-point comparison | Clang O0/O2, GCC, ASan/UBSan, Valgrind |
| `TestCPPFrontendOwnedArrayShapes` | 10 source programs: empty/temporary owners, record fields, temporary record borrowing, lazy selection, read-modify-write, loop appends, rebinding, empty slice and repeated borrowing | Clang O0/O2, ASan/UBSan, Valgrind |
| `TestCPPFrontendOwnedArrayRejections` | 16 invalid programs, including use after move, duplicate consumption, const mutation, incompatible exclusive aliases, payload mismatch and unmodeled nested storage | Full source-to-KIR validation; no native execution |
| `TestCPPFrontendOwnedArrayModules` | Exported `Box`/array type aliases, re-export, imported mutable borrowing and ownership transfer across three source modules | Clang O0/O2, ASan/UBSan, Valgrind |
| `TestCPPFrontendOwnedArrayAllocations` | 128 lifecycles × 64 read/write iterations; whole-vector move/reversal and valid/invalid replacement | Clang O0/O2, GCC, counted allocator |
| `TestCPPFrontendOwnedArrayCompilerMemory` | 29 compiler graphs: 13 valid programs, 9 downstream ownership rejections that still emit frontend IR, 7 frontend syntax/type rejections | ASan/UBSan and Valgrind on the C++ frontend; compare IR, diagnostics and exit status with the ordinary build |

The eleven payload families are signed/unsigned 8-, 16-, 32- and 64-bit
integers, boolean, binary32 and binary64. Each differential case observes twelve
payload values and a six-bit success/failure mask. Invalid indices include
negative values and the maximum `uint64`; they return checked failure rather
than crashing.

The allocation workload requires four initial allocations for three Boxes and
one reserved vector buffer. Reads, writes, function borrowing, whole-vector
movement and in-place reversal add **zero allocations or releases**. Both valid
and invalid replacement allocate one incoming Box and release one Box. Every
complete lifecycle balances allocations and releases. This is a measured
allocation contract for these operations, not a general throughput benchmark;
append, concat and slicing may allocate vector storage.

## Results

The final source-current run passed all six owning-array test groups in
951.649 seconds, including the complete frontend Kenbi gate and both frontend
builds. Ownership, bounds and initialization were checked file-wide across
181 translation units with 588 reported function-name entries; the positive
control passed. Native test programs pass their own Kenbi gates before building.

| Final test group | Result | Duration |
| --- | --- | --- |
| Modules | PASS | 309.41 s, includes ordinary frontend build |
| Allocations | PASS | 6.38 s |
| Scalar differential matrix | PASS | 39.90 s |
| Ten source shapes | PASS | 72.65 s |
| Sixteen rejections | PASS | 0.05 s |
| Compiler memory, 29 graphs | PASS | 341.31 s, includes instrumented frontend build |

The final rejection run confirms that const owning arrays reject mutable use.
An earlier verification run exposed missing read-only metadata in frontend
lowering; the defect was fixed before this final run. All working ASan/UBSan
and Valgrind cases in the final workload passed. Test durations include checker,
compiler and control-program overhead and are not application speed benchmarks.

To reproduce the six groups with an available release Kenbi executable:

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArray.*$' -count=1 -timeout=30m
```

Related source type import/re-export regressions passed, including their
instrumented compiler workloads. KIR contract/flow tests, source compiler and
CLI tests, coverage report tests and focused `go vet` checks passed. The fixed
coverage catalogs were retained: 48/48 primary entries have some implementation
(2 complete, 46 partial); the separate low-level API catalog remains 6 complete,
22 partial and 9 pending out of 37. These counts describe catalog classifications,
not the percentage of all C++ functionality implemented. This change expands
existing partial entries without changing their denominators.

LeakSanitizer's control failed because leak detection is unsupported under the
active ptrace environment. Its job was explicitly skipped; it supplies no leak
result. Working ASan/UBSan and full Valgrind checks remain required. The CLI
example returned `42`; full Valgrind reported zero errors and zero bytes/blocks
in use at exit.

## Regression gate limitation

The broader existing `TestCPPFrontendOwnedValuesDifferential` stopped at Kenbi's
`DOUBLE_MOVE` finding for mutually exclusive returning branches. A minimal,
correctly configured ordinary C++ reproducer is recorded in
[the separate Kenbi report](kenbi-returning-branch.md). The existing generated
Box helper was byte-identical across the pre-integration and final compiler
snapshots. No suppression or weakened test was introduced, and this test was
not compiled or executed after its red gate. The full regression suite is
therefore **not reported as passing**.

## Build identity

Release Kenbi revision: `ff75a5db81d1badb37a546f8efb104499653bb28`.
The 21-file source/package inventory SHA-256 is
`01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60`;
the built checker SHA-256 is
`0c6055d581ce74995dfdb0cda4f693ca68b4b4f3909784c403e7707f1aba7df3`.
The checker was rebuilt from the checkout for this run; all 21 inputs were
compared again with the checkout after the final frontend build.

Final ordinary frontend SHA-256:
`208c2ec171de13f6d9a992bc067f579c6cb44d619dd0cd9258860af65277d896`.
The generated-source CLI SHA-256 is
`21987c04bddbe12176d727350ea5dfe700c09fefa771d14c0ba2faa2858292a1`;
the 234-file production KIR Go inventory (excluding tests, basename keys)
SHA-256 is
`3fc68ea097235e5beb897f9101393a43b76ff0abaade3efc0d2eea9d96c36b79`.

The frontend's 325-file C++ source/header inventory SHA-256 is
`f101fcecdcf8b552c0beb8f15fd82fe0693265dfbb4a880e0f4a6b87f63eca0e`;
the task-local manifest SHA-256 is
`6ed198f7feb1c261671b571d77fb5287310ea1aa42c2ccce6fa9287c2e202319`.
Inventory hashes use UTF-8 JSON, sorted filename keys and two-space indentation,
without a trailing newline. Artifact fingerprints identify the tested build;
they are not proof of checker soundness.

The final CLI example's generated C++ is byte-identical to the preceding build.
Kenbi reports zero findings/vouches and file-wide checking of all 34 reported
functions on the three required axes. Its flow summary records four verified
flows out of five and a `push_back` trusted frontier. This checker-local metric
is recorded separately from language implementation coverage; native sanitizer
and Valgrind checks also exercise the vector operations.

Tools: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.
Ordinary frontend builds use C++20, warnings as errors and debug information;
instrumented frontend builds additionally use ASan/UBSan with nonrecovering
undefined-behavior diagnostics. Generated native programs pass Kenbi separately.

## Temporary artifacts

The task-owned temporary build tree, copied checker sources, generated programs,
Go/Nim caches and raw working logs were removed after recording these results:
3,525 regular files, 616,788,507 logical bytes (0.57 GiB).
No task-local binary/cache is required to remain for the tests or examples.
