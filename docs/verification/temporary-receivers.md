# Retained temporary instance receivers

Run date: 2026-11-17 (JST).
[Language contract](../cpp-temporary-receivers.md).

Concrete fresh owning-class receivers now use the checked `snapshotArguments`
profile. Construction completes once before explicit arguments, and local
owning storage remains alive through the call. Named receivers keep their
previous late-borrow behavior. NoConsume, ordinary child validation, source
transfers and enclosing-expression conflicts remain enforced.

## Permanent workloads

The independent handwritten Go matrix checks **1,550 input observations ×
12 payload types × 11 complete values = 204,600 values per execution mode**.
The payloads are bool, eight fixed-width integers, float32, float64 and strings.
Inputs comprise thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds; these are observations and include repetitions.

The matrix covers direct construction, factories, mutable receiver calls,
default adapters, fresh arguments in three ownership modes, independent
returned owners, forwarded receivers, lazy receiver selection and construction
before later source mutation. The Go implementation uses independently created
pointer-held cells and explicitly orders receiver creation before argument
mutation. Floating values compare complete bits, including NaNs and signed
zeros; strings compare all bytes. No floating arithmetic is needed for these
copy observations. Transport checks distinguish **108 fresh receiver calls**
from **24 named receiver calls** (12 explicit source calls and 12 internal
default-adapter forwarding calls), retaining their NoConsume borrowing contracts.

Fifteen executable compositions require `42`. They cover constructors,
factories, forwarded/selected receivers, default adapters, returned Box/owning
array results, loops, readonly getter observations, all-default calls,
void-result calls and owning-array receivers. An effect composition checks
receiver-before-arguments order: a trace advances through `1`, `12` and `123`,
and the method observes exactly `1012123`. This is an exact ordering assertion,
not a timing measurement.

Two resource compositions exercise fresh receivers with bounded/native owner
arguments. The bounded pool has one slot and must be reusable between calls,
without requesting exhaustion. The move-only C++ counter must release exactly
three temporary resources and leave zero live instances. Existing native import
and move/copy restrictions remain active.

Ten invalid programs test reads after receiver construction consumes a source,
post-call reuse, live views, conflicting enclosing expressions, selected moves,
readonly named receivers, receiver escape, partial-field transfer, argument
consumption after receiver transfer and borrowed reference results. They must
pass raw frontend transport and fail KIR validation. Invalid target programs
are analyzed, never executed.

The allocation probe runs **1,024 evaluations × 195 fresh receivers = 199,680
receiver evaluations**, observing 4,096 scalar values against handwritten Go.
Each evaluation requests at most **260 Box payload allocations**: 195 initial
receiver payloads and 65 replacement payloads. It requires balanced releases
and at most **two additional simultaneously live payloads**. Compiler elision
is allowed. The probe uses matching throwing/nothrow allocation and deletion
families. Valgrind keeps the result/checksum workload but omits allocator-count
assertions because its interposition changes the allocator instrumentation.
These limits constrain allocation growth; they are not runtime speed claims.

The compiler memory workload contains **29 module graphs**: the typed matrix,
allocation source, fifteen core compositions, two resource compositions and
ten invalid KIR programs. Ordinary and instrumented compiler output must agree
byte for byte. A separate CLI test compiles and runs the published example.

KIR tests check construction/factory/selection/no-argument receiver transport,
owning local emission, fresh-receiver-first versus named-receiver-late ordering,
source transfers visible to later arguments and statements, enclosing conflicts
and the existing snapshot/NoConsume/field-replacement contracts.

## Verification policy

Kenbi runs before every C++ compiler or generated-program build. Static-only
double-free, unchecked-index and uninitialized-read controls must be detected.
All 200 frontend translation units require file scope on ownership, bounds and
initialization, no unchecked names and no unsafe vouches. Reported scope entry
counts are recorded separately from the checker's memory-flow proof counters.

Generated matrices, compositions, resources, allocation probe and CLI example
use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. Instrumented frontend builds
are independent of the ordinary frontend snapshot. ASan uses non-PIE, DWARF4,
`detect_leaks=0` and immediate failure on findings; UBSan also fails immediately.
Valgrind uses full leak checking, every leak kind and error exit 99. LSan can
run only after its runtime control succeeds; a skip supplies no leak evidence.
No intentional crash or allocation-exhaustion workload is used.

## Source provenance

Kenbi was freshly release-built from a captured 22-file current-source/package
snapshot, package version 0.1.2. Canonical manifests are sorted-key,
two-space-indented UTF-8 JSON maps from relative filenames to SHA-256 values,
without a trailing newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `e8a60eaac9ae7e01ba632d8bcc10ffa26ecfff4925babbac1270736b961846d8` |
| Flat production KIR Go, excluding tests | 280 | `172cb2e34e826b783b35bfa9cd921f3dd93b458827cfe42d1abefa75b3208cec` |
| Kenbi source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency sources | 7 | `7fea086ab384ec4555a8927d24d2e3839ae5d660e25950c43579ea066773709e` |

The task-local ordinary compiler snapshot fingerprints source files, compiler,
flags and binary before reuse. This checks consistency, not artifact
authenticity; its current-source Kenbi gate still runs in every test process.
Instrumented frontend builds never reuse an ordinary binary.
The ordinary binary SHA-256 is
`614308a714e95ffd2641c0c19104116e1ee8d92ed42bb0411e039b953e0880c6`.

## Completed auxiliary checks

All **nine new source groups** passed across the main selection and corrected
contract follow-up. The main 31-group selection passed 30 groups and failed
only the initial contract-count assertion described below; the corrected
contract group then passed in a separate current-source-gated run. The original
batch is not reported as initially clean.

| Check | Executed result |
| --- | --- |
| Source preflight | 16 positive graphs accepted with stable encode/decode and C++ emission |
| Receiver contracts | 108 fresh / 24 named calls, including 12 adapter-internal named calls; NoConsume borrows retained |
| Typed differential | 204,600 complete values matched Go per working mode |
| Allocation probe | 199,680 receiver evaluations; checksum, allocation ceiling, live-payload ceiling and release balance passed |
| Executable compositions | All 15 returned 42 in each working mode |
| Ownership rejections | All 10 rejected at KIR after normal raw frontend transport |
| Resource compositions | Both bounded/native compositions passed all five working modes |
| Compiler memory | All 29 graphs passed independent ASan/UBSan and full Valgrind, with byte-identical ordinary/instrumented output |
| CLI example | Returned 42 in all five working modes |

The same selection retained the previous fresh-argument **223,200-value** Go
matrix, allocation probe, eighteen compositions, eleven rejections, two resource
compositions and **34 compiler graphs**. Existing owning-method, owning-setter,
argument-snapshot, default-adapter and scalar-reference selections also passed.
Both test processes checked **200 translation units / 635 reported function-name
entries** with mandatory file-wide axes; their `memoryFunctions` and `verified`
counters were zero. Scope entries are not counted as verified memory flows.

All **25 selected KIR groups** passed. Coverage-report, sourcecompiler,
sourcecli and Hakuryu CLI package tests passed. Targeted `go vet` on KIR and
those four packages passed. An additional vet run on the frontend test package
reported three existing oracle warnings: self-assignment in
`destructuring_test.go` and two large shifts in `constant_expressions_test.go`.
Those unrelated fixtures were not changed; the frontend test package is not
reported as vet-clean.

The separately generated CLI sample returned `42` with ordinary O2,
ASan/UBSan and full Valgrind. Kenbi checked all **35 reported function-name
entries** on ownership, bounds and initialization before compilation, with
zero findings or unsafe vouches. Its memory-flow counters were 11 memory
functions, 11 adopted and 8 verified, with `operator=` in the trusted frontier;
this is not a complete proof claim. Valgrind reported **0 errors and 0 bytes
in 0 blocks at exit**.

The new typed differential group passed **204,600 exact values in each of the
five working native modes**. Its LSan variant was skipped after a ptrace runtime
control failure and supplies no leak evidence. The allocation probe passed
with handwritten Go checksum **18393659029746456451**, balanced release and
the stated allocation/live-payload ceilings in all applicable modes. The CLI
test also passed all five working native modes.

The initial receiver-contract assertion counted 108 fresh calls correctly but
expected only 12 named calls. Generated KIR also contains 12 named forwarding
calls inside synthesized default adapters. The corrected assertion separates
those adapter calls from the 12 explicit named calls and checks NoConsume
borrowing on all 132 calls. This is a test-accounting correction; production
source and compiler binary remain unchanged.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The separate selected low-level correspondence inventory stays
**6 complete / 22 partial / 9 pending out of 37**; all 18 high-level goals
remain partial. This extends usable ownership/class behavior without closing
the broad C++ class or ownership goals. It is not a C++ grammar percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`temporary_receivers_*_test.go` source tests and
`kir/temporary_receiver_snapshots_test.go`.

## Temporary artifact cleanup

Task-owned compiler binaries, checker/dependency snapshots, logs and build
caches were removed after verification. The deleted tree accounted for
**417,574,912 allocated bytes (398.23 MiB)**, measured as
`st_blocks × 512` over unique device/inode pairs before removal. Absence of
the exact owned temporary tree was confirmed. Unrelated temporary files were
not removed; permanent tests, example and reports remain in the project.
