# Checked setters on owning class receivers

Run date: 2026-11-16. [Language contract](../cpp-class-setters.md#owning-class-receivers).

Classes with direct Box or owning-array fields now use checked mutable-borrow
setters. The receiver remains owned by its caller. Copyable classes retain
their existing private value-replacement behavior. This enables safe property
updates on existing move-only class storage without copying its owners or
requiring user memory-management annotations.

`frontend/cpp/owned_class_setters.cpp` stages completed copyable RHS values and
fresh-owner construction before the exclusive call. Stable named owners and
stable owner projections preserve their inferred argument mode. A fresh
move-only temporary remains mutable so a callee may borrow it mutably as well
as read or consume it; source-declared const owners keep their protection. The parser's
setter body lowering retains bare returns and uses an internal void result
for owning receivers. Getter/setter property types are still checked together.

The frontend emits existing KIR receiver contracts: `borrow-mut` for owning
class setters, `borrow` for owning class getters and ordinary methods. These
explicit modes survive ownership inference. The existing KIR validator rejects
an attempted receiver transfer or readonly mutation rather than changing the
declared mode to make that body valid. The KIR schema and production Go backend
are unchanged.

## Permanent workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedSetterPreflight` | Seventeen positive frontend/KIR/C++-emission graphs before native and instrumented compiler builds |
| `TestCPPFrontendOwnedSetterContracts` | Twenty-four mutable-borrow setters and twenty-four read-only getter/method receiver contracts |
| `TestCPPFrontendOwnedSetters` | 1,550 seeds × twelve Box payload profiles × six complete values = 111,600 observations per working configuration; canonical KIR roundtrip |
| `TestCPPFrontendOwnedSetterShapes` | Fifteen executable compositions, including replacement, borrowing, whole moves, queue storage, nested copyable children and effect ordering |
| `TestCPPFrontendOwnedSetterRejections` | Seventeen invalid programs: eight frontend errors and nine downstream ownership rejections |
| `TestCPPFrontendOwnedSetterCompilerMemory` | Thirty-four compiler graphs: seventeen valid, eight frontend-invalid and nine downstream-invalid |
| `TestCPPFrontendOwnedSetterAllocations` | 1,024 evaluations × 193 updates = 197,632 setter calls; 4,096 observed values and a per-evaluation initial-owner allocation budget |
| `TestCPPFrontendOwnedBorrowsFreshTemporary` | Existing concrete stable-call contract: fresh Box values remain live through mutable calls and are released afterward |

The matrix covers eight fixed-width integers, boolean, float32, float64 and
owning string. Each class reads and mutates a Box payload, invokes a chained
setter, transfers the whole class and continues using its new owner. Scalar
and string getter results captured before mutation remain independent. All
floating bits compare exactly, including NaNs and signed zeros; strings compare
complete encoded bytes. The Go oracle uses typed pointer-backed state, explicit
receiver transfer and ordinary methods; it does not reuse emitted C++.

Inputs retain thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds. Counts describe executed observations rather than
unique inputs or exhaustive enumeration. The scalar reference separately runs
the same typed updates and checks final values, update counts and backing data.

Compositions cover early returns, internal handled errors with explicit state
restoration, borrowed Box arguments, consumed replacement owners, replacement
from a fresh owner/getter derived from the receiver, scalar helper mutation,
nominal aliases, const-root reads, an owning-array queue and logical updates.
A parent combines a Box owner with a copyable class child and updates both
under one checked receiver borrow. A native probe requires exactly `123` for
getter, RHS and setter, proving the transient read ends before exclusive update.

Negative programs preserve const/readonly storage protection, property type
agreement, bare setter returns and the escaping-source-error restriction.
Ownership negatives reject receiver consumption, mutation/consumption through
read-only getters or ordinary methods, use after whole-class transfer, reuse
after argument consumption, named-record partial moves and mutation of a const
root through a helper. Invalid programs are analyzed and never executed.

## Allocation and checker policy

The allocation probe constructs one scalar Box per evaluation and performs
193 setter updates on its retained receiver. Custom allocation/release counters
require at most one allocation for the complete evaluation and balanced release;
compiler allocation elision is allowed. There is no additional allocation per
setter update. The workload checksum checks all 4,096 values against handwritten
Go. Owning strings and dynamic queues retain their normal allocation costs.

Both throwing and nothrow allocation forms are replaced by the counter probe,
with corresponding delete forms and a matching malloc/free family. ASan's
allocation-family checks remain enabled. The separate Valgrind variant retains
the workload/checksum while omitting counter assertions because Valgrind
interposes allocation functions.

Fresh Kenbi gates check the entire frontend with file-wide ownership, bounds and
initialization before compilation. Static controls must detect double-free,
unvalidated indexing and uninitialized reads without executing those invalid
functions. Generated programs have separate gates. No finding suppression,
unsafe vouch or reduction in mandatory axes is used. Compiler-memory checks use
an independent ASan/UBSan build and full Valgrind, requiring exact ordinary KIR
or diagnostic output. Non-PIE binaries and DWARF4 follow the permanent harness.

## Executed results

The **111,600-value** handwritten-Go matrix passed Clang O0/O2 UBSan,
GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (**12.85s**). All floating
copy bits and full owning strings matched. The allocation group passed all
five working configurations (**6.21s**), with checksum **7771643922100790147**,
at most the initial Box allocation per evaluation and balanced release through
197,632 setter calls.

All **seventeen positive preflight graphs**, the **24 mutable / 24 read-only**
receiver contracts, **fifteen executable compositions** (**59.14s**) and
**seventeen stage-specific rejections** (**0.08s**) passed. All **34 compiler
graphs** passed independent ASan/UBSan (**240.76s**, including the build) and
full Valgrind (**56.70s**), preserving exact ordinary KIR or diagnostics. The
compiler-memory group passed in **297.77s**. Eight inputs reject normally in the
frontend; nine downstream-invalid inputs retain frontend transport and reject
separately during KIR validation.

The final **nine-group** source batch passed in **640.913s** with a fresh
whole-frontend Kenbi gate and fresh ordinary/instrumented builds. It also checks
the corrected 24-case generic borrow rejection group and the fresh-temporary
positive regression. A separate **eleven-group** regression batch on the same
final frontend passed in **228.217s**, including another complete Kenbi gate
and verified ordinary snapshot reuse. Thus all **twenty selected groups** have
passing results on the final source.

Regressions include existing class/getter/setter behavior, the 186,000-value
nested-setter matrix and its thirteen executable compositions, the 267,102-value
compound-update matrix, and generic Box/owned-record borrowing and rejection
groups. These are targeted checks rather than a complete repository test run.
Durations include compilation where applicable and are not runtime benchmarks.

Kenbi checked **199 translation units / 632 reported function-name entries**
with file-wide ownership, bounds and initialization, zero findings and zero
unsafe vouches. Legacy `memoryFunctions` / `verified` counts are zero;
affirmative scope metadata and static controls establish active checking.

The final CLI example generates byte-identical C++ to the earlier scalar
example artifact, prints `42`, and exits zero under Clang O2 ASan/UBSan,
UBSan alone and ordinary non-PIE compilation. Its separate three-axis Kenbi gate
covers **33 function-name entries**. Full Valgrind reports **zero errors,
2 allocations / 2 frees and zero bytes / blocks remaining at exit**.

LSan positive controls report the environment's ptrace incompatibility. These
skips contribute **no leak-free evidence**. ASan uses `detect_leaks=0`; full
Valgrind supplies the working independent leak checks.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed
(coverage-report **21.879s**). The three generated progress documents were
refreshed. Production `go vet` passed for these packages and KIR.

## Validation corrections

An older generic Box test expected `set(box(1), 2)` to reject, although the
existing [stable-owner call contract](../../kir/stable_owner_arguments.go)
already stages fresh owners safely through mutable calls. That case now has a
[positive runtime regression](../../internal/cppfrontendtest/owned_borrows_temporary_test.go);
the other 24 rejection cases remain in force. Production KIR code is unchanged.

The initial allocation-counter probe replaced only throwing allocation. Its
counter replacements were completed for nothrow allocation and matching delete
forms before final ASan verification. No sanitizer check was disabled. A fresh
owner passed to a mutating setter parameter also required a mutable generated
temporary; that path now has an explicit positive composition, while stable
source-declared const owners retain their protection. Earlier development
batches with failures are not counted as all-pass runs.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(OwnedSetter|ClassSetters$|ClassSetterRejections$|ClassGetters(Differential|Rejections)$|ClassesDifferential$|NestedSetters$|NestedSetterShapes$|SetterUpdates$|OwnedRecords(Differential|Rejections)$|OwnedBorrows(Differential|Rejections|FreshTemporary)$)' \
  -count=1 -timeout=40m
```

The [example](../../examples/owned-setters.kirsrc) returns `42` from a retained
Box-backed class. This slice supports the existing direct owning-record
storage profile. It does not add nested owning aggregates, named-record partial
moves, native-object/bounded-owner class storage, public class ABI or escaping
setter errors. Existing copyable nested setters remain available. There is no
automatic rollback of in-place resource changes; a handled error restores state
only when its setter explicitly does so.

The original source plan remains **2 complete / 46 partial / 0 pending** of 48
(**4.2% complete**, **100% first-use reach**). The selected native correspondence
inventory remains **6 complete / 22 partial / 9 pending** of 37; all eighteen
managed API goals remain partial. This expands existing partial goals while
retaining their acceptance criteria and denominators. These inventories are
not whole-language completion or exhaustive C++ syntax coverage.

## Source provenance

Kenbi was rebuilt from captured working-tree sources based on HEAD
`348886e40bad226bf2546c652a4afe562056473c`, including 0.1.2 package metadata.
Its 22-file canonical source manifest SHA-256 is
`da54fcfc707bcd6865cba5db07bd9dd1fe4273c88b59d9fce0ee758607ad14c4`.
The eight-file checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifests map relative filenames to file SHA-256 values in UTF-8
JSON with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend `.cpp` / `.hpp` | 361 | `c45a4776c22a62f3ba6854cd300e8e6a8ead6d5882bb9f1f81f29c7c3767c181` |
| Flat production KIR `.go`, excluding tests | 277 | `44ab4a78031f6c4e02fc94f062ba42d81edc6e9948f55abd8cfe2ed0f8cd6573` |

The final ordinary frontend snapshot matches the current source inventory.
Its binary SHA-256 is
`f08215cc5f04cce09ca47d01cd1a85c49cf5efd1da988704865c22ed6dcd3dd5`.
Snapshot checks establish source/compiler/flags/binary integrity, not artifact
authenticity. The instrumented compiler is built independently. Toolchain:
Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Temporary-file cleanup

After every checker, compiler and test session finished, the exact task-owned
temporary root was removed, including checker/dependency copies, Nim/Go
caches, preliminary/final frontend snapshots, instrumented compilers, generated
programs and raw logs. Removed allocated storage: **492.4 MiB** (unique
inodes). Permanent implementation, tests, example and reports remain in the
project. Unrelated temporary files were left untouched.

## Subsequent receiver-method support

[Owning methods](owned-methods.md) extend ordinary instance methods to inferred
read-only or mutable borrows while retaining the receiver. The earlier ordinary
method mutation rejection in this report is superseded by that profile. The
setter/getter contracts and the observations recorded above remain applicable.
