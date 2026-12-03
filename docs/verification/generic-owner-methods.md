# Closed generic methods with concrete owners

Run date: 2026-11-17 (JST).
[Language contract](../cpp-generic-owner-methods.md).

The owning-instance snapshot profile now admits closed copyable generic
instantiations while retaining concrete resource slot identity. Ordinary
constraints, child expression validation, NoConsume, source transfers,
constness and reference exclusions remain active. Final calls use the existing
C++ template emitter and borrow/consume rules; this is not a new runtime.

## Permanent workloads

The typed matrix checks **1,550 input observations × 12 generic value types ×
(10 complete values + 7 integer owner states) = 316,200 observations per
execution mode**: 186,000 payload values and 130,200 integer states. Payloads
are bool, eight fixed-width integers, float32, float64 and owning byte strings.
Inputs comprise thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds, including repetitions rather than exhaustive or
distinct-input coverage.

The independent Go model uses generic functions with an explicit pointer
receiver, since Go does not declare method-specific type parameters. It creates
and replaces uniquely held int64 payload pointers and explicitly sequences
receiver/argument observations. It models read, mutation, adoption, returned
ownership, defaults, fresh receivers and lazy receiver/value selection. Floating
values compare complete bits, including NaNs and signed zeros; strings compare
all bytes. No floating arithmetic is used for these copy observations.

Transport checks **132 closed generic calls**: 108 named and 24 fresh receivers,
60 readonly and 72 mutable receiver borrows. All retain NoConsume. Twelve calls
use two type arguments; the rest use one. Generic default-adapter forwarding
inside a symbolic body retains its existing unmarked pure-forwarding profile.

Eighteen executable compositions require `42`. They cover explicit/inferred
calls, readonly roots, concrete fresh owner arguments, independent owner
results, temporary/default receivers, lazy selection, copied fixed/dynamic
arrays, Maps and records, callable values, existing rest packs, defaulted type
arguments, ordered constraints, completed nested mutations and exact evaluation
order. The effect fixture requires receiver trace `1`, then arguments `12` and
`123`, with combined result `1012123` before producing 42.

The rest-pack example uses an ordinary named reducer. An initial inline reducer
encountered the existing restriction that lifted callbacks inside unconstrained
generic bodies inherit symbolic type parameters. General symbolic callback
environments are not claimed by this receiver feature.

Two resource compositions check named/fresh generic receivers with concrete
bounded/native arguments in read, mutable and consuming modes. The bounded
pool has one slot and must be reusable after each call without intentional
exhaustion. The native move-only counter must release exactly three constructed
resources and leave zero live instances. Native import contracts remain active.

Ten negative sources test const mutation, live references, receiver consumption
during argument construction, enclosing conflicts, partial owner-field transfer,
reads after fresh receiver construction consumes the source, resource type
arguments, symbolic stateful calls, receiver escape and getter mutation. Raw
frontend transport must succeed and KIR must reject. Invalid target programs
are analyzed, never executed.

The scalar allocation probe runs **1,024 evaluations × 194 generic method
calls = 198,656 calls**, observing 4,096 scalar values against handwritten Go.
Each evaluation performs 192 named updates, one replacement and one update on
a fresh receiver. It requests at most **three payload allocations**, requires
balanced releases and permits at most **two additional simultaneously live
payloads**. Elision is allowed. Handwritten Go checksum is
**5616308289126895491**. Matching throwing/nothrow allocation/deletion hooks
remain active; Valgrind keeps the checksum workload without interposed counter
assertions. These are allocation-growth limits, not speed measurements.

Compiler memory checks cover **32 module graphs**: typed matrix, scalar probe,
eighteen compositions, two resource compositions and ten invalid KIR programs.
Ordinary and independently instrumented frontend output must match byte for
byte. A separate CLI test compiles and runs the published example.

## Verification policy

Kenbi runs before any C++ compiler/generated-program build, with static-only
double-free, unchecked-index and uninitialized-read positive controls. All
200 frontend translation units require file-wide ownership, bounds and
initialization, no unchecked names and no unsafe vouches. The reported
function-name scope count is recorded separately from memory-flow proof counts.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. Compiler
ASan/UBSan builds use non-PIE and DWARF4, and never reuse an ordinary binary.
ASan uses `detect_leaks=0`; Valgrind uses full leak checking, all leak kinds and
error exit 99. A skipped LSan runtime control supplies no leak-free evidence.
No intentional runtime crash or allocation-exhaustion test is introduced.

## Executed feature results

All nine new source groups passed across the main selection and corrected
comparison-harness follow-up:

| Group | Executed result |
| --- | --- |
| Preflight | 20 positive graphs accepted, with canonical transport and C++ emission |
| Contracts | All 132 generic calls retained the expected NoConsume and receiver modes |
| Typed Go comparison | All 316,200 values/states matched in each of five working native modes |
| Allocation probe | Checksum, three-allocation ceiling, two-live-payload ceiling and balanced releases passed |
| Executable compositions | All 18 returned 42 in each working mode |
| Ownership rejections | All 10 rejected by KIR after normal raw frontend transport |
| Resource compositions | Both bounded/native probes passed all five working modes |
| Compiler memory | All 32 graphs passed independent ASan/UBSan and full Valgrind, with identical ordinary/instrumented output |
| CLI | Example returned 42 in all five working modes |

The first comparison harness used tuple accessors for a returned record. Kenbi
correctly rejected the partial C++ AST before compilation. The harness was
corrected to use the emitted record fields; its complete Go matrix then passed
in a separate current-source-gated run. This was a harness error, not a Kenbi
false positive, and no production source was changed for the correction.

The initial 32-group source/regression selection passed 30 groups. Besides the
comparison harness, it exposed an unrelated stale rejection in the retained
instance/static generic corpus: fixed-array `map` supplies an exact callback
signature that selects an existing static overload. The valid case is now a
positive compiler input and has a dedicated five-mode executable regression.
The other 29 static rejection sources retain their checks. This correction
does not add new overload-resolution semantics or earn new completion credit.

The complete instance-generic group then passed in a follow-up run, including
all **125 compiler inputs** under ASan/UBSan and full Valgrind. Its retained Go
matrix matched **512 pairs × 12 families × 49 values = 301,056 values per
working mode**, and its separate 212-input effect comparison passed. Both the
dedicated static-overload mapping test and all 29 remaining static rejections
passed. The two initially failing groups are therefore resolved; the original
32-group batch is not represented as initially clean.

The main run also passed the retained temporary-receiver **204,600-value** Go
matrix and all **29 compiler graphs**, the previous fresh-argument
**223,200-value** matrix and rejection/transport checks, the free generic-owner
suite with **11 compiler graphs**, and owning-method, argument-snapshot and
default-adapter regressions. These finite input sets may overlap and are not
summed into a language coverage percentage.

Each source test process checked **200 translation units / 636 reported
function-name entries** on the mandatory file-wide axes. Implementation
`memoryFunctions` and `verified` counters remained zero; scope entries are not
counted as memory-flow proofs. Positive controls, no unchecked names and no
unsafe vouches were required before any compiler build.

All **27 selected KIR groups** passed, including both generic snapshot modes,
closed copy shapes, symbolic/resource boundaries and existing snapshot,
NoConsume, transfer-sequencing and field-replacement regressions. Coverage-report,
sourcecompiler, sourcecli and Hakuryu CLI package tests passed, as did targeted
`go vet` on those packages and KIR. These are selected checks, not the entire
repository test suite.

The separately generated CLI program also returned 42 with ordinary O2,
ASan/UBSan and full Valgrind. Its Kenbi gate checked all **33 reported
function-name entries** on the mandatory axes before compilation, with zero
findings or unsafe vouches. The checker reported 8 memory functions, 8 adopted
and 8 verified, with an empty trusted frontier for this program. These counters
are reported within the checker's model, not as a proof of all language behavior.
Valgrind reported **0 errors and 0 bytes in 0 blocks at exit**.

LSan runtime controls reported ptrace incompatibility. Those variants were
skipped and provide no leak-free evidence; full Valgrind is the working leak
check in this run.

## Source provenance

Kenbi was freshly release-built from a captured current-source/package snapshot,
package version 0.1.2. Canonical manifests are sorted-key, two-space-indented
UTF-8 JSON maps from relative filenames to SHA-256 values without a trailing
newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `473755044ceca33811ad99ad6415eaa45d4a751b633b5f44707196913468428c` |
| Flat production KIR Go, excluding tests | 280 | `51324a96d567e02a295b5af06e1397ca111ede834d3abb26476f5748ef616e4b` |
| Kenbi source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency sources | 7 | `7fea086ab384ec4555a8927d24d2e3839ae5d660e25950c43579ea066773709e` |

The ordinary task-local compiler snapshot SHA-256 is
`e395f6dbc938b57f1225cf1e1eaebbf879826335d5d251d47ead3456d8581dce`.
Reuse checks source/compiler/flags/binary consistency, not artifact authenticity.
Each test process still runs its current-source Kenbi gate before using it.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The selected low-level correspondence inventory stays **6 complete /
22 partial / 9 pending out of 37**; all 18 high-level goals remain partial.
This expands existing class/generic/ownership behavior without closing those
broad acceptance goals. These work-list counts are not a C++ grammar percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`generic_owner_methods_*_test.go` source tests and
`kir/generic_snapshot_owner_calls_test.go`.

## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, logs and
build caches were removed after verification. The deleted tree accounted for
**504,311,808 allocated bytes (480.95 MiB)**, measured as
`st_blocks × 512` over unique device/inode pairs before removal. Absence of
the exact owned temporary tree was confirmed; unrelated temporary files were
not removed. Permanent tests, example and verification reports remain in the
project.
