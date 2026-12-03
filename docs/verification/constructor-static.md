# Constructor/static-property verification

Date: 2026-11-20.

The [constructor/static-property profile](../cpp-constructor-static.md) lets
ordinary static writes participate in constructor initialization leaves and
loop effects. Existing field-dependency, completion and capture checking still
materializes the scoped helpers. KIR schemas, C++ emission and memory management
are unchanged.

## Behavioral evidence

A reviewed native scalar trace records calls inside initializers. **512 input
rows × 9 complete uint64 values = 4,608 observations per native mode** match
handwritten Go. The workload covers conditional/nested/switch initialization,
mutable incoming fields, loop continue, skipped logical RHS/setter calls,
getter/RHS/setter ordering, class aliases, binary owning strings, fresh mutable
Box borrows and owner consumption. Constructed class copies and saved bound
methods retain independent value snapshots. Canonical KIR round-trips without
source class/static-write/checked-value markers.

The same constructor AST is also compiled and executed with standalone source
tracer functions. That matrix checks another **512 × 9 = 4,608 observations per
mode** against Go, with the trace/call fields intentionally zero. This variant
provides self-contained compiler-memory inputs without a native binding prelude;
it does not substitute for the independently checked native effect workload.

A handwritten C++ model uses ordinary static functions, staged operands,
`std::unique_ptr` borrowing/transfers, `std::string` snapshots and a real class
constructor. **1,024 evaluations × 9 complete values = 9,216 observations** are
compared directly with generated C++; independent Go checksum **15400327114858349675** covers every
returned value. Both source matrices and the C++ model run under Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.

Ten composition programs return **42**, including quoted selectors, switch
fallthrough, early constructor completion, local loops with break/continue,
complete-object snapshots passed to a setter, mutable/consumed fresh owners,
incoming-field replacement, lexical blocks and local arrows. They run in the
same five completed native modes.

The public CLI example returns **42**; both initializer branches pass source/KIR
checking. A source helper imported through a scoped namespace alias is used in a
separate library workload. A separately compiled C++ client exercises public
C++ and selected scalar C ABI wrappers: **512 inputs × 2 complete values =
1,024 observations per mode** under Clang O0/O2, ASan/UBSan and Valgrind.
This is not a literal public source-class ABI or a new standalone C-client test.

## Diagnostics and compiler memory

Thirteen rejected sources retain rejection of partial-object/field reads,
instance-method reads before completion, compound first initialization,
incomplete/mismatched branch field sets, unknown/TDZ values, loop-first
initialization, wrong setter argument types, updates without readable getters,
runtime qualifier shadowing and post-construction readonly writes.
A separate KIR ownership check rejects reuse of a local owner consumed by a
static setter. Invalid applications are never compiled/executed as native code.
No intentional process crash or exhaustion workload is introduced.

The compiler-memory corpus contains **24 inputs: 11 accepted / 13 rejected**.
ASan/UBSan and full Valgrind compare output/diagnostics byte-for-byte with the
ordinary frontend, including both initialization and rejection paths.

## Static and runtime memory checks

An unmodified release build of the current committed Kenbi source checks
**215 frontend translation units / 683 reported function-name entries** before
compilation. Ownership, bounds and initialization remain file-wide, with no
findings/vouches or disabled mandatory axes. Positive controls run first.
Frontend counters are **0 modeled memory functions / 0 verified**; those
counters do not count every operation checked by the file-wide axes. Optional
lock/tagged-union axes remain off.

The public generated example separately passes direct Kenbi checks on **35
reported function-name entries**. All three mandatory axes are file-wide,
with no findings/vouches. Its **9 modeled memory functions are all verified**.
Clang O2, ASan/UBSan and full Valgrind return **42**. Memcheck reports **0 errors**,
**0 bytes / 0 blocks at exit**, **2 allocations / 2 frees** and **76,800 total
allocated bytes**, including runtime/library activity.

The standalone C++ reference model separately passes direct Kenbi checks on
**11 reported function-name entries**, all three axes file-wide. Its counters
are **3 modeled / 3 green / 2 verified / 3 adopted / 0 red**, with **100%
contracted**, **67% verified coverage**, and no findings/vouches. Reviewed
`@borrows(v)` and `@moves(owned)` lifetime contracts place `resource` and `take`
on its trusted frontier. These counts are not a claim that all reference-model
memory functions are independently verified.

ASan disables leak detection; full Valgrind treats every leak kind as an error
with exit code 99. Sanitized binaries use non-PIE/DWARF4. LSan runtime controls
report ptrace incompatibility and skip without leak-free credit. No concurrency,
TSan, cross-platform, freestanding or WCET claim is added.

## Recorded results

The final targeted batch passes **26 top-level groups in 726.846 seconds**:
**9 new constructor/static-property groups and 17 existing groups**. Existing
coverage includes initialization leaves/control/switches/completion/incoming
field updates/continuations, native constructor effects, static reads/writes and
related rejection corpora. The **24-input compiler-memory matrix** passes both
ASan/UBSan and full Valgrind with byte-identical output/diagnostics.

Capability-report checks pass in **32.817 seconds**. Standalone reference-model
GCC syntax checking also passes. This is focused verification, not a full
repository regression.

Capability-report, source compiler, source CLI and public CLI package checks
pass. Full Go vet reports the existing two oversized-shift reference diagnostics
and one parallel-loop self-assignment diagnostic. The remaining analyzers pass
with `shift`/`assign` disabled; this is not an unqualified full-vet pass. Kenbi's
mandatory axes remain enabled.

The checker committed revision is unchanged from the
[bounded-copy false-positive record](kenbi-bounded-copy-size.md). That unrelated
legacy bounded-owner case is not rerun in this constructor-focused selection;
no new pass, exemption or resolution is claimed for it.

## Progress accounting

The selected correspondence inventory remains **6 supported / 24 partial / 7
pending**, or **30/37 usable low-level rows (81.1%)** and **6/37 fully supported**.
High-level rows stay **0 supported / 18 partial**. The mixed source capability
plan stays **2 supported / 46 partial / 0 pending**, or **48/48 usable goals**.

Catalog version **4**, row IDs/acceptance goals and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are retained. This extends existing constructor/class/function/owner scopes;
these counts are not whole-language completion or exhaustive C++ API coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ConstructorStatic.*|Constructor(Leaves|Control|Switches|Completion|FieldUpdates|Continuations)(Differential|Rejections)|ConstructorLeavesNativeEffects|ClassStaticGetters(Differential|Rejections)|ClassStaticSetters|ClassStaticSetterRejections)$' \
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
are not executed test counts or a whole-repository attestation. The copied
checker matches committed revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef` and remains unmodified.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 392 | `fe4423559c77f931ddf002fc4c6e9f5a1fb238d3cd926fd9662e8a11dc958772` |
| KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New constructor tests and public example | 6 | `2ea79d874b59ae260efb8ce32e8a1a8f6abe728f0595c5e0ac7b316f3efeadca` |
| Native enum trace fixture | 1 | `e3b70ac67850294c709946f25ef96575c31fe65f94827feff8e9b9b8163df5ab` |
| Checker sources | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `161e14ab07c388f14ed93037adf08785548d0a9f457969ba25e59f031b73c66a` |
| Ordinary frontend executable | — | `5f4c9c96814449491d61dac38c856cd278780d23347c4639ecf25e58273209c4` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**.

## Remaining scope

Existing captured-owner, resource, constructor completion and source-error
profiles remain in force. General mutable/escaping captures, source manual
regions, generic/default/rest static setters, runtime static fields, dependency
source classes and native public class/property ABI remain separate work.

## Temporary artifact cleanup

After every process completed, the task-specific temporary directory was removed,
including copied checker/dependency sources, caches, snapshots, binaries,
reference source and raw logs. It contained **3,489 files / 269
directories**, occupying **359,424,000 allocated bytes (342.77
MiB)** across unique filesystem inodes, including directories. Logical
non-directory size was **345,916,949 bytes**. Unrelated temporary files were
retained. Source tests, examples and these verification records remain in the
project.
