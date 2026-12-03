# Guarded constructor initialization verification

Date: 2026-11-20.

The [constructor recovery profile](../cpp-constructor-try-fields.md) accepts
fresh field assignments in a successful conditional arm when its opposite arm
always throws. Analysis now uses the same scoped continuation separation as
constructor materialization. The continuing lexical block is moved, not cloned;
the condition is evaluated once. Existing field/type/ownership checks and the
4,096-retained-statement budget remain in force. No new KIR operation or runtime
memory-management mechanism is added.

## Behavioral evidence

Both guard polarities use a reviewed native trace and compare **512 inputs ×
10 complete uint64 values per polarity** against handwritten Go. The independent
Go model uses status/code returns and lexical cleanup functions. It covers
normal completion, direct/transitive errors after initialization, recovery,
incoming writes, local ownership/consumption, deferred snapshots and class,
string and bound-method copies.

Each polarity also compares **1,024 evaluations × 10 complete values** with an
independent handwritten C++ constructor using typed exceptions, `std::unique_ptr`
and RAII cleanup. Go checksum **8500970314700262312** covers every numeric value
in that independent workload. These are full per-row comparisons; the checksum
does not replace them.

A separate test compares **512 inputs × 3 complete strings per polarity** with
both handwritten Go and handwritten C++. Hex output retains every byte,
including embedded NUL and invalid UTF-8. Long suffixes force heap-backed
storage; copies made before mutation retain their original bytes.

A native ordering test compares **512 inputs × 4 complete values per polarity**
with Go. The successful trace is `132579`; the recovered trace is `14679`.
These observe the single condition call, selected branch, branch-local deferred
cleanup, following protected work, constructor tail and final deferred cleanup.
The failing path skips successful-branch work and its cleanup.

Eight composition programs each evaluate normal, recovered and larger-input
construction and return **42**. They include multiple fresh fields, repeated
guards, field dependencies, Box locals, scoped cleanup, constant local arrows
and calls following complete initialization. Six invalid programs must exit 1
with diagnostics and no output: incomplete continuing paths, escaped branch
locals, pre-initialization reads, wrong field types and handler reads of
protected-only fields remain rejected.

The [public example](../../examples/constructor-try-guards/main.kirsrc) runs
through the CLI and returns **42**, checking normal/recovered construction and
independent long-string copies. A separate source library imports a throwing
validator and exposes nonthrowing C++ and selected scalar C ABI wrappers to a
separately compiled C++ client: **512 inputs × 2 complete values** match Go.

## Static and memory checks

A fresh release build of unmodified committed Kenbi
**a0f90062570f7eab42b2811fbd651d9f89800aa5** rejects static positive controls
before compiling the frontend. All **217 translation units / 690 reported
function-name entries** have ownership, bounds and initialization in file mode,
with no findings or unsafe vouches. Frontend modeled-memory counters are **0**;
this is not a claim that every memory operation is independently modeled.
Generated programs and the independent C++ reference are checked before native
compilation with the same mandatory axes.

An additional CLI-generated public example has **41 reported function-name
entries**, all three mandatory axes in file mode, and **7 modeled / 7 green /
7 verified / 7 adopted / 0 red**, without trusted-frontier entries or unsafe
vouches. Its additional Clang O2 and ASan/UBSan runs return **42**. Full Valgrind
also returns **42**, with **0 errors**, **0 bytes / 0 blocks at exit**,
**15 allocations / 15 frees**, and **78,048 total allocated bytes**. These totals
include exception/runtime and library activity; they are not a per-object cost
or performance benchmark.

The new compiler-memory corpus has **16 inputs: 10 accepted / 6 rejected**.
Instrumented frontend output and diagnostics are compared byte-for-byte with
the ordinary build. Rejected sources are compiler inputs; no invalid generated
application or intentional native crash is executed.

Native matrices use Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and
full Valgrind. The library/client matrix uses Clang O0/O2, ASan/UBSan and full
Valgrind. Sanitized binaries are non-PIE/DWARF4; ASan leak detection is disabled.
Valgrind checks all leak kinds and exits 99 on any reported error. LSan positive
controls reporting ptrace incompatibility skip without leak-free credit.

## Recorded execution

**43 distinct top-level groups have passing results: 9 new guarded-initializer
groups and 34 existing constructor/error/defer groups.** Verification ran in
three focused batches:

| Batch | Result | Time |
| --- | --- | ---: |
| New guard matrices, reference, compositions, rejections and compiler memory | 5 groups passed | 657.304 s |
| Existing regressions plus four supplemental guard groups | 36 groups passed; 2 new harness setup checks failed | 686.373 s |
| Corrected order/string checks and both shared numeric-reference groups | 4 groups passed | 164.601 s |

The two initial supplemental failures occurred before application execution:
a source test used `bool` instead of `boolean`, and a shared C++ numeric helper
was unused in the string-only driver under `-Werror`. Correcting the source
spelling and marking that optional reference helper `[[maybe_unused]]` resolves
them. All warnings remain errors; no checker axis or runtime check is disabled.
The four-group repeat covers both corrections and the shared reference users.
Its repeated numeric groups are counted once in the 43-group total.

The **16-input new compiler corpus** passes ASan/UBSan in **266.98 s**
(including instrumented frontend build) and full Valgrind in **28.79 s**.
The **34-input existing try-field corpus** separately passes ASan/UBSan in
**249.75 s** and full Valgrind in **52.88 s**. Across these **50 executed input
cases (27 accepted / 23 rejected)**, output/diagnostics match the ordinary
frontend exactly. All generated-code matrices, the CLI example and separate
library/client tests pass their completed native modes without sanitizer or
Valgrind findings. LSan remains an environment-control skip, not a pass.

All three native batches repeat the full Kenbi gate before compilation. The
unchanged ordinary frontend is reused only after its 395 source/header and
compiler digests match. This is focused verification, not a full repository
regression or a runtime performance measurement.

The four capability-report/source-compiler/source-CLI/public-CLI packages pass
again with caching disabled; capability-report tests take **15.544 s**. Full
Go vet reports the same three existing reference diagnostics: two oversized
shifts and one parallel-loop self-assignment. The remaining analyzers pass with
`shift`/`assign` disabled. This is not an unqualified full-vet pass; mandatory
Kenbi ownership/bounds/initialization checks remain enabled.

## Progress and boundaries

Catalog 4 and its acceptance goals are unchanged: selected low-level rows remain
**6 supported / 24 partial / 7 pending**, **30/37 usable (81.1%)**;
high-level rows remain **0 supported / 18 partial**. The original source plan
remains **2 supported / 46 partial / 0 pending**, **48/48 usable**. These separate
inventories are not whole-language completion percentages. This change extends
an existing partial constructor/error/conditional scope.

General exceptional initialization fixpoints, escaping value-helper errors,
exceptional outer-owner consumption/rebinding joins, source inheritance,
arbitrary error types, throwing callbacks, finally and native exception
translation remain separate work. Native/allocator failures are not source
error codes. No freestanding, WCET, concurrency or performance claim is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConstructorTryGuards.*$' -count=1 -v -timeout=35m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend and KIR paths are relative to their source directories, checker paths
to its committed package snapshot, and test/example paths to the project. These
are scoped source inventories, not a whole-repository attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 395 | `fcdcebf63bbf59ec50a0b4b0cfcdf32e4e83567c89d7178be4a8d39a271b8ff0` |
| Unchanged KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New/updated tests and public example | 8 | `ceac5b28552967eba22d3e539bc350ba95236bcf72833ca1be5cb8fc57dfbf06` |
| Committed checker sources | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `035d8af7b8e47b6c268689b5c88428d2e191d27b7cf72310f999bb0216739d21` |
| Checker release executable | — | `455ba8641c488ab698d0ab0058999585b9562909c7e82cdbf1fa410be2c771f9` |

The checker snapshot is compared byte-for-byte with all 22 files at the recorded
commit. Ordinary frontend snapshot reuse requires matching source/compiler
digests; it does not bypass either batch's full static gate. Sanitized frontend
builds are separate builds.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, caches, snapshots, binaries,
generated sources and raw logs. It contained **3,529 files / 270 directories**,
occupying **451,379,200 allocated bytes (430.47 MiB)** across unique filesystem
inodes, including directories. Logical non-directory size was **437,671,411
bytes**. Unrelated temporary files were retained; source tests, the public
example and this record remain in the project.
