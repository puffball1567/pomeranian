# Namespace-local alias verification

Date: 2026-11-19.

The [scoped alias profile](../cpp-scoped-namespace-aliases.md) extends source
namespace aliases to named namespace bodies. Types, constants and functions
retain their existing identities and automatic ownership contracts. Target
resolution and finite member-view expansion use separate iterative work lists;
KIR and C++ backend schemas are unchanged.

## Behavioral corpus

The primary source workload compares **512 input pairs × 10 complete uint64
values = 5,120 observations per native mode** against handwritten Go. It covers
relative forward aliases, alias chains crossing root/nested scopes, ancestor
views, a nearer child alias masking its parent, array extents/types/constants,
defaults, generic callbacks and inferred owning-record borrowing/replacement.
Canonical KIR survives encode/decode and is byte-identical to the same source
with aliases replaced by fully qualified original targets.

An independent C++ model uses actual namespace aliases, `using` types,
`constexpr` arrays and `std::unique_ptr` replacement. Its **1,024 evaluations ×
10 complete values = 10,240 observations** are compared directly with generated
C++; handwritten Go checksum **8731130056039935875** independently checks all
result values. Both matrices pass all five completed native modes.

Thirteen composition programs return **42**: ordinary local lookup, semicolon
omission, nearest ancestor lookup, reopening/forward references, qualified root
views, cross-scope alias paths, empty namespace views, overload groups, imported
type/value members, type-only imports, nearer alias shadowing, captured callbacks
and the shared **64-declaration** root/local alias boundary.

A public CLI example returns **42**. The scalar freestanding workload compares
**203 signed inputs** with Go and inspects its core object for undefined symbols
and writable statics. This does not establish hardware support, bounded stack
use or WCET. Three independent source modules use the same scoped alias names;
root exports publish types/constants/functions. A separate C++ client exercises
public C++ and selected scalar C ABI wrappers against **512 input pairs × 2
complete values = 1,024 observations per mode**. Public headers expose no
private namespace implementation names.

## Diagnostics and compiler memory

Rejected inputs cover unknown targets, forward/self cycles, duplicate aliases,
namespace/type/value/function collisions, reopened alias paths, recursive member
views, non-namespace and hidden targets, lexical alias leakage, parameter/local
shadowing, missing members, member exports, malformed declarations, combined
alias-count limits, type-only import filtering and private imported members.
Invalid programs are diagnosed before native execution. No intentional native
crash or resource-exhaustion workload is introduced.

The compiler-memory corpus includes the primary workload, every composition
program and all rejected module graphs: **14 accepted / 29 rejected graphs**.
ASan/UBSan and full Valgrind compare
ordinary and instrumented output/diagnostics byte-for-byte.

## Static and runtime checks

An unmodified release build of the current committed Kenbi source checks
**214 frontend translation units / 678 reported function-name entries** before
C++ compilation. Ownership, bounds and initialization remain file-wide;
mandatory positive controls run first. No safety vouches or disabled
mandatory axes are used. Generated native workloads are separately checked
before compilation. Modeled-memory counters are recorded separately from
file-wide axis coverage: the frontend reports **0 modeled memory functions /
0 verified**. Those counters do not count every checked operation. Optional
lock/tagged-union axes remain off for this increment.

Native behavioral matrices use Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan,
ASan/UBSan and full Valgrind. Freestanding and separate-library workloads use
their existing supported Clang O0/O2, ASan/UBSan and Valgrind profiles.
ASan disables leak detection; Valgrind treats all leak kinds as errors with exit
code 99. Sanitized executables use non-PIE/DWARF4. LSan runtime-control skips are
not credited as leak-free evidence. No new concurrency or TSan claim is made.

## Recorded results

The final targeted regression passes **23 top-level groups in 885.684 seconds**:
eight new scoped-alias groups and fifteen existing namespace/alias/data groups.
The **43 compiler graphs (14 accepted / 29 rejected)** pass ASan/UBSan and full
Valgrind with byte-identical ordinary output/diagnostics. The older root-alias
compiler-memory corpus also passes in the same batch. Source and executable
fingerprints are checked against the recorded provenance below.

Capability-report checks pass in **17.869 seconds**. Source compiler, source CLI
and public CLI package checks pass; Clang syntax checks on the four changed
translation units and standalone CMake configuration also pass. This is focused
verification, not a whole-repository regression or a separate full CMake build.

The generated CLI example separately passes direct Kenbi checks on **24 reported
function-name entries**, all three axes file-wide, no findings/vouches and zero
modeled memory functions. Clang O2 and ASan/UBSan return **42**. Full Valgrind
returns **42** with **0 errors**, **0 bytes / 0 blocks at exit**, **2 allocations /
2 frees**, and **76,800 total allocated bytes** including runtime/library work.

A full Go vet invocation reports three diagnostics in older reference
fixtures: two intentionally oversized shifts in
[constant expressions](../../internal/cppfrontendtest/constant_expressions_test.go)
and an intentional self-assignment in the
[destructuring reference](../../internal/cppfrontendtest/destructuring_test.go).
The remaining vet analyzers pass when `shift` and `assign` are disabled; this is
not an unqualified full-vet pass. Kenbi's three mandatory axes remain enabled.

## Progress accounting

The namespace correspondence row remains partial. The selected low-level
inventory stays **6 supported / 24 partial / 7 pending**, or **30/37 usable rows
(81.1%)** and **6/37 fully supported**. Managed rows stay **0 supported / 18
partial**. The independent mixed source plan stays **2 supported / 46 partial /
0 pending**, or **48/48 usable goals**.

Catalog version **4**, acceptance goals, row IDs and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are retained. This extends an existing usable feature; these counts do not
measure language completion or exhaustive C++ syntax/API coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ScopedNamespace.*|NamespaceAliases.*|NamespaceAlias.*|NamespaceData|NamespaceDataCompositions|NamespaceDataRejections|NestedNamespaceLookup|NamespaceDeclarations|NamespaceCompositions|NamespaceRejections)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
go vet -buildvcs=false ./tools/coverage-report ./internal/cppfrontendtest
# Other analyzers after reviewing the three intentional reference diagnostics:
go vet -buildvcs=false -shift=false -assign=false ./tools/coverage-report ./internal/cppfrontendtest
```

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend paths are relative to `frontend/cpp`, checker paths to its package,
and test/example paths to the project. Inventories are not executed test counts.
The checker snapshot matches committed revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef` and remains unmodified.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 390 | `7ba67cab970638566317b0862d0155cf3680d4a88a38070bea835fe8adb54497` |
| New scoped alias tests and public example | 7 | `2d268fc9cd38cb797c9be35d4c998724ada29ec8edfe7948fe3ec294a12a5df6` |
| Unmodified checker sources | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `60f8ab7b84f5a0814de0c1a4845b849591022ffff7fc698fe851dfaeba37339f` |
| Ordinary frontend executable | — | `f4368a25dab82d3a88f40f89bc35ada061e30fcd97e396b505e5488d0501ac76` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**. No cross-platform execution claim is made.

## Remaining scope

Recursive member views accepted by C++ remain diagnosed by the current finite
source profile. Alias exports/reopening, function-local aliases, namespace-local
classes/imports, `using` declarations and a literal public native namespace/type
ABI remain separate work. This is source namespace organization, not general
C++ header ingestion or TypeScript namespace compatibility.

## Temporary artifact cleanup

After every process completed, the task-specific temporary directory was removed,
including copied checker/dependency sources, caches, binaries, snapshots, CMake
configuration and raw logs. It contained **3,554 files / 278 directories**
and occupied **404,471,808 allocated bytes (385.73 MiB)** across
unique filesystem inodes, including directories. Logical non-directory size was
**390,699,040 bytes**. Unrelated temporary files were retained. Source tests,
examples and this verification record remain in the project.
