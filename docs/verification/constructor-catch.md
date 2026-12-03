# Constructor/catch verification

Date: 2026-11-20.

The [constructor/catch profile](../cpp-constructor-catch.md) retains internally
handled source errors inside initialization helpers. Effect analysis keeps the
definitely initialized field set fixed and carries loop, switch and handled-error
contexts. Handler-local catch names are excluded from helper environments while
protected-body dependencies remain in the outer scope. KIR transport, error and
ownership rules, runtime management and C++ emission are unchanged.

## Behavioral workloads

A reviewed native scalar trace compares **512 inputs × 10 complete uint64
values = 5,120 observations per native mode** against handwritten Go. Explicit
status/code returns model errors without Go panic or dependence on the native
exception implementation. Separate functions model lexical defer scopes. The
workload covers direct/transitive raises, local recovery, mutated catch codes,
nested catches/rethrows, loop/switch jumps through protected scopes, cleanup
before handlers and at handler exits, fresh protected/handler-local owners,
incoming-field updates and independent class/string/bound-method snapshots.
Canonical KIR round-trips without source-only markers.

A second matrix compiles the same constructor AST with standalone source tracer
functions. Another **512 × 10 observations per mode** match Go with trace/count
fields intentionally zero. This supplies a self-contained compiler-memory input;
it does not replace the observable native trace workload.

An independent C++ model uses real typed exceptions, ordinary try/catch and
constructor control, noncopyable RAII guards with explicit value captures,
`std::unique_ptr` lifetimes and owning strings. **1,024 evaluations × 10 complete
values = 10,240 observations per mode** compare directly with generated C++.
Independent Go checksum **17674515112836760387** covers every returned value.
Before integration, the independent Go and C++ models also agree on all 1,024
rows / 10,240 values under Clang O2. No intentional uncaught failure is executed.

Fifteen composition programs return **42**, covering mutable catch codes,
initialized-field updates, lexically caught rethrows, loop/switch jumps,
string/local mutation before errors, scoped owner consumption/unwinding,
constant arrow captures derived from catch codes, no-error paths, outer Ref and
TDZ name shadowing, and nested same-name handlers. Protected-body Ref dependencies
remain rejected rather than disappearing with the shadowed handler name.

The public CLI example returns **42** after catching an internal source error.
A separate library workload imports a raising source helper and exposes public
C++/selected scalar C ABI wrappers to a separately compiled C++ client: **512
inputs × 2 complete values = 1,024 observations per mode**. Public headers keep
`noexcept` and do not expose the internal source-error representation. This is
not a literal public source-class ABI or a standalone C-client test.

## Rejection and compiler memory

Eighteen invalid sources reject first field initialization through exceptional
paths, field/partial-object reads before completion, escaping constructor throws
or handler rethrows, invalid throw/catch types, catch/protected-local scope
escapes and redeclarations, throwing deferred cleanup, continue without a loop,
finally, loop-first initialization, genuine captured Ref dependencies and
readonly writes after construction.

Two separate source-to-KIR checks reject consumption or rebinding of an owner
visible before try. Fresh owners declared inside protected/handler scopes remain
usable. Invalid source applications are not compiled or executed as native
programs; this does not implement exceptional outer-owner joins.

The compiler-memory corpus contains **34 inputs: 16 accepted / 18 rejected**.
ASan/UBSan and full Valgrind compare frontend output/diagnostics byte-for-byte
against the ordinary frontend. No intentional process crash, exhaustion or
uncaught cleanup-failure workload is introduced.

## Static and runtime checks

A fresh unmodified release build of committed Kenbi checks **216 frontend
translation units / 685 reported function-name entries** before compilation.
Ownership, bounds and initialization are file-wide with no findings/vouches.
Positive controls precede frontend builds. Frontend counters remain **0 modeled
memory functions / 0 verified**; these counters do not count every operation
checked by the file-wide axes. Optional lock/tagged-union axes remain off.

The standalone C++ model passes direct Kenbi checks on **11 reported
function-name entries**, all mandatory axes file-wide, without findings/vouches.
Counters are **4 modeled / 4 green / 3 verified / 4 adopted / 0 red**, **100%
contracted / 75% verified coverage**. Reviewed `@borrows(v)` and `@moves(owned)`
lifetime contracts put `resource` and `take` on the trusted frontier. These
counts do not claim every reference operation independently verified. The
raising function's owned local is included in the verified counters. GCC
warning/error syntax checking also passes.

The generated public example passes direct Kenbi checks on **33 reported
function-name entries**, all mandatory axes file-wide, without findings/vouches.
Its **6 modeled memory functions are all verified**. Clang O2, ASan/UBSan and
full Valgrind return **42**. Memcheck reports **0 errors**, **0 bytes / 0 blocks
at exit**, **3 allocations / 3 frees**, and **76,936 total allocated bytes**,
including exception/runtime/library activity.

Sanitized binaries use non-PIE/DWARF4; ASan leak detection is disabled. Full
Valgrind treats all leak kinds as errors with exit code 99. LSan runtime controls
that report ptrace incompatibility skip without leak-free credit. No concurrency,
TSan, cross-platform, freestanding or whole-program WCET claim is added.

## Recorded results

The final focused batch passes **31 top-level groups in 586.903 seconds**:
**9 new constructor/catch groups and 22 existing groups**. Existing coverage
includes constructor control/completion/continuations/incoming-field updates,
initialization leaves and switches, constructor switch/defer effects, ordinary
deferred calls, source-error control/module/differential behavior and their
selected rejection corpora.

The **34-input compiler-memory corpus** passes ASan/UBSan (**252.61 seconds**,
including instrumented frontend build) and full Valgrind (**54.14 seconds**).
Output/diagnostics remain byte-identical to the ordinary frontend. New source
matrices, the independent C++ model, fifteen composition programs and the CLI
example pass Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind. The separate library/client matrix passes Clang O0/O2, ASan/UBSan and
full Valgrind. Both exceptional outer-owner rejection checks pass. LSan skips
remain environment-control skips, not passes. This is focused verification,
not a full repository regression or a runtime performance benchmark.

## Related verification limits

Capability-report, source compiler, source CLI and public CLI package checks
pass; capability-report checks take **16.717 seconds**. Full Go vet reports two
existing oversized-shift reference diagnostics and one parallel-loop
self-assignment diagnostic. The remaining analyzers pass with `shift`/`assign`
disabled; this is not an unqualified full-vet pass. Mandatory Kenbi axes remain
enabled.

The unrelated legacy bounded-owner case in the
[bounded-copy false-positive record](kenbi-bounded-copy-size.md) is not selected
by this constructor-focused batch. No exemption, new pass or resolution is
claimed for that case. The committed checker revision is unchanged.

## Progress accounting

The selected correspondence inventory stays **6 supported / 24 partial / 7
pending**, **30/37 usable low-level rows (81.1%)**, **6/37 fully supported**.
High-level rows stay **0 supported / 18 partial**. The mixed source capability
plan stays **2 supported / 46 partial / 0 pending**, **48/48 usable goals**.

Catalog **4**, row IDs/acceptance goals and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are retained. This extends existing constructor/class/function/owner/error/
loop/switch/capture/deferred-cleanup scopes. Counts are not whole-language
completion or an exhaustive C++ API inventory.

## Remaining scope

First initialization through exceptional field joins, escaping constructor
errors, general error values, exceptional outer-owner availability joins,
throwing callback/generic signatures, native exception translation, finally,
source manual regions, freestanding errors and native public source-class ABI
remain separate work. Runtime traps and native/allocator exceptions are not
handled as source-error codes.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConstructorCatch.*|ConstructorSwitchEffects(Reference|Rejections)|ConstructorDefer(Effects|Rejections)|Constructor(Leaves|Control|Switches|Completion|FieldUpdates|Continuations)(Differential|Rejections)|SourceErrors(Differential|Rejections|ControlFlow|Modules)|DeferredCalls(Differential|Rejections))$' \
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
| Frontend C++ sources/headers | 394 | `b6ef778fa1ce14bd95f7504bc19ffe4d3d03153043191c665a6e9e17421cf582` |
| KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New constructor/catch tests and public example | 6 | `e3abc6ac50548944cb31cf86fbfcbf1be2e8565ca53faf966ede1ecf687d35de` |
| Native enum trace fixture | 1 | `e3b70ac67850294c709946f25ef96575c31fe65f94827feff8e9b9b8163df5ab` |
| Checker sources | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `af9d78c0d879495c3f8649541f3fc9e1118d3cf6097cd42d2130b5c1f7529138` |
| Ordinary frontend executable | — | `be058eefc02cb0c79ede027059ccc30a69f43dfc49b51831f223a170fc4c4e97` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**.

## Temporary artifact cleanup

After every task process completed, the task-specific temporary directory was
removed, including copied checker/dependency sources, caches, snapshots,
binaries, reference inputs and raw logs. It contained **3,550 files /
271 directories**, occupying **409,554,944 allocated bytes
(390.58 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **395,784,950 bytes**. Unrelated
temporary files were retained. Source tests, the public example and these
verification records remain in the project.
