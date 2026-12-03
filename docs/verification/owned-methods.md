# Nonconsuming methods on owning class receivers

Run date: 2026-11-16. [Language contract](../cpp-owned-methods.md).

Ordinary instance methods on classes with direct Box or owning-array fields
now infer read-only or mutable receiver borrows while retaining the caller's
owner. KIR carries `noConsume: true` on the receiver. Receiver ownership transfer
and rebinding remain validation errors. This is a general parameter contract;
the compiler does not select behavior by example name or test inputs.

Copyable-class methods retain readonly value snapshots. Getters remain explicit
read borrows and setters remain explicit mutable borrows. No reference counter,
new allocation manager or user-facing manual lifetime syntax is introduced.

## Permanent workloads

The source-to-C++ matrix has **1,550 input observations × 12 Box payload types ×
8 returned values = 148,800 compared values per execution mode**. Payloads are
bool, eight fixed-width integer types, float32, float64 and owning strings.
Thirteen boundary seeds, 1,025 consecutive seeds and 512 deterministic random
seeds include repeated observations; this is not a count of unique inputs.
Floating results compare complete bit patterns, including NaNs and signed zeros.
Strings compare complete byte sequences. Arithmetic is not used to manufacture
floating expected values.

The handwritten Go reference uses ordinary pointer receiver methods, explicit
pointer replacement, an independent helper write, fresh pointer results and
explicit whole-receiver transfer. The source program and reference observe
values before and after direct writes, Box replacement, helper-mediated writes,
whole-class transfer, fresh owner return and const-root reads. The oracle does
not reuse KIR or emitted C++.

A separate scalar workload runs **1,024 evaluations × 193 state updates =
197,632 updates**, observes 4,096 values and compares Go-derived checksum
`7771643922100790147`. Each evaluation permits at most the initial Box
allocation and requires balanced releases. C++ allocation elision is allowed.
Both throwing and nothrow allocation families have matched deallocators in the
counter probe. Valgrind runs the same workload without allocation-count
assertions because its allocator interposition changes those counters.

Sixteen executable compositions cover mutation with a returned value,
metadata-only writes, default method arguments, free-helper mutation,
consumed replacement arguments, mutable fresh Box arguments, methods calling
setters and setters calling methods, an owning-array queue, mutually recursive
mutation, copyable child updates, caught errors with explicit restoration,
nominal aliases and const-root reads. Each composition requires result `42`.

Fourteen negative sources cover readonly fields and type checking, const-root
mutation directly and through a helper, returning/storing/passing away `this`,
receiver rebinding, getter-to-mutator calls, use after whole-class transfer,
conflicting receiver uses within one call, reuse after consuming an argument
and partial owner extraction. Invalid programs are analyzed, never executed.

Compiler memory tests use **33 source-module graphs**: the typed matrix,
scalar allocation workload, sixteen compositions, the published example and
fourteen invalid programs. Three invalid sources reject in the frontend;
eleven proceed to downstream KIR validation, where they reject. Instrumented
compiler results must match the ordinary compiler byte for byte, including
normal diagnostics.

The KIR tests additionally check recursive fixed-point mutation inference,
read-only inference, stable encode/decode, forbidden return/local transfer/
consuming call/rebinding, incompatible explicit modes and scalar contracts.
Explicit readonly contracts still reject mutation; an explicit exclusive borrow
may conservatively cover a read-only body.

## Validation modes and limits

Generated programs use Clang at O0/O2, GCC, ASan+UBSan and full Valgrind as
selected by each permanent workload. Composition probes use Clang O0/O2,
ASan+UBSan and Valgrind. The compiler itself is rebuilt independently for
ASan+UBSan; Valgrind uses the ordinary checked compiler.

Sanitizer executables use non-PIE and DWARF4. ASan runs with leak detection
disabled because the LSan runtime positive control reports an unsupported
ptrace environment. LSan skips provide **no leak-free evidence**. Full Valgrind
uses `--leak-check=full --show-leak-kinds=all --errors-for-leak-kinds=all` and
`--error-exitcode=99`. No runtime crash, allocation exhaustion or loop-limit
failure is used as a positive control.

Kenbi runs before compiler/generated C++ compilation with ownership, bounds
and initialization checking enabled. Static-only controls must reject a
double free, unchecked index and uninitialized read. All 199 frontend
translation units must report file scope for all three axes and no unchecked
function names or unsafe vouches. Its reported aggregate counters are
`memoryFunctions=0`, `verified=0`, with 632 reported function-name entries;
these counters are not described as 632 memory proofs.

## Executed results

The final **22-group** source/ownership regression batch passed in **734.264s**
with a fresh whole-frontend Kenbi gate and integrity-checked ordinary compiler
snapshot reuse. The seven new owning-method groups all passed. All **19
positive preflight graphs**, **24 read-only / 36 mutable receiver contracts**,
**16 executable compositions** (80.98s) and **14 stage-specific rejections**
(0.55s) passed. Encode/decode preserves nonconsumption and inferred modes.

The typed Go matrix passed Clang O0/O2, GCC, ASan+UBSan and Valgrind in
**16.77s**. The scalar allocation workload passed its five configurations in
**7.13s**. All **33 compiler graphs** passed ASan+UBSan (**265.32s**, including
its independent compiler build) and full Valgrind (**65.97s**), with exact
ordinary KIR or diagnostics. The compiler-memory group took **332.14s**.

The other fifteen groups cover existing copyable-class setters and allocation
behavior, readonly class methods and nominal rejection, temporary and generic
Box borrowing, owning-record behavior, and the earlier owning-setter matrix,
compositions, contracts, allocations and invalid inputs. The earlier setter
negative for ordinary-method mutation was replaced by receiver consumption;
positive ordinary mutation now has its own executable coverage.

A separate **21-group KIR regression** passed in **9.168s**, including the
three new nonconsumption groups, recursive inference, existing owner validation
and ownership sequencing. The four coverage/source-driver/CLI packages passed
as well. These are selected regressions, not a full repository test run.
Durations include compilation and instrumentation; they are not performance
benchmarks.

To reproduce the main feature and ownership regression selection from the
project root, select a working Kenbi release executable and run:

```sh
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(OwnedMethod.*|OwnedSetters|OwnedSetter(Contracts|Allocations|Shapes|Rejections)|OwnedBorrows(FreshTemporary|Rejections)|ClassSetters|ClassSetter(Rejections|Allocations)|Classes(Differential|Rejections|Lowering)|OwnedRecords(Rejections|Differential))$' \
  -timeout=30m -count=1 -v
```

## CLI example

The published `examples/owned-methods.kirsrc` was also generated through the
`hakuryu` command with `-executable`. Its generated C++ passed a separate
three-axis Kenbi gate covering 36 reported function-name entries before
compilation. Clang O2 ASan+UBSan printed `42` and exited zero. The ordinary
non-PIE O2 executable also printed `42` under full Valgrind: zero errors,
2 total allocations / 2 frees and zero bytes / blocks at exit. The allocation
count includes process I/O runtime activity; it is not a claim of two Box
allocations.

## Source provenance

The checker is a release build of captured working-tree sources based on
HEAD `348886e40bad226bf2546c652a4afe562056473c`, package version 0.1.2.
The source capture is kept fixed for the test run. A later recapture of the
changing checker working tree failed to build with `undeclared field: curLanding`
in `src/frontend_c.nim`; it supplies no verification evidence. All results here
use the successfully built checker manifest below, rather than claiming that
the later unfinished source was tested.

Canonical manifests map
relative filenames to SHA-256 values in sorted-key, two-space-indented UTF-8
JSON without a trailing newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 361 | `5e7b18498d8bf1bf1200718b874ff2a5f499081343c05c814ae6fcf02a772da8` |
| Flat production KIR Go, excluding tests | 277 | `290cfeb2778d46398feb9ce686d5a7adbc818661a78ef10b90d08b70fdea376a` |
| Kenbi Nim source/package metadata | 22 | `2c10022df71dde819e205b714f843d742c0e354f47520437c01bbc3e269bbbde` |
| Checksums dependency | 8 | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |

The ordinary compiler snapshot binary SHA-256 is
`edd19dface8709f92257bba5920e97ad1afabeb018ebc3160acc4a2a944fdfa4`.
Snapshot validation checks source/compiler/flags/binary consistency, not
artifact authenticity. Instrumented compiler builds do not reuse the snapshot.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Static Go checks

`go vet` passed for KIR, sourcecompiler, sourcecli, coverage-report and the
Hakuryu command. Extending vet to the entire frontend test package also reports
three diagnostics in unchanged Go reference fixtures: one self-assignment in
`destructuring_test.go` and two wide shifts in `constant_expressions_test.go`.
This report does not claim a clean package-wide vet result for those fixtures.

## Progress accounting

The original source capability checklist remains **2 complete / 46 partial /
0 pending out of 48** (4.2% complete, 100% first-use reach). The separate native
correspondence inventory remains **6 complete / 22 partial / 9 pending out of
37**; the high-level inventory remains **18 partial out of 18**. This extends
usable class and automatic-ownership support within existing partial goals.
It does not establish complete C++ class support or all-language compatibility.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), and permanent tests
in `internal/cppfrontendtest/owned_method_*_test.go` and
`kir/no_consume_test.go`.

## Temporary-file cleanup

The task-owned checker copies, Nim/Go caches, ordinary/instrumented compiler
artifacts, generated programs and temporary logs were removed after results
were recorded. Unique-inode allocated blocks measured **420.8 MiB**
(441,262,080 bytes) immediately before deletion. No unrelated temporary
directories were removed.

## Subsequent value-argument snapshots

[Value-argument snapshots](owner-call-snapshots.md) extend direct owning method
calls to complete their concrete value arguments before the final receiver
borrow. The earlier same-call read/update rejection is superseded for that
checked profile. Its replacement negative checks an unstaged enclosing alias
conflict; the other ownership protections remain applicable.
