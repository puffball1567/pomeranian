# Constructor/defer verification

Date: 2026-11-20.

The [constructor/defer profile](../cpp-constructor-defer.md) admits ordinary
deferred calls in constructor first-initialization leaves and local loop
effects. Existing constructor lowering validates field dependencies and keeps
lexical helpers. The existing KIR defer operation and C++ scope guards remain
unchanged; this is a source capability extension.

## Behavioral workloads

A reviewed native scalar trace observes registration effects and scope cleanup.
**512 inputs × 10 complete uint64 values = 5,120 observations per native mode**
are compared to handwritten Go. Separate small Go functions model lexical
scope exit rather than Go's function-exit defer semantics. The workload checks
explicit argument evaluation, default expressions evaluated at invocation,
LIFO, mutated owning-string snapshots, loop continue/break, braced switch
fallthrough, initialized-field dependencies and fresh Box scalar snapshots
followed by ordinary owner consumption. Constructed class copies and saved
bound methods retain independent values. Canonical KIR round-trips without
source class/static-write/checked-value markers.

A second matrix compiles the same constructor AST with standalone source tracer
functions. Its **512 × 10 observations per mode** match Go with trace/count
fields intentionally zero. This supplies a self-contained compiler-memory input;
it is not a substitute for the observable native trace workload.

The independent C++ reference uses an ordinary constructor, inline noncopyable
RAII cleanup guards, explicit value captures, `std::unique_ptr` transfers and
`std::string` copies. **1,024 evaluations × 10 complete values = 10,240
observations per mode** are compared directly with generated C++. A separate Go
checksum **12271960894287390613** covers every returned value.

Ten composition programs return **42**, including argument copies followed by
mutation, initialized-field reads, nested blocks, handled cleanup-local errors,
loop jumps, braced case fallthrough, completing constructor returns, incoming
field updates, a scalar read followed by owner consumption, record/value-class
snapshots and capture-free function values.

The public CLI example observes deferred cleanup through its scalar native
trace and returns **42**. A separate library workload imports cleanup through a
source module. A separately compiled C++ client exercises public C++ and selected
scalar C ABI wrappers: **512 inputs × 2 complete values = 1,024 observations per
mode**. This is not a literal public source-class ABI or a standalone C-client
test.

## Rejection and compiler memory

Fourteen invalid sources cover uninitialized field/partial-object reads,
instance methods before completion, TDZ values, mismatched branch field sets,
loop-first initialization, wrong argument types, unknown/nonvoid cleanup,
Box/reference captures, throwing cleanup, unbraced case guards and readonly
writes. A separate source-to-KIR check rejects evaluation through an already
consumed local owner; no invalid application is compiled as a native program.

The compiler-memory corpus contains **25 inputs: 11 accepted / 14 rejected**.
ASan/UBSan and full Valgrind compare frontend output/diagnostics byte-for-byte
against the ordinary frontend, including accepted and rejected paths. No
intentional process crash, exhaustion or uncaught cleanup failure is introduced.

## Static and runtime checking

A fresh unmodified release build of committed Kenbi checks **215 frontend
translation units / 684 reported function-name entries** before C++ compilation.
Ownership, bounds and initialization are file-wide with no findings/vouches.
Positive controls precede frontend builds. The frontend counters are **0 modeled
memory functions / 0 verified**; these counters do not count every operation
checked by the file-wide axes. Optional lock/tagged-union axes remain off.

The standalone C++ reference passes direct Kenbi checks on **13 reported
function-name entries**, all three mandatory axes file-wide, without
findings/vouches. Counters are **3 modeled / 3 green / 2 verified / 3 adopted /
0 red**, **100% contracted / 67% verified coverage**. Reviewed `@borrows(v)` and
`@moves(owned)` lifetime contracts put `resource` and `take` on the trusted
frontier. These counts do not claim every reference operation independently
verified. GCC warning/error syntax checking also passes.

The reviewed scalar example header is checked as a C++ translation unit, with
**2 reported entries**, file-wide mandatory axes, **0 modeled memory functions**
and no findings/vouches. Included header contracts remain a separate trust
boundary from independently verified operations.

The generated public example passes direct Kenbi checks on **38 reported
function-name entries**, all mandatory axes file-wide, without findings/vouches.
Its **6 modeled memory functions are all verified**. Clang O2, ASan/UBSan and
full Valgrind each return **42**. Memcheck reports **0 errors**, **0 bytes / 0
blocks at exit**, **2 allocations / 2 frees** and **76,800 total allocated
bytes**, including runtime/library activity.

ASan/UBSan binaries use non-PIE/DWARF4 and disable ASan leak detection. Full
Valgrind treats all leak kinds as errors with exit code 99. LSan runtime-control
skips due to ptrace incompatibility do not earn leak-free credit. No concurrency,
TSan, cross-platform, freestanding or WCET claim is added.

## Recorded results

The final focused batch passes **26 top-level groups in 607.827 seconds**:
**9 new constructor/defer groups and 17 existing groups**. Existing coverage
includes constructor control/completion/continuations/incoming-field updates,
initialization leaves and switches, native constructor effects, static writes
and ordinary deferred-call behavior with their rejection corpora.

The **25-input compiler-memory corpus** passes ASan/UBSan (**294.57 seconds**,
including instrumented frontend build) and full Valgrind (**47.61 seconds**).
Output and diagnostics remain byte-identical to the ordinary frontend. New
source matrices, the independent C++ model, ten composition programs and the
CLI example pass Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind. The separate library/client matrix passes Clang O0/O2, ASan/UBSan and
full Valgrind. LSan skips remain environment-control skips, not passes.
This is focused verification, not a full repository regression.

## Related verification limits

Capability-report, source compiler, source CLI and public CLI package checks
pass; capability-report checks take **32.971 seconds**. Full Go vet reports the
existing two oversized-shift reference diagnostics and one parallel-loop
self-assignment diagnostic. The remaining analyzers pass with `shift`/`assign`
disabled; this is not an unqualified full-vet pass. Mandatory Kenbi axes remain
enabled.

The unrelated legacy bounded-owner case in the
[bounded-copy false-positive record](kenbi-bounded-copy-size.md) is not selected
by this constructor-focused batch. No exemption, new pass or resolution is
claimed for that case. The committed checker revision is unchanged.

## Progress accounting

The selected correspondence inventory remains **6 supported / 24 partial / 7
pending**, **30/37 usable low-level rows (81.1%)** and **6/37 fully supported**.
High-level rows remain **0 supported / 18 partial**. The mixed source capability
plan remains **2 supported / 46 partial / 0 pending**, **48/48 usable goals**.

Catalog **4**, acceptance goals/row IDs and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
remain unchanged. This extends constructor/class/function/owner/deferred-cleanup
scopes; the counts are not whole-language completion or exhaustive C++ API
coverage.

## Remaining scope

Existing captured-owner, resource, constructor completion and source-error
profiles remain in force. General mutable/escaping captures, source manual
regions, capability-bearing cleanup arguments, indirect/throwing cleanup,
freestanding defer and native public source-class ABI remain separate work.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConstructorDefer.*|Constructor(Leaves|Control|Switches|Completion|FieldUpdates|Continuations)(Differential|Rejections)|ConstructorLeavesNativeEffects|ConstructorStatic(Writes|Rejections)|DeferredCalls(Differential|Rejections))$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
go vet -buildvcs=false ./tools/coverage-report ./internal/cppfrontendtest
# Remaining analyzers after reviewing the three reference diagnostics:
go vet -buildvcs=false -shift=false -assign=false ./tools/coverage-report ./internal/cppfrontendtest
```

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend paths are relative to `frontend/cpp`, KIR paths to `kir`, checker paths
to its package, and test/example/native-fixture paths to the project. Inventories
are not executed test counts or a whole-repository attestation. The unmodified
checker matches committed revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef`.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 392 | `59cc3a571a25ac2070c728f9e13d3361a4ed6d024eeb05e92831f8eaef68f14d` |
| KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New constructor/defer tests and public example | 8 | `2365f023176a8ccfb81a72800d579d6b6399f4cef19dac82282b3959e9e0373b` |
| Native enum trace fixture | 1 | `e3b70ac67850294c709946f25ef96575c31fe65f94827feff8e9b9b8163df5ab` |
| Checker sources | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `210377781b1b248114c3383be3fe0a06872290f8d5e76f9ef701bd2524586e92` |
| Ordinary frontend executable | — | `bb224d4b773b0b5f1aed568e77ce62ede119b2fec6e716246ecf49aa62d8ea7c` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**.

## Temporary artifact cleanup

After every task process completed, the task-specific temporary directory was
removed, including copied checker/dependency sources, caches, snapshots,
binaries, reference inputs and raw logs. It contained **3,505 files /
269 directories**, occupying **359,956,480 allocated bytes
(343.28 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **346,338,215 bytes**. Unrelated
temporary files were retained. Source tests, public examples and these
verification records remain in the project.
