# Predicate-directed owner transfer and removal

Run date: 2026-11-14. [API contracts](../cpp-owned-arrays.md#predicate-directed-owner-transfer-and-removal).

`extractIf` / `arrayBoxExtractIf` move selected original Boxes into an independent
`Array<Box<T>>`. `removeIf` / `arrayBoxRemoveIf` destroy selected Boxes and return
an `int64` count. Both are connected from Hakuryu source through validated KIR
to C++, infer a mutable receiver borrow and retain source capacity.

Predicates run once per original input position, in ascending order. Selected
and surviving groups each retain relative order and Box identity. Payloads are
independent callback values: strings may be copied for predicate evaluation,
while owner transfer/compaction never clones a Box. Input, callable and recorded
copyable captures are prepared before mutation. Initialized-`const` lexical
captures, bound copy-value receivers and proven non-null fallback callables
retain the existing synchronous callback rules.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayPredicates` | 512 rows × twelve payload families = 6,144 cases; eight counts, 25 payload observations and source-capacity/empty flags per case |
| `TestCPPFrontendOwnedArrayPredicatesCanonicalIR` | Byte-identical canonical KIR for method and explicit builtin forms across all twelve families |
| `TestCPPFrontendOwnedArrayPredicatesShapes` | Thirteen executable graphs: twelve compositions and one three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayPredicatesRejections` | Fifteen invalid programs: five downstream ownership violations and ten frontend type/shape/capture errors |
| `TestCPPFrontendOwnedArrayPredicatesAllocations` | 128 integer/long-string lifecycles, one extraction-result allocation on matches, no result allocation on misses, exact removed-owner releases, bounded string snapshots and balanced cleanup |
| `TestCPPFrontendOwnedArrayPredicatesCompilerMemory` | Thirty-one frontend graphs: sixteen accepted programs, five downstream ownership-invalid programs and ten frontend-invalid programs |
| `TestOwnedArrayPredicatePartitionContracts` | Both operations, indexed/nonindexed forms, serialization, mutable-borrow inference and malformed KIR rejection |
| `TestOwnedArrayPredicatePartitionStaging` | Scalar capture snapshots, independent factory/capture stages, readonly/live-view/moved input and retained-input mutation rejection |
| `TestOwnedArrayPredicatePartitionNativeSafety` | Lengths 0..8 and all 511 selection masks; 2,044 operation calls, 7,172 observable supplied-predicate calls, exact values/indices/order/identities and safe null-fallback behavior |

The handwritten Go model uses ordinary pointer slices and independently builds
selected and surviving sequences. It shares no generated C++ compaction loop.
Families include eight integer widths, booleans, binary32/64 payload bits and
owning strings containing NUL/UTF-8. Predicates combine payload equality and
original indices, preserving ordinary Go/IEEE NaN inequality. Selected owners
are observed again after later mutations of their original input.

The native KIR harness supplies a C++ predicate through an ordinary typed
function pointer with a proven non-null fallback. Fixed trace buffers record
every call's original index and value without allocation. Every subset is
checked, including empty/all/no matches and alternating groups. Invalid indices
or excess trace calls return controlled failures rather than crashing. Null
callables select the real fallback and are never directly invoked.

Source compositions cover bound-method environment preparation, scalar snapshots
of held receivers, temporary and named record fields, saved callable factories,
generic predicate inference, fallback coalescing, source modules, loop-local
results, whole-array rebinding and direct result arguments. Receiver/environment
factories record `1,2` evaluation order. Rejecting a capture read after its owner
was transferred by the receiver factory also checks actual preparation order.

## Storage and complexity

Both algorithms use one pass and O(length) handle work. `removeIf` uses O(1)
workspace, allocating no algorithm storage and destroying exactly the matching
owners. `extractIf` allocates its result buffer only at the first match,
requesting the remaining candidate count as an upper bound. This provides at
most one result-buffer allocation and preserves once-only predicate evaluation;
result capacity may exceed the selected count. No matches allocate no result
storage. Source capacity is retained even when it becomes empty.

The allocation probe requires exactly one result allocation for nonempty
integer selection, no allocation/release during owner movement, zero integer
miss/removal allocations and exactly one Box release per removed integer.
Long-string extraction permits at most one payload snapshot per candidate plus
the single result buffer; snapshot releases must balance apart from that live
buffer. Removing a heap-owning string releases its Box and original character
buffer, plus any transient snapshot. Original/transferred identities and full
scope allocation/release balance are checked separately.

Exact counters run under Clang O0/O2 UBSan, GCC O2 UBSan and Clang ASan/UBSan.
Valgrind replaces global `operator new`/`delete`, so its separate binary retains
all functional/identity/capacity assertions and full memory/leak checks without
claiming custom-counter cost measurements. Both variants receive fresh Kenbi
gates before compilation. User predicates, captures and factories retain their
ordinary costs; this hosted profile is not a bounded heap/exhaustion allocator.

## Validation results

The twelve-family handwritten-Go differential passed all **6,144 cases** under
Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (43.08s).
Each working configuration checked **49,152 count observations**, **153,600
payload observations** and source flags. Method and explicit forms produced
byte-identical canonical KIR (0.31s). The **128-lifecycle allocation workload**
passed all four counter configurations and the independent full-Valgrind mode
(9.08s).

The final source batch passed all **six groups in 457.919 seconds**. All
**thirteen executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (66.62s); all **fifteen invalid programs** were rejected at the intended
stage. The compiler-memory workload passed all **thirty-one graphs** under
ASan/UBSan and full Valgrind (253.26s, including the instrumented frontend build),
matching ordinary-frontend KIR and diagnostics. Five ownership-invalid programs
produce frontend KIR and are rejected downstream; ten are rejected directly by
the frontend.

The selected thirteen callback/range/splice and new predicate KIR groups passed
in 71.646 seconds. Native checks include GCC O0/O2, Clang O2, ASan, UBSan and full
Valgrind. The original callback differential and splice canonical-IR regression
passed in 377.835 seconds, including a fresh complete frontend gate and build.
Later runs reuse that frontend only after checking its complete source,
compiler/flags and binary fingerprints.

Complete frontend gates cover **193 translation units / 615 function-name
entries**, with ownership, bounds and initialization explicitly file-wide for
every unit, zero findings and zero unsafe vouches. Static positive controls
detect double-free, unvalidated indexing and uninitialized reads without
executing those invalid programs. Generated programs have separate gates before
compilation. Legacy frontend `memoryFunctions`/`verified` counters are zero;
affirmative scope metadata and controls identify the active analyses. No
finding suppression, reduced analysis axis or deliberate application crash is
introduced.

The CLI example passed a separate three-axis gate across 37 function-name
entries and returned `42` under Clang O2 ASan/UBSan, UBSan alone and an ordinary
non-PIE build. Full Valgrind reported **zero errors, 8 allocations/8 frees and
zero bytes/blocks at exit**. Source compiler/CLI, Hakuryu CLI and coverage-report
package tests passed; production `go vet` passed for KIR and these packages.

LSan positive controls report an unsupported ptrace environment. These skips
provide **no leak-free evidence**. Working full Valgrind supplies leak checks;
ASan uses `detect_leaks=0` independently of its other checks. These are targeted
results, not a claim that every repository test passed.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayPredicates' -count=1 -timeout=40m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestOwnedArrayPredicatePartition|^TestOwnedArrayCallback|^TestOwnedArrayRange|^TestOwnedArraySplice' \
  -count=1 -timeout=15m
```

See the [CLI example](../../examples/owned-array-predicates.kirsrc).

Original source-plan totals remain 48 goals (2 complete, 46 partial). Selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending); managed
correspondence remains 18 (all partial). These two method/builtin pairs expand
existing partial scopes, without increasing the twenty standard owner-array
free-function names or claiming exhaustive C++ syntax support.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
Kenbi was freshly built from the current working-tree snapshot based on
revision `7102b3891caad5124bdcf47b239c021073dceea3`, including seven modified
runtime files, with Checksums 0.2.2. Its 22 runtime source/package files matched
the live source during the identity audit. The hashes identify the actual
uncommitted snapshot rather than attributing it to the unchanged base commit.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Frontend source/header inventory (349 files) | `9b4214baa8417c2558d352bc60612aaff4b59a87c26275a8b654fe04d776e45d` |
| KIR production Go inventory (271 files) | `2d93c28b0e4435230418745e717c1a6c266e582691565859919bd1f10f386ff9` |
| Checksums 0.2.2 source/package inventory (8 files) | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Checker source/package inventory (22 files) | `1c4d492c1e4d247b100a984bd08553d9361847e9c317062f03d7acb55da09cbc` |
| Checker binary | `d940021b506222cb0c79fc7bf7c3ba1a551c7b5ce283aac9e2c617bd2f62fb44` |
| Ordinary frontend binary | `d6147d08e71d96be9bdad419a2ceffe053bf710167575632778b6794faf73eb3` |
| Frontend build manifest | `5ca2bd93187d52fe174c997f3bbc6432d0e85a42e563793943bba2292327113a` |
| CLI binary | `c1d05bd00614d7b08c2e642d5ee30b7432242f4b0769a88a3cbfa0924fbcdc0b` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline. The
normal frontend manifest matched all 349 current source/header files. These
fingerprints identify tested artifacts, not whole-language completeness or
checker soundness.

## Temporary artifacts

After all writers completed, task-owned generated programs, checker/dependency
copies and binaries, normal/instrumented frontend artifacts, Go/Nim caches,
preliminary checks and logs were removed from the exact task directory,
releasing approximately **402.8 MiB** of allocated storage. Unrelated
temporary directories were left intact.
