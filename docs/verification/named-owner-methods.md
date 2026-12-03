# Named owners retained through instance calls

Run date: 2026-11-17 (JST).
[Language contract](../cpp-named-owner-methods.md).

Owning instance snapshots now retain whole named resource arguments by
reference, without copying or early movement. Independent value/fresh-owner
arguments finish before the final borrows and transfers. All named final uses
share an alias check, and every retained name is rechecked for consumption
during argument evaluation. Caller moved state changes only for a consuming
final parameter. Fresh receivers and default/closed-generic adapters retain
their ordinary NoConsume and ownership contracts.

## Permanent workloads

The handwritten Go matrix checks **1,550 input observations × 12 Box payload
types × 18 complete values = 334,800 values per execution mode**. Payloads
are bool, eight fixed-width integers, float32, float64 and owning strings.
Inputs comprise thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds, including repetitions rather than distinct or
exhaustive coverage.

Independent Go pointer-held cells model read/mutable named arguments, adoption,
returned ownership, defaults, repeated readonly aliases, distinct owning-record
arguments, generic copy values and readonly receiver self-aliases. Floating
copies compare complete bits, including NaNs and signed zeros; strings compare
every byte. No floating arithmetic is needed for these copy observations.

Transport checks **120 receiver calls** (60 readonly / 60 mutable), all with
NoConsume, and **132 named resource positions**: 84 readonly borrows,
24 mutable borrows and 24 consuming parameters. Counts include the twelve
retained-receiver default-adapter forwarding calls.

Sixteen executable compositions require `42`. They cover original-storage
mutation, adoption, returned ownership from a temporary receiver, completed
updates before final passing, readonly duplicate/self aliases, mixed named and
fresh owners, generic and default arguments, owning-record arguments,
readonly/mutable/consumed owning arrays and existing live readonly views.

Two resource compositions test named bounded/native owners under all three
passing modes. A consumed bounded owner is returned and retained until scope
exit; the single-slot pool must then be reusable without requesting exhaustion.
The native move-only counter must release its one resource exactly once and
leave zero live instances, including after forwarding through a fresh receiver.

Fourteen invalid sources reject const source/receiver mutation, live views,
source consumption during value evaluation, post-call reuse, reuse after a
fresh-receiver call, duplicate mutable/consuming aliases, receiver/argument
exclusive aliases, unstaged enclosing conflicts, indirect consumption followed
by reuse, partial fields, receiver-construction consumption of a later named
argument and a fresh argument that consumes another retained name. Raw
frontend transport must succeed and KIR must reject; invalid targets are never
executed.

The scalar allocation probe runs **1,024 evaluations × 193 named-owner calls =
197,632 calls**, checking 4,096 scalar values against handwritten Go checksum
**7771643922100790147**. It requires at most **two payload allocations per
evaluation**, balanced releases and no more than **two additional simultaneously
live payloads**. The two allocations are the initial receiver Box and a separate
named Box reused through 192 updates and transferred on the last call. No
per-call owner wrapper allocation is permitted. Compiler elision is allowed.
Matching throwing/nothrow allocation/deletion hooks are used; Valgrind retains
the checksum workload without allocator-counter assertions. These are
allocation-growth limits, not runtime speed measurements.

Compiler memory workloads contain **34 module graphs**: typed matrix, scalar
probe, sixteen compositions, two resource compositions and fourteen invalid KIR
programs. Ordinary and instrumented frontend output must match byte for byte.
A separate CLI test compiles and runs the published example.

KIR tests cover all five concrete owner families in each of the three modes,
with both named and fresh receivers. They verify original-storage reference
emission, final consume moves, moved-state updates, canonical transport,
completed updates before final passing, final alias grouping, readonly
capabilities, live views, borrowed-input consumption rejection and enclosing
exclusive-use footprints. Previous fresh-owner, generic, NoConsume and
sequencing tests retain their separate checks.

## Verification policy

Kenbi runs before any C++ compiler or generated-program build, using static-only
double-free, unchecked-index and uninitialized-read positive controls. Every
frontend translation unit requires file-wide ownership, bounds and
initialization, no unchecked names and no unsafe vouches. Scope entries are
recorded separately from modeled memory-flow counters.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. The
instrumented frontend is built independently from its ordinary snapshot.
ASan uses non-PIE, DWARF4 and `detect_leaks=0`; Valgrind checks all leak kinds
with full leak checks and error exit 99. LSan runs only after its runtime control
succeeds, and a skip supplies no leak-free evidence. No runtime crash or
allocation-exhaustion workload is introduced.

## Executed feature results

All nine new source groups passed:

| Group | Executed result |
| --- | --- |
| Preflight | All 18 positive graphs accepted, with canonical transport and C++ emission |
| Contracts | 120 NoConsume receiver calls and 132 named resource positions retained their expected modes |
| Typed Go comparison | All 334,800 complete values matched in each of five working native modes |
| Allocation probe | Checksum, two-allocation ceiling, two-live-payload ceiling and balanced releases passed |
| Compositions | All 16 returned 42 in each working mode |
| Rejections | All 14 invalid sources rejected by KIR after normal raw frontend transport |
| Resources | Both named bounded/native compositions passed all five working modes |
| Compiler memory | All 34 graphs passed independent ASan/UBSan and full Valgrind, with identical ordinary/instrumented output |
| CLI | Example returned 42 in all five working modes |

The complete targeted **36-group** source/regression selection passed. It
retained the previous generic-owner-method **316,200-value/state** Go comparison
and all **32 compiler graphs**, the fresh-argument **223,200-value** comparison,
the temporary-receiver **204,600-value** comparison, native control/resource
checks with **16 compiler graphs**, and owning-method, receiver-snapshot,
default-adapter and scalar-reference regressions. These input sets may overlap
and are not summed into language coverage.

The fresh release-built Kenbi checked **200 translation units / 636 reported
function-name entries** with the three mandatory file-wide axes, no unchecked
names and no unsafe vouches. Implementation `memoryFunctions` and `verified`
counters were zero; those scope entries are not reported as memory-flow proofs.

All **29 selected KIR groups** passed. Coverage-report, sourcecompiler,
sourcecli and Hakuryu CLI package tests passed, as did targeted `go vet` on
those packages and KIR. These are selected checks, not every repository test.

The separately generated CLI program also returned 42 under ordinary O2,
ASan/UBSan and full Valgrind. Its Kenbi gate checked **33 reported function-name
entries** on the three mandatory axes before compilation, with zero findings or
unsafe vouches. Valgrind reported **0 errors and 0 bytes in 0 blocks at exit**.
The checker separately reported 9 modeled memory functions, 9 adopted and
7 verified, with `operator=` in its trusted frontier. These flow counters are
not the 33 function-name scope entries and are not a complete proof claim.

LSan runtime controls reported ptrace incompatibility, so those variants were
skipped and provide no leak-free evidence. Full Valgrind is the working leak
check in this run.

## Source provenance

Kenbi was freshly release-built from captured current-source/package metadata,
package version 0.1.2. Canonical manifests are sorted-key, two-space-indented
UTF-8 JSON filename/SHA-256 maps without a trailing newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `3157cca0e8116f3e1c6cd9aaf74b0bc50507226ef8ca0eb229e3cc2b0727015f` |
| Flat production KIR Go, excluding tests | 281 | `08fd3c43555cc9ddd51a30a91372a65dffd8dbf5a4718a6cc522e37fbd1de3c1` |
| Kenbi source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency sources | 7 | `7fea086ab384ec4555a8927d24d2e3839ae5d660e25950c43579ea066773709e` |

The ordinary compiler snapshot SHA-256 is
`31ffbccd4d1b9a0381b932b71a08660bff08e4ab5b9dd5b1712f2a64d31d0266`.
Reuse checks source/compiler/flags/binary consistency, not artifact authenticity;
each source test process retains its current-source Kenbi gate. Instrumented
builds never reuse the ordinary binary.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The selected low-level correspondence inventory stays **6 complete /
22 partial / 9 pending out of 37**; all 18 high-level goals remain partial.
Named-root owner composition expands usable class/ownership scopes without
closing broad C++ language goals. These work-list counts are not a C++ grammar
percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`named_owner_methods_*_test.go` source tests and
`kir/snapshot_named_owners_test.go`.

## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, logs and
build caches were removed after verification. The deleted tree accounted for
**454,356,992 allocated bytes (433.31 MiB)**, measured as
`st_blocks × 512` over unique device/inode pairs before removal. Absence of
the exact owned temporary tree was confirmed; unrelated temporary files were
not removed. Permanent tests, example and verification reports remain in the
project.
