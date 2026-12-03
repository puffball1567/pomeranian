# Constructor try-field verification

Date: 2026-11-20.

The [constructor recovery initialization profile](../cpp-constructor-try-fields.md)
joins complete normal and recovered fresh field sets. A throwing-only protected
arm supplies no successful fresh values. Incoming mutable value parameters
preserve writes made before errors; fresh protected declarations are not handler
inputs. The dedicated classifier has a 4,096-retained-statement budget, and
ordinary source/KIR checking still enforces types, scopes and ownership. No
public KIR operation, runtime or manual memory-management requirement is added.

## Behavioral workloads

A reviewed native scalar trace compares **512 inputs × 10 complete uint64
values = 5,120 observations per native mode** with handwritten Go. Explicit
status/code returns and small scope functions model errors and lexical cleanup
without Go panic or dependence on native exceptions. The workload covers throws
before/after incoming-field updates, partial fresh scalar/string assignments,
direct/transitive raises, handler reinitialization, mutable catch codes, fresh
Box borrowing/consumption, deferred snapshots, observed cleanup order and
independent class/string/bound-method snapshots. Canonical KIR round-trips
without the internal `constructor-try-leaf` marker; initializer helper effects
remain nonthrowing.

The same constructor AST also runs with standalone source tracer functions.
Another **512 × 10 observations per mode** match Go with trace/count fields
intentionally zero. It is a self-contained compiler-memory input, not a
replacement for observable native trace testing.

An independent C++ constructor uses actual typed exceptions, mutable incoming
members, ordinary scalar/string assignments, `std::unique_ptr` lifetimes and
noncopyable RAII guards with explicit value captures. It does not read partial
fresh fields in the handler. **1,024 evaluations × 10 complete values = 10,240
observations per mode** compare directly with generated C++; independent Go
checksum **8500970314700262312** covers every value. Before integration, the two
independent models also agree on 1,024 rows under Clang O2. C++ member storage may
retain a partial string until replacement, while scoped source values unwind;
no native source-class identity or identical allocation schedule is claimed.

Sixteen composition programs return **42**. They cover direct and conditional
throws, throwing-only protected arms, incoming writes before mandatory throws,
matching field sets in nested blocks/conditionals, partial owning values followed
by recovery, aggregate-field updates, scoped owner transfers, Ref/TDZ catch
shadowing, catch-derived constant arrows, initialized deferred arguments,
loop/switch effects and whole-object snapshots after completion.

One former constructor/catch rejection is promoted to an executed positive
composition: each arm initializes `x`, and the surrounding constructor later
initializes `y`. Its earlier historical verification record describes the prior
source inventory; this is an intentional capability extension.

The public CLI example returns **42** and exercises heap-backed binary strings:
a fresh protected value precedes an error, the handler supplies a new value,
and class/string copies remain independent after mutation. A separate library
imports a raising source validator and exposes public C++/selected scalar C ABI
wrappers to a separately compiled C++ client: **512 inputs × 2 complete values =
1,024 observations per mode**. Headers remain `noexcept` and do not expose the
internal error representation. This is not a literal public source-class ABI
or a standalone C-client test.

## Rejection and compiler memory

Seventeen invalid inputs retain rejection of mismatched/missing successful field
sets, handler reads of partial protected fields, uninitialized/partial-object
reads, wrong field types, escaping errors, constructor completion or escaping
jumps inside initialization helpers, loop-first or compound-first initialization,
local scope escapes, readonly writes after construction and an over-budget
initialization try. The 4,097-call input is rejected normally by the compiler;
no generated application is executed for it.

Two separate source-to-KIR checks reject consuming or rebinding an owner visible
before a nested try. Fresh owners declared inside the outer protected/handler
scopes remain usable. This does not add exceptional outer-owner availability joins.

The compiler-memory corpus contains **34 inputs: 17 accepted / 17 rejected**.
ASan/UBSan and full Valgrind compare output/diagnostics byte-for-byte against the
ordinary frontend. No intentional crash, runtime exhaustion or uncaught cleanup
failure is executed.

## Checker builds and scope

The runtime regression batch starts with a fresh unmodified release build of
committed Kenbi **a0f90062570f7eab42b2811fbd651d9f89800aa5**. Its positive
controls and **217 frontend translation units / 690 reported function-name
entries** pass before native compilation. Ownership, bounds and initialization
are file-wide, without findings/vouches. Frontend counters are **0 modeled
memory functions / 0 verified**; those counters do not count every operation
checked by file-wide axes. Optional lock/tagged-union axes remain off.

An independent release rebuild of the same committed revision repeats the
positive controls and full frontend scope audit in **114.435 seconds**, with
the same mandatory file-wide axes and no findings/vouches. Both copied source
inventories are compared byte-for-byte with that commit and have the same
source digest. The runtime batch and repeated audit use separate executable
builds; their digests are recorded independently.

This revision adds path-sensitive setjmp/longjmp local-clobber checking. These
source workloads use structured source-error exceptions and do not call
setjmp/longjmp; no additional annotations or disabled checks are introduced.

The audit build also accepts the generated standalone primary program:
**57 reported entries**, **10 modeled / 10 green / 10 verified / 10 adopted /
0 red**, all mandatory axes file-wide, without findings/vouches. This is a
static audit of the standalone tracer version, not extra behavioral input credit.

The independent C++ model passes both release builds on **11 reported
function-name entries** with file-wide mandatory axes, without findings/vouches.
Counters are **4 modeled / 4 green / 3 verified / 4 adopted / 0 red**, **100%
contracted / 75% verified coverage**. Reviewed `@borrows(v)` and `@moves(owned)`
contracts put `resource` and `take` on the trusted frontier. The raising function's
owned local is in the verified counters. This is not a claim that every reference
operation is independently verified. GCC warning/error syntax checking passes.

The public generated example separately passes the latest checker before its
additional native builds: **40 reported entries**, **6 modeled memory functions /
6 verified**, all mandatory axes file-wide, no findings/vouches. Clang O2,
ASan/UBSan and full Valgrind return **42**. Memcheck reports **0 errors**, **0 bytes /
0 blocks at exit**, **13 allocations / 13 frees**, and **77,886 total allocated
bytes**, including strings, exception/runtime and library activity.

Sanitized binaries use non-PIE/DWARF4; ASan leak detection is disabled. Full
Valgrind treats every leak kind as an error with exit code 99. LSan controls that
report ptrace incompatibility skip without leak-free credit. No concurrency,
TSan, cross-platform, freestanding or whole-program WCET claim is added.

## Recorded results

The final focused runtime batch passes **34 top-level groups in 849.256 seconds**:
**9 new try-field groups and 25 existing groups**. Existing coverage includes
constructor catch/control/completion/continuations/incoming-field updates,
initialization leaves/switches, retained switch/defer effects, source-error
control/module/differential behavior, ordinary deferred calls and their selected
rejection corpora.

The **34-input compiler-memory corpus** passes ASan/UBSan (**251.04 seconds**,
including instrumented frontend build) and full Valgrind (**53.71 seconds**).
Both exceptional outer-owner rejection checks pass. New source matrices,
independent C++ comparison, sixteen composition programs and the CLI example
pass Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.
The separate library/client matrix passes Clang O0/O2, ASan/UBSan and full
Valgrind. LSan skips remain environment-control skips, not passes.

The latest-checker source-scope audit is a separate **one-group pass in 114.435
seconds**. Latest-checker primary/example/reference audits have no
findings/vouches; the example's additional native runs are recorded above.
This is focused verification, not a full repository regression or a runtime
performance benchmark.

## Related checks and limits

Capability-report, source compiler, source CLI and public CLI package checks
pass; capability-report checks, including CMake translation-unit registration,
take **19.352 seconds**. Full Go vet reports the two existing oversized-shift
reference diagnostics and one parallel-loop self-assignment diagnostic. The
remaining analyzers pass with `shift`/`assign` disabled; this is not an
unqualified full-vet pass. Mandatory Kenbi axes remain enabled.

The unrelated legacy case in the
[bounded-copy false-positive record](kenbi-bounded-copy-size.md) is not selected.
No new pass, exemption or resolution is claimed for that case under this
checker revision.

## Progress accounting

The selected correspondence inventory remains **6 supported / 24 partial / 7
pending**, **30/37 usable low-level rows (81.1%)**, **6/37 fully supported**.
High-level rows remain **0 supported / 18 partial**. The mixed source capability
plan remains **2 supported / 46 partial / 0 pending**, **48/48 usable goals**.

Catalog **4**, row IDs/acceptance goals and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are retained. This extends constructor/class/function/owner/error/conditional/
deferred-cleanup scopes. Counts are not whole-language completion or an exhaustive
C++ grammar/API inventory.

## Remaining scope

General exceptional field/owner fixpoints, escaping constructor or value-helper
errors, completion transfers inside initialization joins, mutable/escaping
captures, arbitrary error types, throwing callback/generic signatures, native
exception translation, finally, source manual regions and native public
source-class ABI remain separate work. Source errors do not catch runtime traps
or native/allocator exceptions.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConstructorTryFields.*|ConstructorCatch(Shapes|Rejections|OwnershipRejections)|ConstructorSwitchEffects(Reference|Rejections)|ConstructorDefer(Effects|Rejections)|Constructor(Leaves|Control|Switches|Completion|FieldUpdates|Continuations)(Differential|Rejections)|SourceErrors(Differential|Rejections|ControlFlow|Modules)|DeferredCalls(Differential|Rejections))$' \
  -count=1 -v -timeout=40m
KIR_KENBI=<path-to-latest-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendKenbiOwnershipScope$' -count=1 -v
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
go vet -buildvcs=false ./tools/coverage-report ./internal/cppfrontendtest
# Remaining analyzers after reviewing the three reference diagnostics:
go vet -buildvcs=false -shift=false -assign=false ./tools/coverage-report ./internal/cppfrontendtest
```

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend/manifest paths are relative to `frontend/cpp`, KIR paths to `kir`,
checker paths to their respective package snapshots, and test/example/native
fixture paths to the project. Inventories are not executed test counts or a
whole-repository attestation. The test inventory includes the existing rejection
file updated when a case was promoted to positive execution. Both checker builds match the same committed source; their distinct
verification roles are recorded above.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 395 | `2a11598879dbcb87527b340fc22257c941b3accce0401f3fc4f318dbb16430a8` |
| CMake frontend manifest | 1 | `e21afd67402c5ba3aa36e7d245e69fffa2d40c2e770616836d4f1c2dd3315ec2` |
| KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New/updated try-field tests and public example | 7 | `ba13b500e0039a7a98dd46f0d05c666ea3e2252d0119e29e033959a50430e893` |
| Native enum trace fixture | 1 | `e3b70ac67850294c709946f25ef96575c31fe65f94827feff8e9b9b8163df5ab` |
| Initial checker sources | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Audit checker sources | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Initial checker release executable | — | `67d3e08f80e528571e7b11ee0ea8e0980431435bc88ddf88b463ed3c2f4e70fe` |
| Audit checker release executable | — | `c47024259e75546a7f1ec469dc61e59ade67ea63b9cd83cf29ef2b88d4530ab6` |
| Ordinary frontend executable | — | `fcfa140268cfc526354a8e8414dd1f4c9886380c26701b0b71b6978b4cda8c9e` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**.

## Temporary artifact cleanup

After every task process completed, the task-specific temporary directory was
removed, including both checker/dependency source copies, caches, snapshots,
binaries, reference inputs and raw logs. It contained **3,646 files /
276 directories**, occupying **431,382,528 allocated bytes
(411.40 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **417,494,301 bytes**. Unrelated
temporary files were retained. Source tests, the public example and these
verification records remain in the project.
