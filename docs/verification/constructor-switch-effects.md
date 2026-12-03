# Constructor switch-effect verification

Date: 2026-11-20.

The [constructor switch-effect profile](../cpp-constructor-switch-effects.md)
retains ordinary effect-only switches inside initialization helpers. The effect
classifier is split into `class_initialization_effects.cpp`/`.hpp` and registered
in the CMake frontend target. It keeps loop and switch transfer contexts separate
and does not introduce new definitely initialized fields. Field-initializing
switch decisions retain their existing independent analysis and budgets.
KIR schemas, runtime ownership and C++ emission remain unchanged.

## Behavioral workloads

A reviewed native scalar trace compares **512 inputs × 10 complete uint64
values = 5,120 observations per native mode** against handwritten Go. The Go
model uses separate functions for lexical cleanup and explicit transfer results
for nested loop exits. The workload includes a once-evaluated switch subject,
braced fallthrough, default-free switches, conditional/labeled break and
continue, nested loops/switches, mutable incoming fields, lexical `defer`, fresh
Box mutation/consumption and independent binary-string/class/bound-method
snapshots. Canonical KIR round-trips without source-only markers.

A second matrix compiles the same constructor AST with standalone source tracer
functions. Another **512 × 10 observations per mode** match Go with trace/count
fields intentionally zero. This is a self-contained compiler-memory input; it
does not replace the observable native trace workload.

An independent C++ reference uses an ordinary constructor, switch/loop control,
inline noncopyable RAII guards, explicit value captures, strings and
`std::unique_ptr` transfers. **1,024 evaluations × 10 complete values = 10,240
observations per mode** compare directly with generated C++. A separate Go
checksum **9070625566305541866** covers every returned value.

Twelve composition programs return **42**. They cover an optional default,
conditional case breaks, loop continuation, default-middle fallthrough, lazy
stateful case expressions, binary string subjects, case-local shadowing,
labeled loop jumps, do/while with lexical cleanup, nested selections, mutable
Box borrowing, initialized aggregate-field updates and consecutive switches.

The public CLI example returns **42**, including a continue that skips the loop
body's trailing statement. A separate library workload imports a source helper
and exposes public C++/selected scalar C ABI wrappers to a separately compiled
C++ client: **512 inputs × 2 complete values = 1,024 observations per mode**.
This is not a literal public source-class ABI or a standalone C-client test.

## Rejection and compiler memory

Sixteen invalid inputs reject field initialization inside loops, incomplete
switch field sets, continue without a loop, uninitialized field reads in case
bodies/subjects/labels, case-local escapes, unknown break/continue labels,
duplicate/type-mismatched cases, unbraced case guards/declarations, partial-object
reads, compound first initialization and readonly writes after construction.
A separate source-to-KIR ownership check rejects a read after a static setter
consumes a local owner inside a switch. Invalid source applications are not
compiled or executed as native programs.

The compiler-memory corpus contains **29 inputs: 13 accepted / 16 rejected**.
ASan/UBSan and full Valgrind compare output/diagnostics byte-for-byte against the
ordinary frontend. No intentional crash, exhaustion or uncaught cleanup-failure
workload is introduced.

## Static and runtime checks

A fresh unmodified release build of committed Kenbi checks **216 frontend
translation units / 685 reported function-name entries** before compilation.
Ownership, bounds and initialization are file-wide, with no findings/vouches.
Positive controls precede frontend builds. Frontend counters remain **0 modeled
memory functions / 0 verified**; these counters do not count every operation
checked by the file-wide axes. Optional lock/tagged-union axes remain off.

The standalone C++ model passes direct Kenbi checks on **11 reported function-name
entries**, all mandatory axes file-wide, without findings/vouches. Counters are
**3 modeled / 3 green / 2 verified / 3 adopted / 0 red**, **100% contracted / 67%
verified coverage**. Reviewed `@borrows(v)` and `@moves(owned)` lifetime contracts
put `resource` and `take` on the trusted frontier. These counts do not claim every
reference operation independently verified. GCC warning/error syntax checking
also passes.

The generated public example passes direct Kenbi checks on **23 reported
function-name entries**, all mandatory axes file-wide, without findings/vouches.
It has **0 modeled memory functions**. Clang O2, ASan/UBSan and full Valgrind
return **42**. Memcheck reports **0 errors**, **0 bytes / 0 blocks at exit**,
**2 allocations / 2 frees**, and **76,800 total allocated bytes**, including
runtime/library activity.

Sanitized binaries use non-PIE/DWARF4; ASan leak detection is disabled. Full
Valgrind treats all leak kinds as errors with exit code 99. LSan runtime controls
that report ptrace incompatibility skip without leak-free credit. No concurrency,
TSan, cross-platform, freestanding or whole-program WCET claim is added.

## Recorded results

The final focused batch passes **28 top-level groups in 1,081.407 seconds**:
**9 new constructor switch-effect groups and 19 existing groups**. Existing
coverage includes constructor control/completion/continuations/incoming-field
updates, initialization leaves and switches, native constructor effects, static
writes and constructor/ordinary deferred calls with their rejection corpora.

The **29-input compiler-memory corpus** passes ASan/UBSan (**417.67 seconds**,
including instrumented frontend build) and full Valgrind (**74.97 seconds**).
Output/diagnostics remain byte-identical to the ordinary frontend. New source
matrices, the independent C++ model, twelve composition programs and the CLI
example pass Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind. The separate library/client matrix passes Clang O0/O2, ASan/UBSan and
full Valgrind. LSan skips remain environment-control skips, not passes.
This is focused verification, not a full repository regression or a runtime
performance benchmark.

## Related verification limits

Capability-report, source compiler, source CLI and public CLI package checks
pass. Capability-report checks, including CMake translation-unit inventory
registration, take **18.338 seconds**. Full Go vet reports two existing
oversized-shift reference diagnostics and one parallel-loop self-assignment
diagnostic. The remaining analyzers pass with `shift`/`assign` disabled; this is
not an unqualified full-vet pass. Mandatory Kenbi axes remain enabled.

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
are retained. This extends existing constructor/class/function/owner/switch/
loop/deferred-cleanup scopes. Counts are not whole-language completion or an
exhaustive C++ API inventory.

## Remaining scope

General captured mutable/escaping owners, availability-weakening loop fixpoints,
constructor/source-error propagation, source manual regions and native public
source-class ABI remain separate work. This change preserves the initialized
field set while walking effects; it does not infer new fields from selected
loop iterations or arbitrary switch paths.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConstructorSwitchEffects.*|ConstructorDefer(Effects|Rejections)|Constructor(Leaves|Control|Switches|Completion|FieldUpdates|Continuations)(Differential|Rejections)|ConstructorLeavesNativeEffects|ConstructorStatic(Writes|Rejections)|DeferredCalls(Differential|Rejections))$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
go vet -buildvcs=false ./tools/coverage-report ./internal/cppfrontendtest
# Remaining analyzers after reviewing the three reference diagnostics:
go vet -buildvcs=false -shift=false -assign=false ./tools/coverage-report ./internal/cppfrontendtest
```

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend/manifest paths are relative to `frontend/cpp`, KIR paths to `kir`,
checker paths to its package, and test/example/native-fixture paths to the
project. Inventories are not executed test counts or a whole-repository
attestation. The unmodified checker matches committed revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef`.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 394 | `792e53d17b3c5c816b6ef21e7c800a2b63f3a38d26a10b6c75709829bf6e498a` |
| CMake frontend manifest | 1 | `ac48bee34bcf5f0c1cc50ed9ba4afe71616a51bf912b31390e8d35110444a5d1` |
| KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New constructor switch-effect tests and public example | 6 | `22fd567d2c1a434b11df9e23b29d4eda6b1a6dcab94f0223f89d5fe0570fe137` |
| Native enum trace fixture | 1 | `e3b70ac67850294c709946f25ef96575c31fe65f94827feff8e9b9b8163df5ab` |
| Checker sources | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `6668712908323773021817623a07df93b48c8eb28c6f2bb7a309791f93f8d01e` |
| Ordinary frontend executable | — | `8d164530aed8f710bf5b85f785dacd9283dbf8450b5127e9c204a1e2a27f6e35` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**.

## Temporary artifact cleanup

After every task process completed, the task-specific temporary directory was
removed, including copied checker/dependency sources, caches, snapshots,
binaries, reference inputs and raw logs. It contained **3,518 files /
270 directories**, occupying **362,594,304 allocated bytes
(345.80 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **348,974,569 bytes**. Unrelated
temporary files were retained. Source tests, the public example and these
verification records remain in the project.
