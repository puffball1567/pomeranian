# Temporary owning fields in instance calls

Run date: 2026-11-17 (JST).
[Language contract](../cpp-temporary-field-methods.md).

Owning instance snapshots retain a complete independent record through argument
evaluation and final invocation. Its direct Box/owning-array field can then be
read-borrowed, mutable-borrowed or consumed. Remaining fields are released after
the call; a returned or adopted selected owner survives that cleanup. Source
transfers used to construct/select the root precede later argument checks and
remain visible to enclosing expression aliases. Named-record partial moves
remain rejected.

## Permanent workloads

The handwritten Go matrix checks **1,550 input observations × 12 payload types
× 18 full values = 334,800 values per execution mode**. The payloads are bool,
eight fixed-width integers, float32, float64 and owning strings. Inputs include
thirteen boundary seeds, 1,025 consecutive seeds and 512 deterministic random
seeds. Repetitions are observations, not distinct or exhaustive coverage.
Floating copies compare complete bits, including NaNs and signed zeros; strings
compare every byte.

The Go reference explicitly constructs complete records, borrows/mutates Box
slots and adopts selected fields by transferring their pointer-held storage.
It independently models the receiver state, defaults, closed generic copy
values, returned Box copies, fresh receivers, conditional roots and readonly,
mutable and consumed owning-array fields. It does not use generated Go code.

Transport contracts check **144 NoConsume receiver calls**: 84 readonly and
60 mutable. There are **132 projected resource positions**: 60 readonly borrows,
36 mutable borrows and 36 consumes, plus 12 named readonly forwarding positions
inside default adapters. Twelve roots are conditional selections; the other
120 projected roots are factory calls.

Twenty executable compositions require `42`. They cover the three field modes
with named/fresh receivers, factories and constructors, conditional roots,
named-source transfers through selections/forwarding/spreads, returned owners,
Box/owning-array fields, closed generic/default calls, root-construction effects
before later receiver reads, later nested receiver updates, multiple temporary
roots and mixed temporary/stable named field arguments.

Eight invalid programs must pass raw frontend transport and then reject in KIR:
const receiver mutation, receiver consumption during root construction, later
reads of a transferred root, post-call reuse after forwarding or conditional
selection, transfer with a live view, named-record partial consumption and
conflicting enclosing aliases. Invalid targets are never executed.

Bounded/native compositions mix a projected temporary field with named
resources. One returns a consumed Box past its root's destruction and requires
a single-slot bounded pool to be reusable after scope exit without requesting
exhaustion. The other returns a consumed native owner, whose resource must be
released exactly once with zero live instances after scope exit.

The scalar allocation workload runs **1,024 evaluations × 193 calls = 197,632
calls**, checking 4,096 values against independently computed handwritten Go
checksum **7771643922100790147**. Each evaluation permits at most **387 payload
allocations**, **three additional simultaneously live payloads** and balanced
releases: one initial receiver plus two explicit Boxes in each of the 193 fresh
record roots. No extra owner-wrapper allocation is permitted. Compiler elision
is allowed. Matching throwing/nothrow allocation hooks are used; Valgrind
retains the checksum without counter assertions. This measures allocation
growth, not runtime speed, and explicitly constructed per-call resources keep
their ordinary allocation costs.

Compiler memory workloads contain **32 source graphs**: typed/scalar programs,
twenty compositions, two resource compositions and eight invalid KIR programs.
Ordinary and independently instrumented frontend output must match byte for
byte. KIR unit tests separately cover Box/array modes, named/fresh receivers,
conditional source transfers, canonical transport, late field selection,
consumption ordering, borrowed-root rejection and enclosing alias footprints.

## Verification policy

A current-source release-built Kenbi checks the full implementation inventory
before any C++ compilation. Static-only double-free, unchecked-index and
uninitialized-read controls must detect their defects. Every translation unit
requires file-wide ownership, bounds and initialization, all reported function
names checked, no unchecked names and no unsafe vouches.

Generated programs use Clang O0/O2, GCC, ASan/UBSan and full Valgrind. ASan uses
non-PIE, DWARF4 and `detect_leaks=0`. Valgrind checks all leak kinds with full
leak checks and error exit 99. LSan runs only if its runtime control succeeds;
a skip supplies no leak-free evidence. No runtime crash or allocation-exhaustion
workload is introduced. The instrumented compiler is built independently;
ordinary builds can reuse a source/compiler/flags/binary-checked snapshot.

## Executed source checks

| Group | Executed result |
| --- | --- |
| Preflight | All 22 positive graphs accepted, with canonical transport and C++ emission |
| Contracts | All 144 NoConsume receiver calls and 132 temporary field positions retained the expected modes |
| Typed Go comparison | All 334,800 complete values matched in each of five working native modes |
| Allocation probe | Go checksum, 387-allocation ceiling, three-live-payload ceiling and balanced releases passed |
| Compositions | All 20 returned 42 in each working mode |
| Rejections | All 8 invalid sources rejected by KIR after normal raw frontend transport |
| Resources | Both bounded/native compositions passed all five working modes |
| Compiler memory | All 32 graphs passed independent ASan/UBSan and full Valgrind with identical ordinary/instrumented output |
| CLI | Published example returned 42 in all five working modes |

All nine new groups and the complete targeted **42-group** source/regression
selection passed. Retained checks include stable-field borrowing and all
**32 compiler graphs**, native resource controls and all **16 compiler graphs**,
named-owner modes, fresh arguments, generic methods, temporary receivers,
receiver snapshots, defaults and scalar references. Their separate Go matrices
retain 334,800 stable-field values, 334,800 named-owner values, 223,200
fresh-owner values, 316,200 generic values/states and 204,600 temporary-receiver
values per working mode. These overlapping observations are not summed into
language coverage.

LSan runtime controls reported ptrace incompatibility. Skipped variants provide
no leak-free evidence; full Valgrind is the working leak check in this run.

## Static and standalone checks

Freshly release-built Kenbi checked **200 translation units / 637 reported
function-name entries** with the three mandatory file-wide axes, no unchecked
names and no unsafe vouches. Implementation `memoryFunctions` and `verified`
counters were zero; those scope entries are not modeled memory-flow proofs.

The follow-up release build from the 0.1.3 package passed the same static
positive controls and complete 200-unit / 637-entry implementation gate. Its
generated CLI report was identical to the primary checker report.

All **37 selected KIR groups** passed. Coverage-report, sourcecompiler,
sourcecli and Hakuryu CLI package tests passed, as did targeted `go vet` on
those packages and KIR. These are selected checks, not every repository test.

A separately generated CLI example passed its **34-entry** Kenbi scope gate
before compilation, with zero findings or unsafe vouches. The checker also
reported 10 modeled memory functions, 10 adopted and 8 verified, with
`operator=` in its trusted frontier. Those counters are separate from scope
entries and are not a complete proof claim. The executable returned 42 under
ordinary O2, ASan/UBSan and full Valgrind. Valgrind reported **0 errors and
0 bytes in 0 blocks at exit**.

## Source provenance

Canonical manifests are sorted-key, two-space-indented UTF-8 JSON
filename/SHA-256 maps without a trailing newline. Dependency paths are relative
to the captured package source directory. The primary checker package version
is 0.1.2; the follow-up checker package version is 0.1.3. Their Nim source
files are identical; only the package version metadata differs.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `5b62dbb7e15877fd8c7db23fcb07e543ec8dadaa4a40a0381c6664cd9871d0e4` |
| Flat production KIR Go, excluding tests | 283 | `2658ea01e47e864f26dd7a8ed757f2bde1fc04b07effa527e790154f60e1d4fd` |
| Primary Kenbi 0.1.2 source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Follow-up Kenbi 0.1.3 source/package metadata | 22 | `9aec03cdb76063da89f8e5392790286fccc60059934c8e5063497f4815bb7a3e` |
| Checksums dependency sources | 7 | `5fa2cc448daaeeeff78c611cf8afc124e168a8f3a3f2934a17d370ccf1ac927d` |

Ordinary compiler snapshot SHA-256:
`beae0acc94d5bef3fafecefb083166397e1e904b15b4dca75a41d04e03070bbb`.
These fingerprints check recency and integrity, not artifact authenticity.
Each source test process retains its current-source Kenbi gate.

## Progress accounting

The original source inventory stays **2 complete / 46 partial / 0 pending out
of 48**. The selected low-level inventory stays **6 complete / 22 partial /
9 pending out of 37**; all 18 high-level goals remain partial. Temporary field
composition expands usable class/ownership behavior without closing those
broad goals. Work-list counts are not a C++ grammar percentage.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), permanent
`temporary_field_methods_*_test.go` tests and
`kir/snapshot_temporary_fields_test.go`.


## Temporary artifact cleanup

Task-owned compiler/checker binaries, source/dependency snapshots, logs and
build caches were removed after verification. The deleted tree accounted for
**450,646,016 allocated bytes (429.77 MiB)**, measured as
`st_blocks × 512` over unique device/inode pairs before removal. Absence of
the exact owned temporary tree was confirmed. Permanent tests, example and
verification reports remain in the project.
