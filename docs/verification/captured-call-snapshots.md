# Argument snapshots for borrowed local callables

Run date: 2026-11-18 (JST).
[Language contract](../cpp-captured-call-snapshots.md).

Calls through scope-local borrowed receiver environments finish independent
value arguments before establishing their final receiver borrows. Environments
may contain several stable NoConsume receivers after ordinary immutable value
captures. All final roots participate in one alias/liveness check. Named
resources retain identity; independent owner temporaries are materialized once;
stable and temporary owning fields retain their roots through invocation.
Field selection follows independent argument evaluation.

The existing `snapshotArguments` contract is reused without a new KIR schema
field or public callable ABI. Single-leading-receiver and multi/shifted-receiver
profiles share C++ operand staging. Receiver copying, reference counts and heap
closure environments are not introduced. Array/rest construction of independent
copy-value elements completes transient nonconsuming borrows per element;
ownership-bearing/reference elements retain their restrictions.

## Permanent workloads

The independent handwritten Go matrix checks **1,550 input observations ×
12 payload types × 18 complete values = 334,800 values per execution mode**.
Payloads are bool, eight fixed-width integers, float32, float64 and strings.
Inputs include thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds, including repetitions rather than distinct or
exhaustive coverage. Floating copies compare complete bits, including NaNs
and signed zeros; strings compare every byte.

Go closures retain pointer-held receivers and use Go's ordinary ordered
argument evaluation. Explicit adoption clears the transferred source Box slot.
Observations cover nested calls on one receiver, value-prefixed environments,
multiple receivers, optional calls, mutable/consumed owner arguments, generic
bindings, rest packs, returned owners and defaults that themselves call the
retained method. The oracle is handwritten rather than generated Go.

Matrix entry contracts require **312 NoConsume calls / 324 receiver argument
positions**, twelve readonly and 312 mutable positions. All 312 calls carry
checked snapshots; twelve calls retain multiple receivers, and sixty have
their first receiver after an ordinary value capture. Receiver arguments must
name retained storage. No optional/indirect/function-reference nodes or private
frontend wrappers may remain in these executable entry functions.

Twenty positive preflight graphs comprise the typed/scalar programs and
eighteen compositions, requiring canonical encode/decode and C++ emission.
The eighteen executable compositions require `42`. They cover ordinary,
parenthesized and immediate nesting, callable aliases, optional/conditional
calls, value-prefix and multiple-receiver layouts, omitted defaults, rest
packing, nested wrappers, returned Box results, consumed/mutable named owners,
stable owning-field borrows and fields transferred from independent temporary
records.

Eight invalid programs reject source use after binding, consumed argument
reuse, receiver escape/rebinding, returned/stored callable escape, incorrect
argument types and use of optional results as values. The first four pass raw
frontend transport and reject in KIR; the remaining four reject in the frontend.
Invalid programs are never executed.

Two resource compositions consume a bounded token or native wrapper only
after an argument reads that same resource. An ordinary immutable scalar
capture precedes the NoConsume receiver. The returned resource is discarded by
optional invocation. A one-slot bounded pool must be immediately reusable in
the same scope, without requesting exhaustion; native counters must report one
release and zero live instances.

The scalar allocation probe performs **1,024 evaluations × 387 receiver calls
= 396,288 calls**, comparing 4,096 values with handwritten Go checksum
**7647309102048554883**. Direct and nested wrappers share one receiver through
repeated nested mutations. At most **one payload allocation and one additional
simultaneously live payload per evaluation** are allowed, with balanced
releases; compiler elision is allowed. Throwing/nothrow allocation hooks have
matching release hooks. Valgrind keeps the checksum workload without counter
assertions. These ceilings measure allocation growth, not runtime speed.

Compiler memory workloads contain **30 source graphs**: typed/scalar programs,
eighteen compositions, two resource compositions and eight invalid programs.
Ordinary and independently instrumented output must match byte for byte,
including frontend rejection diagnostics. CLI tests compile the published
example through the executable output command.

## Verification policy

A current-source release-built Kenbi checks every implementation translation
unit before C++ compilation. Static-only double-free, unchecked-index and
uninitialized-read controls must detect their defects. All implementation files
require file-wide ownership, bounds and initialization, all reported function
names checked, no unchecked names and no unsafe vouches.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. ASan uses
non-PIE, DWARF4 and `detect_leaks=0`; Valgrind checks all leak kinds with full
leak checks and error exit 99. LSan requires a working runtime control; a skip
provides no leak evidence. No intentional runtime crash or allocation
exhaustion is introduced. Instrumented compiler builds are independent;
ordinary reuse checks source, compiler, flags and binary hashes.

## Static and KIR checks

Fresh Kenbi 0.1.3 checked **204 translation units / 643 reported function-name
entries** with all three mandatory file-wide axes, no unchecked names and no
unsafe vouches. Implementation `memoryFunctions` and `verified` were zero;
scope entries are separate from modeled memory-flow proofs.

All **33 selected KIR groups** passed, including canonical multi/shifted-receiver
transport, unmarked-call conflicts, final mutable aliases, readonly roots,
receiver consumption during argument evaluation, exclusion of capabilities,
retained enclosing ordinary-call conflicts and compatible readonly aliases.
Retained NoConsume, generic, named/fresh/field snapshot and temporary-receiver
checks also passed. An existing temporary-field transfer regression now expects
the precise use-after-consume diagnosis after ordered independent operands;
the invalid transfer is still rejected. Independent dynamic-array/rest
construction is covered by a dedicated transport/emission test.

The separate CLI program passed a **33-entry** Kenbi scope gate before
compilation, with no findings or unsafe vouches. Kenbi reported 8 modeled
memory functions, 8 adopted and 8 verified, with an empty trusted frontier.
These counters are separate from function-name scope entries and are not a
complete proof claim. The program returned 42 under ordinary O2, ASan/UBSan
and full Valgrind. Valgrind reported **0 errors and 0 bytes in 0 blocks at exit**.

Coverage-report, sourcecompiler, sourcecli and Hakuryu CLI package tests passed,
as did selected `go vet` checks on those packages and KIR. CMake configured with
Clang; its manifest parity check includes all 204 implementation units exactly
once. These are selected checks, not every repository test or a separate full
CMake release build.

## Executed feature checks

| Group | Executed result |
| --- | --- |
| Preflight | All twenty positive graphs accepted with canonical transport and C++ emission |
| Contracts | 312 snapshotted calls, 324 NoConsume receiver positions, twelve multi-receiver and sixty shifted-receiver calls verified |
| Typed Go comparison | All 334,800 complete values matched in each of five working modes |
| Allocation probe | Go checksum, one-allocation/live-payload ceiling and balanced releases passed |
| Compositions | All eighteen returned 42 in each working mode |
| Rejections | All eight invalid programs rejected at the expected frontend/KIR boundary |
| Resources | Both bounded/native lifetime compositions passed all five working modes |
| Compiler memory | All thirty graphs passed independent ASan/UBSan and full Valgrind, with identical ordinary/instrumented output |
| CLI | Published example returned 42 in all five working modes |

All nine new source groups passed. LSan runtime controls reported ptrace
incompatibility; skipped variants supply no leak evidence. Full Valgrind is
the working leak check in this run.

All **44 selected source/regression groups** have passing results across the
batch and final focused reruns. Retained checks cover borrowed/bound owning
methods, optional calls, named/stable/temporary fields, argument snapshots,
local defaults/rest and nested callable evaluation.

Completed mutation/read expressions that the ordered-value contract now
accepts were promoted from old rejection lists to executable regressions.
The field expression returns `84`, and the nested value-call cases return `2`
and `0`, in all five working modes. The final field/owner-call rejection suites
were rerun with ordinary enclosing calls that still hold conflicting borrows.
These continue to reject. No ownership analyzer or alias check was disabled.

## Source provenance

Canonical manifests are sorted-key, two-space-indented UTF-8 JSON
filename/SHA-256 maps without a trailing newline. Dependency paths are relative
to the captured source directory. Kenbi package version is 0.1.3.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 371 | `a25c361ab2cc6727c52ff218c7b1b14e8be9580db4c15f4a7095ebdeff305bfa` |
| Flat production KIR Go, excluding tests | 289 | `171e552b996e7ecebc68434cba3584f74b290ffa537400754d7423b1a4a1b892` |
| Kenbi source/package metadata | 22 | `7e490a1107721e40217730eb6268e180bf1710215660ae385c408f320492b495` |
| Checksums dependency sources | 7 | `5fa2cc448daaeeeff78c611cf8afc124e168a8f3a3f2934a17d370ccf1ac927d` |

Ordinary compiler snapshot SHA-256:
`41d4346885b7376453485157fe74c879e18018fcef3365e86eb3b2217faf6ab0`.
CMake build manifest SHA-256:
`57ba2b1e10ecfc9c47fbc67154c25dc427bf1472a7f695cd46274bb6b1212a18`.
Fingerprints check recency and integrity, not artifact authenticity. Each source
test process retains its current-source Kenbi gate.

## Progress accounting

The source inventory stays **2 complete / 46 partial / 0 pending out of 48**.
The selected low-level inventory stays **6 complete / 22 partial / 9 pending
out of 37**; all eighteen high-level goals remain partial. This expands usable
class/closure/ownership composition without closing those broad goals.
Work-list counts are not C++ grammar coverage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`captured_call_snapshots_*_test.go` tests and
`kir/snapshot_captured_calls_test.go`.


## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, CMake output,
logs and build caches were removed after verification. The final deleted tree
accounted for **608,821,248 allocated bytes (580.62 MiB)**,
measured as `st_blocks × 512` over unique device/inode pairs before removal.
Absence of the exact owned tree was confirmed. Permanent tests, example and
verification reports remain in the project.
