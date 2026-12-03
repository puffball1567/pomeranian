# Scope-local bound methods with owned receivers

Run date: 2026-11-17 (JST).
[Language contract](../cpp-bound-owner-methods.md).

A bound owning method moves its whole receiver once into private local storage.
Immutable aliases invoke the checked target with that same storage and normal
NoConsume borrows. Private frontend callable identities are removed before KIR
emission; ownership-bearing function-pointer ABI restrictions remain in place.
Original source moves, live views, consumed arguments and NoConsume roots retain
ordinary validation. Escaping and recapture are not enabled by this profile.

## Permanent workloads

The handwritten Go matrix checks **1,550 input observations × 12 payload types
× 23 complete values = 427,800 values per execution mode**. The types are bool,
eight fixed-width integers, float32, float64 and owning strings. Inputs include
thirteen boundary seeds, 1,025 consecutive seeds and 512 deterministic random
seeds, including repetitions rather than distinct or exhaustive coverage.
Float copies compare complete bits, including NaNs and signed zeros; strings
compare every byte.

Independent Go closures retain one pointer-held receiver per binding. Aliases
share that receiver; adoption explicitly clears the transferred source Box
slot. Observations cover readonly invocation, repeated mutation, previous
receiver values, mutable/consumed Box arguments, returned Box ownership past
the receiver scope, defaults, closed generics, rest arrays/spreads and owning
array receiver state. The oracle is handwritten rather than generated Go.

Transport contracts require **120 private mutable receiver declarations**,
12 readonly source receiver declarations and **228 NoConsume receiver calls**:
24 readonly and 204 mutable. The 120 captured roots have invocation-count
histogram **36 roots called once / 60 twice / 24 three times**. Calls must use
their retained variable; no indirect/function-reference nodes may escape in
these executable bodies. Aliases must not create a second receiver owner.

Twenty-one executable compositions require `42`. They cover direct/parenthesized
calls, mutable aliases, fresh/named receivers, value-only annotations,
overload selection, closed generics/rest/defaults, Box and owning-array state,
concrete owner arguments, stable and temporary field arguments, returned owners,
single evaluation of a receiver factory, independent source reinitialization,
nested lexical shadows and a void-returning method.

Twelve invalid sources reject post-bind source use, binding a source twice,
transfer with a live view, moving a NoConsume receiver into a bound method,
post-call use of a consumed owner argument, conflicting final owner aliases,
recapture, return/array/higher-order escape, mutable callable bindings and
violated generic constraints. The first six pass raw frontend transport and
reject in KIR; the remaining six reject in the frontend. Invalid programs are
never executed.

Two resource compositions test concrete bounded/native parameters and owning
results. A returned bounded owner must release its single-slot pool before
reuse without requesting exhaustion. A native resource returned through a bound
method must release exactly once and leave zero live instances after scope exit.

The scalar allocation workload performs **1,024 evaluations × 193 calls =
197,632 calls**, checking 4,096 values against handwritten Go checksum
**15548205513331482499**. It permits at most **one payload allocation and one
additional simultaneously live payload per evaluation**, with balanced releases.
The sole explicit Box is captured once and reused through 193 updates across
two aliases. No per-bind environment or per-call owner allocation is permitted;
compiler elision is allowed. Matching throwing/nothrow allocation hooks are
used. Valgrind retains the checksum workload without counter assertions. These
limits describe allocation growth, not runtime speed.

Compiler memory workloads contain **37 source graphs**: typed/scalar programs,
twenty-one compositions, two resource compositions and twelve invalid programs.
Ordinary and independently instrumented compiler output must match byte for
byte, including frontend rejection diagnostics. Separate CLI tests compile the
published example.

## Verification policy

A current-source release-built Kenbi checks all implementation translation
units before C++ compilation. Static-only double-free, unchecked-index and
uninitialized-read controls must detect their defects. Every implementation
file requires file-wide ownership, bounds and initialization, all reported
function names checked, no unchecked names and no unsafe vouches.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. ASan uses
non-PIE, DWARF4 and `detect_leaks=0`. Valgrind checks all leak kinds with full
leak checks and error exit 99. LSan runs only after its runtime control succeeds;
a skip supplies no leak-free evidence. No intentional runtime crash or
allocation-exhaustion workload is introduced. The instrumented compiler is
built independently; ordinary reuse checks source/compiler/flags/binary hashes.

## Static checks

The fresh release-built Kenbi checked **201 translation units / 638 reported
function-name entries** with all three mandatory file-wide axes, no unchecked
names and no unsafe vouches. Its implementation `memoryFunctions` and
`verified` counters were zero; scope entries are not modeled memory-flow proofs.
All **37 selected KIR groups** passed their existing NoConsume, transfer,
reference, alias and argument-sequencing checks.

## Executed feature checks

| Group | Executed result |
| --- | --- |
| Preflight | All 23 positive graphs accepted with canonical transport and C++ emission |
| Contracts | 120 private receiver owners, 228 NoConsume calls and shared alias storage verified |
| Typed Go comparison | All 427,800 complete values matched in each of five working native modes |
| Allocation probe | Go checksum, one-allocation/live-payload ceiling and balanced releases passed |
| Compositions | All 21 returned 42 in each working mode |
| Rejections | All 12 invalid programs rejected at the expected frontend/KIR boundary |
| Resources | Both bounded/native compositions passed all five working modes |
| Compiler memory | All 37 graphs passed independent ASan/UBSan and full Valgrind, with identical ordinary/instrumented output |
| CLI | Published example returned 42 in all five working modes |

All nine new groups and the complete targeted **48-group** source/regression
test selection passed. Retained checks cover copyable bound methods, captures,
method evaluation order/library use, generic/owning methods, named/stable/fresh
owner arguments, defaults, receiver snapshots and scalar references. The
existing saved rest-method suite compared **512 pairs × 12 payload families ×
38 complete observations = 233,472 values per working mode**, retained its
212-input full-byte effects comparison and passed all **40 compiler graphs**.
Native resource controls also passed all **16 compiler graphs**. These test
counts are separate from the source capability inventory and are not summed
into language coverage.

Coverage-report, sourcecompiler, sourcecli and Hakuryu CLI package tests passed,
as did targeted `go vet` on those packages and KIR. CMake configured with Clang;
the manifest parity check confirms its target includes all 201 implementation
translation units exactly once. These are selected checks, not every repository
test or a separate full CMake release build.

The separately generated CLI example passed its own **32-entry** Kenbi scope
gate before compilation, with no findings or unsafe vouches. The checker also
reported 8 modeled memory functions, 8 adopted and 8 verified, with an empty
trusted frontier. Those counters are separate from the function-name scope
entries and are not a complete proof claim. The program returned 42 under
ordinary O2, ASan/UBSan and full Valgrind. Valgrind reported **0 errors and
0 bytes in 0 blocks at exit**.

LSan runtime controls reported ptrace incompatibility. Skipped variants provide
no leak-free evidence; full Valgrind is the working leak check in this run.

## Source provenance

Canonical manifests are sorted-key, two-space-indented UTF-8 JSON
filename/SHA-256 maps without a trailing newline. Dependency paths are relative
to the captured package source directory. Kenbi package version is 0.1.3.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 365 | `4daae5572251ac03f238a68115ab58e370c18f8c0b315d96700d14cfe74c8fc2` |
| Flat production KIR Go, excluding tests | 283 | `2658ea01e47e864f26dd7a8ed757f2bde1fc04b07effa527e790154f60e1d4fd` |
| Kenbi source/package metadata | 22 | `9aec03cdb76063da89f8e5392790286fccc60059934c8e5063497f4815bb7a3e` |
| Checksums dependency sources | 7 | `5fa2cc448daaeeeff78c611cf8afc124e168a8f3a3f2934a17d370ccf1ac927d` |

Ordinary compiler snapshot SHA-256:
`346b0494c8b11d02accb795bf374bb7cfe2c21a5eed211e3fe64a9231907dd05`.
The CMake build manifest file SHA-256 is
`f119dddba652271a1febc58281466a6b193184edf55613aaf93b3a4f260f4c8e`.
Fingerprints check recency and integrity, not artifact authenticity. Each source
test process retains its current-source Kenbi gate.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The selected low-level inventory stays **6 complete / 22 partial /
9 pending out of 37**; all 18 high-level goals remain partial. This extends
usable class/closure/ownership composition without closing their broad goals.
Work-list counts are not a C++ grammar percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`bound_owner_methods_*_test.go` tests and the separate
[owning instance method contract](../cpp-owned-methods.md).


## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, CMake output,
logs and build caches were removed after verification. The final deleted tree
accounted for **430,649,344 allocated bytes (410.70 MiB)**,
measured as `st_blocks × 512` over unique device/inode pairs before removal.
Absence of the exact owned temporary tree was confirmed. Permanent tests,
example and verification reports remain in the project.
