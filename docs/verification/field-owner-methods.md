# Owning fields borrowed through instance calls

Run date: 2026-11-17 (JST).
[Language contract](../cpp-field-owner-methods.md).

Independent temporary-root support was subsequently extended in the
[temporary field profile](temporary-field-methods.md); this report records the
original stable-root boundary and its source fingerprints.

Owning instance calls can retain direct Box/owning-array fields of stable
named records. The compiler captures the root by reference, finishes independent
arguments, then binds the current field. A value argument can replace the field
without leaving a reference to its previous payload. Validation rechecks root
liveness, mutable capability, live views and final receiver/argument aliases.
Partial field consumption remains rejected.

## Permanent workloads

The independent handwritten Go matrix checks **1,550 input observations × 12
payload types × 18 complete values = 334,800 values per execution mode**.
Payloads are bool, eight fixed-width integers, float32, float64 and owning
strings. Inputs include thirteen boundary seeds, 1,025 consecutive seeds and
512 deterministic random seeds. Repetitions are observations, not distinct or
exhaustive coverage. Float copies compare complete bits, including NaNs and
signed zeros; strings compare every byte.

The Go oracle uses stable Box slots so replacement changes the resource seen
through the retained slot. It independently models readonly/mutable fields,
receiver reads, field replacement during value evaluation, default arguments,
closed generic values, two readonly fields from one record, readonly receiver
self-aliases and separately returned owner copies.

Transport contracts count **108 NoConsume receiver calls**: 60 readonly and
48 mutable. They contain **108 projected resource positions**: 72 readonly
borrows and 36 mutable borrows, plus 12 named readonly forwarding positions
inside default adapters. No projected position may become consuming.

Sixteen executable compositions require `42`. They cover named/fresh receivers,
readonly/mutable Box fields, late field replacement, returned owner construction,
readonly receiver/field self-aliases, repeated readonly fields, distinct-root
mixed borrows, closed generic/default arguments, existing readonly live views,
owning-array fields and whole-array replacement during value evaluation.

Twelve invalid sources must pass raw frontend transport and then reject in KIR:
const source/receiver mutation, mutation with a live view, source consumption
during argument evaluation, exclusive receiver/field aliases, exclusive uses of
different fields from one root, Box/array partial consumption, an unstaged
enclosing conflict, field borrowing alongside whole-root consumption,
post-move use and temporary projected roots. Invalid targets are never executed.

Bounded/native compositions mix a borrowed field with another named resource.
They check mutation and consumption/return through a fresh receiver. The
single-slot bounded pool must become reusable after scope exit without
requesting exhaustion. The move-only native counter must release exactly once
and leave zero live instances.

The scalar allocation workload performs **1,024 evaluations × 193 calls =
197,632 calls**, checking 4,096 values against handwritten Go checksum
**7771643922100790147**. It requires at most **three payload allocations per
evaluation**, balanced releases and at most **three additional simultaneously
live payloads**. These cover initial receiver/source Boxes and one field
replacement, rather than per-call wrapper or payload copies. Compiler elision
is allowed. Matching throwing/nothrow allocation hooks are used; Valgrind
retains the checksum workload without counter assertions. These limits measure
allocation growth, not runtime speed.

Compiler memory workloads contain **32 source graphs**: typed/scalar programs,
sixteen compositions, two resource compositions and twelve invalid KIR inputs.
Ordinary and independently instrumented compiler output must match byte for
byte. KIR unit tests additionally exercise canonical transport, deferred member
binding, source/receiver capabilities, source moves during value evaluation,
Box/array mode selection and whole-root alias grouping.

## Verification policy

A current-source release-built Kenbi checks the full compiler inventory before
any C++ compilation. Static-only double-free, unchecked-index and uninitialized
read controls must detect their defects. Every implementation translation unit
requires file-wide ownership, bounds and initialization, with all reported
function names checked, no unchecked names and no unsafe vouches.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. ASan uses
non-PIE, DWARF4 and `detect_leaks=0`. Valgrind enables all leak kinds, full leak
checks and error exit 99. LSan runs only if its runtime control succeeds; a
skip supplies no leak-free evidence. No runtime crash or allocation-exhaustion
workload is introduced. The instrumented compiler is built independently;
only ordinary builds reuse a source/compiler/flags/binary-checked snapshot.

## Executed feature results

| Group | Executed result |
| --- | --- |
| Preflight | All 18 positive graphs accepted, with canonical transport and C++ emission |
| Contracts | 108 NoConsume receiver calls, 108 borrowed fields and 12 named forwarding positions retained their expected modes |
| Typed Go comparison | All 334,800 complete values matched in each of five working native modes |
| Allocation probe | Checksum, three-allocation/live-payload ceilings and balanced releases passed |
| Compositions | All 16 returned 42 in each working mode |
| Rejections | All 12 invalid sources rejected by KIR after normal raw frontend transport |
| Resources | Both bounded/native compositions passed all five working modes |
| Compiler memory | All 32 final graphs passed independent ASan/UBSan and full Valgrind, with identical ordinary/instrumented output |
| CLI | Published example returned 42 in all five working modes |

The **39-group** source/regression selection was run, followed by a successful
focused rerun of the finalized resource and compiler-memory groups. Every
selected group has a passing result. The native resource composition evaluates
its scalar delta before mutation, preserving the ordinary restriction on
conflicting uses in an unstaged expression.

Retained checks include named-owner borrowing/consumption and all **34 compiler
graphs**, native resource controls and all **16 compiler graphs**, the previous
generic-owner **316,200-value/state** Go comparison, fresh-owner **223,200-value**
comparison, temporary-receiver **204,600-value** comparison, owning methods,
receiver snapshots, defaults and scalar references. These overlapping input
sets are not summed into language coverage.

The fresh release-built Kenbi checked **200 translation units / 637 reported
function-name entries** with all three mandatory file-wide axes, no unchecked
names and no unsafe vouches. Implementation `memoryFunctions` and `verified`+counters were zero; scope entries are not presented as modeled memory proofs.

All **32 selected KIR groups** passed. Coverage-report, sourcecompiler,
sourcecli and Hakuryu CLI package tests passed, as did targeted `go vet` on
those packages and KIR. These are selected checks, not every repository test.

A separately generated CLI program passed its own **33-entry** Kenbi scope
gate before compilation, with zero findings or unsafe vouches. The checker
also reported 9 modeled memory functions, 9 adopted and 9 verified, with an
empty trusted frontier. Those counters are separate from the function-name
scope entries and do not constitute a complete proof of the program. It
returned 42 under ordinary O2, ASan/UBSan and full Valgrind. Valgrind reported
**0 errors and 0 bytes in 0 blocks at exit**.

LSan runtime controls reported ptrace incompatibility, so those variants were
skipped and provide no leak-free evidence. Full Valgrind is the working leak
check in this run.

## Source provenance

Canonical manifests are sorted-key, two-space-indented UTF-8 JSON
filename/SHA-256 maps without a trailing newline. Kenbi package version is 0.1.2.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `ab58efcc09eaac87d467d69e1c225ed9554ef60ab8bf8108a1251a623d00301a` |
| Flat production KIR Go, excluding tests | 282 | `0579b12e8064588a10419835eb19f7fa120c8eb64c27d3b4a85aa51dda15b476` |
| Kenbi source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency sources | 7 | `7fea086ab384ec4555a8927d24d2e3839ae5d660e25950c43579ea066773709e` |

Ordinary compiler snapshot SHA-256:
`907335788a4abd7544be01548bade71bef1403523c8b95b6d07791aaa96c9ac3`.
These fingerprints check recency and integrity, not artifact authenticity.
Each source test process retains its current-source Kenbi gate.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The selected low-level inventory stays **6 complete / 22 partial /
9 pending out of 37**; all 18 high-level goals remain partial. Field borrowing
expands usable class/ownership composition without closing those broad goals.
These work-list counts are not a C++ grammar percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`field_owner_methods_*_test.go` tests and `kir/snapshot_owner_fields_test.go`.


## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, logs and
build caches were removed after verification. The deleted tree accounted for
**464,801,792 allocated bytes (443.27 MiB)**, measured as
`st_blocks × 512` over unique device/inode pairs before removal. Absence of
the exact owned temporary tree was confirmed. Permanent tests, example and
verification reports remain in the project.
