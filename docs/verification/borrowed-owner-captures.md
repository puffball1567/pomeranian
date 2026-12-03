# Borrowed receiver environments in local arrows

Run date: 2026-11-18 (JST).
[Language contract](../cpp-borrowed-owner-captures.md).

Local immutable arrows can capture owning bound method identities and further
nonescaping wrappers. Retained receivers enter private lifted functions as
NoConsume parameters; readonly or mutable borrowing is inferred through the
ordinary KIR call graph. Aliases of one receiver deduplicate to one environment
slot. Independent receivers remain distinct. Receiver ownership stays in the
original lexical scope, without owner clones, reference counts or heap closure
environments. Ordinary ownership-bearing function-pointer ABI remains guarded.

Independent binary operands and fixed-array elements containing nonconsuming
calls can complete their transient borrows in source order. Binary emission
materializes value snapshots; array emission retains ordered braced
initialization. Reference/capability results are excluded. Transfers remain
visible to later-use validation, and enclosing ordinary call borrows retain
their conflicts. Short-circuit operators remain lazy. Generated sequencing
lambdas do not impose `noexcept` on potentially throwing calls.

## Permanent workloads

The independent handwritten Go matrix checks **1,550 input observations ×
12 payload types × 15 complete values = 279,000 values per execution mode**.
Payloads are bool, eight fixed-width integers, float32, float64 and strings.
Inputs include thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds, including repetitions rather than distinct or
exhaustive coverage. Floating copies compare complete bits, including NaNs
and signed zeros; strings compare every byte.

Go closures keep one pointer-held receiver per method binding. Nested wrappers
and aliases call that same receiver. Observations cover direct/original calls
between wrappers, multi-level wrappers, two aliases of one receiver in ordered
array elements, captured/defaulted values, closed generic methods, rest/spread
and empty rest calls, readonly receivers and optional invocation. The Go logic
is handwritten rather than compiler-generated.

Transport contracts require **96 NoConsume captured receiver parameters**:
12 readonly and 84 mutable, including existing default adapters. Matrix entry
functions require **180 NoConsume calls**, twelve readonly and 168 mutable.
Arguments must name retained storage, and no optional/indirect/function-reference
nodes or private frontend wrappers may remain in those bodies. The parameter
count also checks that multiple aliases do not duplicate one receiver slot.

Twenty source preflight graphs comprise the typed/scalar programs and eighteen
compositions. Each must survive canonical encode/decode and C++ emission.
The eighteen executable compositions require `42`, covering readonly/mutable
wrappers, callable aliases/annotations, immediate/parenthesized invocation,
multi-level and nested lexical captures, owner alias deduplication, independent
receivers, ordered binary calls, defaults, closed generic methods, forwarded
outer generic arguments, rest/spread/optional calls, lexical value shadowing
and owning-array receiver state.

Twelve invalid programs check source use after binding, consumed argument
reuse, receiver ownership escape/rebinding, returned/stored/higher-order
escaping callables, array-callback transport, mutable callable bindings,
incorrect argument types, use of optional results as values and replacement
type arguments. The first four pass raw frontend transport and reject in KIR;
the last eight reject in the frontend. Invalid programs are never executed.

Two concrete resource compositions forward a bounded token or native wrapper
through a local arrow, returning that owner to an optional invocation for
immediate destruction. A one-slot bounded pool must be reusable in the same
scope without requesting exhaustion. Native counters must show one release
and zero live instances.

The scalar allocation probe performs **1,024 evaluations × 193 calls =
197,632 calls**, comparing 4,096 values with independent Go. Direct, aliased
and nested wrappers reuse one receiver through repeated mutation. The Go
checksum is **15548205513331482499**. At most
**one payload allocation and one additional simultaneously live payload per
evaluation** are permitted, with balanced releases; compiler elision is
allowed. Throwing/nothrow allocation hooks have matching release hooks.
Valgrind retains the checksum workload without counter assertions. Allocation
ceilings are not runtime speed measurements.

Compiler memory workloads contain **34 source graphs**: typed/scalar programs,
eighteen compositions, two resource compositions and twelve invalid programs.
Independently instrumented and ordinary frontend output must match byte for
byte, including rejection diagnostics. CLI tests compile the published example
through the executable output command.

## Verification policy

A current-source release-built Kenbi checks all frontend implementation
translation units before C++ compilation. Static-only double-free,
unchecked-index and uninitialized-read controls must detect their defects.
Every implementation file requires file-wide ownership, bounds and
initialization, all reported function names checked, no unchecked names and no
unsafe vouches.

Generated workloads use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. ASan uses
non-PIE, DWARF4 and `detect_leaks=0`. Valgrind checks all leak kinds with full
leak checks and error exit 99. LSan requires a working runtime control; a skip
provides no leak evidence. No intentional runtime crash or allocation
exhaustion is introduced. The instrumented compiler is built independently;
ordinary reuse checks source, compiler, flags and binary hashes.

## Static and KIR checks

The fresh Kenbi 0.1.3 release checked **203 translation units / 641 reported
function-name entries** with all three mandatory file-wide axes, no unchecked
names and no unsafe vouches. Implementation `memoryFunctions` and `verified`
were zero; scope entries are separate from modeled memory-flow proofs.

All **27 selected KIR groups** passed, covering NoConsume inference and
transport, receiver transfer/rebinding, explicit borrow capabilities, ordered
value transport, exclusion of references/capabilities, retained enclosing-call
conflicts, moved-state validation, generic snapshots, owned records, temporary
receivers and discarded owned results. Binary expressions that now have
defined value sequencing accept completed transient borrows; the enclosing
ordinary-call regression still rejects a conflicting held receiver. Temporary
receiver transfers reject subsequent reads as use-after-consume.

Kenbi was refreshed during verification to include its switch fallthrough
analysis update. An independently release-built checker from that capture also
passed the positive controls and the complete 203-unit / 641-entry gate.
Source tests used the initial capture; the refreshed checker additionally
rechecked the separately generated CLI program. Both manifests are recorded
below.

The CLI program passed a **34-entry** Kenbi scope gate before compilation, with
no findings or unsafe vouches. Both checkers reported 8 modeled memory functions,
8 adopted and 8 verified, with an empty trusted frontier. These counters are
separate from the function-name scope entries and are not a complete proof
claim. The program returned 42 under ordinary O2, ASan/UBSan and full Valgrind.
Valgrind reported **0 errors and 0 bytes in 0 blocks at exit**.

Coverage-report, sourcecompiler, sourcecli and Hakuryu CLI package tests passed,
as did selected `go vet` checks on those packages and KIR. CMake configured with
Clang; its manifest parity test includes all 203 implementation units exactly
once. These are selected checks, not every repository test or a separate full
CMake release build.

A supplemental package-wide `go vet ./internal/cppfrontendtest` is not clean:
it reports two oversized constant-shift diagnostics in
`constant_expressions_test.go` and one loop self-assignment diagnostic in
`destructuring_test.go`. These existing Go reference tests are unchanged in
this implementation; their oversized-shift and parallel-update cases are
intentional. No analyzer was disabled. The five selected tooling/KIR packages
above passed their vet checks.

## Executed feature checks

| Group | Executed result |
| --- | --- |
| Preflight | All 20 graphs accepted with canonical transport and C++ emission |
| Contracts | 96 borrowed receiver parameters and 180 retained-storage calls verified |
| Typed Go comparison | All 279,000 complete values matched in each of five working modes |
| Allocation probe | Go checksum, one-allocation/live-payload ceiling and balanced releases passed |
| Compositions | All eighteen returned 42 in each working mode |
| Rejections | All twelve invalid programs rejected at the expected frontend/KIR boundary |
| Resources | Both bounded/native lifetime compositions passed all five working modes |
| Compiler memory | All 34 graphs passed independent ASan/UBSan and full Valgrind with identical ordinary/instrumented output |
| CLI | Published example returned 42 in all five working modes |

All nine new source groups passed. LSan runtime controls reported ptrace
incompatibility; skipped variants supply no leak evidence. Full Valgrind is the
working leak check in this run.

All **33 selected source/regression groups** have passing results, including
a focused rerun of the final owning-method rejection suite and a new ordered
value regression. The exact formerly rejected `Change(p) + p.Read()` program
now returns `2` in all five working modes after `Change` writes `1`. A separate
ordinary `Change(p, p.Read())` call still rejects its conflicting held borrow.
This records the expanded evaluation contract without removing the alias guard.

Retained checks cover bound and immediate captures, local defaults/rest,
nested callables and their evaluation order, owning methods and optional
owning calls. The saved rest-method suite also passed all **40 compiler
graphs** under independent ASan/UBSan and full Valgrind. Counts describe
selected workloads rather than complete repository or language coverage.

## Source provenance

Canonical manifests are sorted-key, two-space-indented UTF-8 JSON
filename/SHA-256 maps without a trailing newline. Dependency paths are relative
to the captured source directory. Kenbi package version is 0.1.3.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 369 | `34f69d50e9cf0ea14a416429a6b709d59ca37589b4c468f4d302c0f37f3115b3` |
| Flat production KIR Go, excluding tests | 286 | `7131e5f82d01ac9f0ccd85f7ccd47d8ffbd4b91cdd455168a7dc7ed1d95b320b` |
| Kenbi source/package metadata | 22 | `398c35c9262c1e62e53e53fbe4c7c12db2922c647ed3613cbac9831e71c8d37f` |
| Refreshed Kenbi source/package metadata | 22 | `0d3e7be8e76ecbbeabd84fb2dea30f8b61876a0ff1966da51b3a46080bfd0535` |
| Checksums dependency sources | 7 | `5fa2cc448daaeeeff78c611cf8afc124e168a8f3a3f2934a17d370ccf1ac927d` |

Ordinary compiler snapshot SHA-256:
`e59354769bf7d8d1014bc36fb3ef2dcbe432bc6d70b9cb52d75b88ffca277c1b`.
The CMake build manifest file SHA-256 is
`c18fab32b3caeafd622b3ffbae170389a0937c281a245014cf3998b59978d7ed`.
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
`borrowed_owner_captures_*_test.go` tests and
`kir/ordered_owner_values_test.go`.


## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, CMake output,
logs and build caches were removed after verification. The final deleted tree
accounted for **598,441,984 allocated bytes (570.72 MiB)**,
measured as `st_blocks × 512` over unique device/inode pairs before removal.
Absence of the exact owned tree was confirmed; its task-local lookup marker
was also removed. Permanent tests, example and verification reports remain.
