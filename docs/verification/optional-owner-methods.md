# Optional invocation of owning methods

Run date: 2026-11-18 (JST).
[Language contract](../cpp-optional-owner-methods.md).

Optional invocation of a declared owning method or its immutable scope-local
bound identity performs an ordinary checked direct call and discards its
result. It preserves the selected method's NoConsume receiver, concrete
argument modes, default/rest/generic resolution and receiver staging. No
ownership-bearing function-pointer ABI or heap closure environment is added.
Function-valued fields and nullable getters still use the runtime null gate,
including suppression of argument evaluation when the callable is null.

## Permanent workloads

The independent handwritten Go matrix checks **1,550 input observations ×
12 payload types × 21 complete values = 390,600 values per execution mode**.
Payloads are bool, eight fixed-width integers, float32, float64 and owning
strings. Inputs include thirteen boundary seeds, 1,025 consecutive seeds and
512 deterministic random seeds, including repetitions. This is not exhaustive
input coverage. Floating copies compare complete bits, including NaNs and
signed zeros; strings compare every byte.

Go methods and closures retain pointer-held receivers, share alias state and
explicitly clear adopted source Box slots. Observations cover direct and bound
calls, aliases, readonly receiver/mutable arguments, consumed arguments,
discarded owned results, defaults, closed generics, explicit/spread/empty rest
arguments, fresh receivers and owning-array argument updates. Go is handwritten
rather than compiler-generated.

Transport contracts require **456 NoConsume calls** (156 readonly and 300
mutable), **228 discarded direct calls**, **12 discarded Box results**, twelve
fresh receivers, sixty mutable and twelve readonly owning-record declarations.
Observed matrix functions must contain no optional/indirect/function-reference
nodes or private frontend discard wrappers.

Twenty-one executable compositions require `42`. They cover direct and bound
forms, parentheses and aliases, default adapters, explicit generics, rest/spread,
readonly receiver mutation of independent arguments, owner adoption, fresh
owning fields, discarded Box results, owning-array receiver defaults,
conditional call statements and a receiver factory evaluated once. Nullable
function fields and getters on owning classes must suppress argument side
effects when null. An empty-rest bound method must still execute.

Twelve invalid sources reject const receiver mutation, mutation with a live
view, named-record partial consumption, receiver consumption while evaluating
arguments, source use after binding, consumed argument reuse, result use as an
initializer/return/arithmetic value, incorrect argument types, replacement type
arguments on a bound identity and violated generic constraints. The first six
pass raw frontend transport and reject in KIR; the last six reject in the
frontend. Invalid programs are never executed.

Two resource compositions require immediate cleanup of discarded returned
owners. A returned bounded token frees its one-slot pool before a subsequent
allocation in the same scope, without requesting exhaustion. A returned native
wrapper releases exactly once and leaves zero live instances.

The scalar probe performs **1,024 evaluations × 193 calls = 197,632 calls**:
192 optional calls and one retaining ordinary call per evaluation. Its 4,096
values compare against handwritten Go checksum **7771643922100790147**. At
most **195 payload allocations and three simultaneously live payloads** are
allowed per evaluation, with balanced releases. These account for two initial
Boxes and 193 explicitly returned Boxes; the 192 discarded results must be
destroyed before the next call. Matching throwing/nothrow allocation hooks are
used; compiler elision is allowed. Valgrind keeps the checksum workload without
allocation-counter assertions. These limits measure allocation growth, not
runtime speed.

Compiler memory workloads contain **37 source graphs**: the typed/scalar
programs, twenty-one compositions, two resource compositions and twelve invalid
programs. Independently instrumented and ordinary compiler output must match
byte for byte, including frontend diagnostics. CLI tests compile the published
example through the executable output command.

## Verification policy

A release-built current-source Kenbi checks all frontend implementation
translation units before C++ compilation. Static-only double-free,
unchecked-index and uninitialized-read controls must detect their defects.
Every implementation file requires file-wide ownership, bounds and
initialization, all reported function names checked, no unchecked names and no
unsafe vouches.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind.
ASan uses non-PIE, DWARF4 and `detect_leaks=0`. Valgrind checks all leak kinds
with full leak checks and error exit 99. LSan is attempted only after its
runtime control succeeds; a skip supplies no leak evidence. No intentional
runtime crash or allocation-exhaustion workload is introduced. The compiler
memory build is independent; ordinary snapshot reuse checks source, compiler,
flags and binary hashes.

Discard validation accepts a fresh scalar owner constructor or call result.
Discarding an existing owner, `std::move` expression or owning field cannot
pretend to release it: a C++ cast to void alone creates no temporary. Existing
owning-array, record, bounded and native restrictions remain in force. Discarded
call results still transfer consuming input arguments and reject later reuse.

## Static checks

The fresh Kenbi 0.1.3 release checked **202 translation units / 639 reported
function-name entries** with all three mandatory file-wide axes, no unchecked
names and no unsafe vouches. Its implementation `memoryFunctions` and
`verified` counters were zero; scope entries are separate from modeled
memory-flow proofs. All **45 selected KIR groups** passed, including fresh Box
discard transport, rejection of non-temporary discards and retained transfers.

A subsequent Kenbi source update was captured into a second independent
release build. That checker also passed the positive controls and the same
complete 202-unit / 639-entry gate. Both checker source manifests are recorded
below; the source tests used the initial capture, and the refreshed checker
separately rechecked the generated CLI program.

Coverage-report, sourcecompiler, sourcecli and Hakuryu CLI package tests passed,
as did selected `go vet` checks on those packages and KIR. CMake configured
with Clang; its manifest parity test includes all 202 implementation units
exactly once. These are selected checks, not every repository test or a
separate full CMake release build.

The separately generated CLI program passed a **32-entry** Kenbi scope gate
before compilation, with no findings or unsafe vouches. Both checker builds
reported 8 modeled memory functions, 8 adopted and 8 verified, with an empty
trusted frontier. These counters are separate from the function-name scope
entries and are not a complete proof claim. The program returned 42 under
ordinary O2, ASan/UBSan and full Valgrind. Valgrind reported **0 errors and
0 bytes in 0 blocks at exit**.

## Executed feature checks

| Group | Executed result |
| --- | --- |
| Preflight | All 23 positive graphs accepted with canonical transport and C++ emission |
| Contracts | 456 NoConsume receiver calls, 228 discarded direct calls and twelve discarded Box results verified |
| Typed Go comparison | All 390,600 complete values matched in each of five working native modes |
| Allocation probe | Go checksum, 195-allocation / three-live-payload ceilings and balanced releases passed |
| Compositions | All 21 returned 42 in each working mode |
| Rejections | All 12 invalid programs rejected at the expected frontend/KIR boundary |
| Resources | Both bounded/native compositions passed all five working modes |
| Compiler memory | All 37 graphs passed independent ASan/UBSan and full Valgrind, with identical ordinary/instrumented output |
| CLI | Published example returned 42 in all five working modes |

All nine new source groups and the complete targeted **49-group**
source/regression selection passed. Retained checks cover bound owning methods,
owning arguments/defaults, stable/temporary fields, receiver snapshots, native
resources, scalar references and nullable/source/generic optional calls.
Retained captured, generic, known-target and source optional-call suites passed
their respective **61, 93, 34 and 191 compiler graphs** under independent
ASan/UBSan and full Valgrind. Saved rest-method and native-resource control
suites also passed their respective **40 and 16 compiler graphs**. These counts
are separate workloads, not a language coverage percentage.

LSan runtime controls reported ptrace incompatibility. Skipped variants provide
no leak-free evidence; full Valgrind is the working leak check in this run.

## Source provenance

Canonical manifests are sorted-key, two-space-indented UTF-8 JSON
filename/SHA-256 maps without a trailing newline. Dependency paths are relative
to the captured package source directory.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 367 | `e5e320ad515b5c36fdb2b4265d0fce55422eabcd272189b4583cc10ecb1113a7` |
| Flat production KIR Go, excluding tests | 284 | `c18bea0b72b11fff5b34a1801c326200e401a7b25314fe2f017cfc2ac85785e2` |
| Kenbi source/package metadata | 22 | `9aec03cdb76063da89f8e5392790286fccc60059934c8e5063497f4815bb7a3e` |
| Refreshed Kenbi source/package metadata | 22 | `853c9233db4af590f48128151aa2a8e9226ec7388c425d8ebe890aad23b4fc8e` |
| Checksums dependency sources | 7 | `5fa2cc448daaeeeff78c611cf8afc124e168a8f3a3f2934a17d370ccf1ac927d` |

Ordinary compiler snapshot SHA-256:
`d49463ea49ffeceb5e983bb4b77bb74fc4a75cdb61bb673a1f22b3b8b7ab8557`.
The CMake build manifest file SHA-256 is
`25aea27c1404e50a00d93f56e53e67960a50aadb8d641c65c13a3a9b31038951`.
Fingerprints check recency and integrity, not artifact authenticity. Each source
test process retains its current-source Kenbi gate.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The selected low-level inventory stays **6 complete / 22 partial /
9 pending out of 37**; all eighteen high-level goals remain partial. This
extends usable class/closure/ownership composition without closing their broad
goals. Work-list counts are not a C++ grammar percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md) and permanent
`optional_owner_methods_*_test.go` tests.


## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, CMake output,
logs and build caches were removed after verification. The final deleted tree
accounted for **397,586,432 allocated bytes (379.17 MiB)**,
measured as `st_blocks × 512` over unique device/inode pairs before removal.
Absence of the exact owned temporary tree was confirmed. Permanent tests,
example and verification reports remain in the project.
