# Nested source namespace verification

Date: 2026-11-19.

The later [static namespace alias report](namespace-aliases.md) extends this
profile with module-level aliases. Results and initial limits below retain
their recorded source snapshot.

The [nested namespace profile](../cpp-nested-namespaces.md) adds nested blocks,
dotted declarations/reopening, nearest ancestor function lookup and relative
child/sibling qualification. It retains ordinary typed KIR calls and automatic
ownership; no namespace object or runtime lookup is introduced. The original
[namespace report](namespace-declarations.md) records the preceding scope.

## Behavioral corpus

The new primary fixture compares **512 input pairs × 11 complete uint64 values
= 5,632 observations per mode** against handwritten Go. It covers three nested
levels, two sibling scopes, outermost namespace lookup before module fallback,
a nearer function hiding an outer
one, inherited default callbacks, captured arrows, lexical local shadowing,
generic calls, bounded ordinary recursion and automatic Box replacement.
Canonical KIR encode/decode is stable and contains no declaration-context or
namespace marker metadata.

An independent handwritten C++ implementation uses real nested/dotted C++
namespaces, lambdas, templates and `std::unique_ptr` replacement. Its separate
matrix compares **1,024 evaluations × 11 complete values = 11,264 observations**
with generated C++ and the independently calculated Go checksum
**17949524781651569539**. Both matrices
use Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.

Ten composition programs return **42**: mixed nested/dotted reopening,
nearest function lookup, relative namespace lookup over a same-spelled global
scope, an empty child, an inherited function sharing a type-conversion name,
an inherited builtin spelling, an inherited function sharing an outer constant
name, a relative qualified callback boundary, collision-free private identities
for underscored/dotted paths, and the accepted 16-component namespace boundary.
These use the same five native modes.

The public CLI example returns **42** through an ancestor call and dotted
reopening. A scalar freestanding program compares **203 signed inputs** against
Go under Clang O0/O2, ASan/UBSan and Valgrind. Existing core-object checks retain
no undefined symbols or writable static storage; this does not establish WCET,
hardware execution, bounded stack depth or a general bare-metal target profile.

Three source modules independently declare the same nested namespace path.
Root wrappers compose with module namespace imports and separate native
library/client translation units. **512 inputs × 2 complete values = 1,024
observations per mode** compare the public C++ wrapper and selected scalar C ABI
wrapper with Go under Clang O0/O2, ASan/UBSan and Valgrind. Public headers expose
no private namespace identities. The client is C++; no new standalone C-language
client is claimed.

## Diagnostics and compiler memory corpus

Sixteen single-file inputs reject inaccessible child names, explicitly
qualified parent-only members, function/child-namespace name conflicts in both
declaration orders, parameter/local/type-parameter shadowing, a child namespace
hiding an outer function, a namespace hiding a builtin, runtime function calls
in constant array extents, namespace objects, malformed/unclosed paths,
17-component nesting and a 257-byte complete path. Inputs are small ordinary
diagnostic cases; no resource-exhaustion or intentional native-crash test runs.

The new compiler-memory group contains **18 module graphs: 2 accepted and 16
rejected**. It compares normal output/diagnostics byte-for-byte with an
ASan/UBSan-instrumented frontend and full Valgrind. The existing namespace
compiler-memory group retains 26 graphs; its former nested-namespace rejection
now checks an unsupported anonymous namespace instead.

## Static verification

A fresh release build of unmodified Kenbi checks **211 translation units /
666 reported function-name entries** before native compilation. Ownership,
bounds and initialization are file-wide on all units, with no findings or
unsafe vouches. Positive controls detect static double-free, unvalidated index
and uninitialized-use examples without executing them. The frontend reports
**0 modeled memory functions / 0 verified**; those counters do not enumerate
all operations checked by the three mandatory file-wide axes. Optional lock and
tagged-union axes are not enabled for this increment.

The gate initially rejected a new file with function-only ownership scope.
Its annotation was corrected to file-wide checking before native compilation;
the complete gate then passed. No axis was disabled or checker source patched.

## Execution results

The primary and independent reference matrices pass all five active native
modes. CLI, freestanding and separate native library/client checks pass in
their stated modes. The final primary/reference/library group passes in
**134.421s**, including a fresh complete Kenbi gate. An earlier library fixture
used a public library name containing the private-name sentinel; correcting
that fixture and rerunning the group preserves the private-identity assertion.
No whole-batch success is assigned to the earlier run containing that fixture.

The final compiler-memory/import/export/lookup batch passes in **656.444s**.
Existing namespace exports/imports pass in **392.25s / 88.73s**, including their
generated native profiles and instrumented compiler inputs. The existing
26-input namespace compiler-memory group passes in **31.28s**. The final ten
lookup compositions pass in **16.44s**; all 18 new compiler-memory graphs also
pass ASan/UBSan and full Valgrind with byte-identical output/diagnostics.

Across focused runs, all **8 new groups and 9 existing regression groups** have
passing final results. Existing class operators, function overload differential
execution, namespace declaration/composition/reference/rejection groups and
namespace compiler memory/import/export groups are covered. This is focused
regression evidence, not a whole-repository pass. Capability-report, source
compiler, source CLI and public CLI Go package checks pass; relevant Go vet
checks pass.

LSan groups skip because the independent runtime control reports ptrace
incompatibility; no LSan leak-free result is claimed. ASan/UBSan and full
Valgrind pass without a reported sanitizer or Memcheck error. Sanitized native
executables use non-PIE and DWARF4; ASan does not supply the leak-free evidence.

The public example is separately processed through the public `hakuryu` CLI.
Its generated C++ passes direct Kenbi checks on **23 reported function-name
entries**, with ownership/bounds/initialization file-wide, no findings or
unsafe vouches and zero modeled memory functions. Clang O2 and ASan/UBSan
return **42**. Full Valgrind also returns **42** with **0 errors**, **0 bytes /
0 blocks** at exit, **2 allocations / 2 frees** and **76,800 total allocated
bytes**, including runtime/library activity.

## Progress accounting

This extends a partial row rather than adding or closing a row. The selected
low-level inventory remains **6 supported / 24 partial / 7 pending**, or
**30/37 usable rows (81.1%)**, with **6/37 fully supported**. High-level rows
remain **0 supported / 18 partial**. The independent mixed source plan remains
**2 supported / 46 partial / 0 pending**, with **48/48** usable goals.

Catalog version **4**, row IDs, acceptance goals and the goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are unchanged. Evidence/scope and remaining limits are updated; these counts
are not overall completion, complete C++ grammar or API-size-weighted coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NestedNamespace.*|NamespaceDeclarations|NamespaceCompositions|NamespaceReference|NamespaceRejections|NamespaceCompilerMemory|NamespaceImports|NamespaceExports|ClassOperators|FunctionOverloadsDifferential)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
```

Do not bypass the Kenbi pre-compilation gate or replace a failed check with a
skip. ASan disables leak detection; Valgrind independently checks all leak kinds
with error exit code 99. LSan leak-free evidence requires a working independent
runtime control. No new concurrency workload or native TSan claim is made.

## Source provenance

Inventory digests hash sorted relative UTF-8 paths, a NUL, file bytes and another
NUL. File inventories are not executed test counts. The checker snapshot is
unmodified.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 385 | `742b7c2a15799e1998bffec2853f1dea617d2865d946f45952cb64cb921a70cb` |
| Initial and nested namespace tests/examples | 14 | `0f2be4a982e4df8c3017b22996201959adfe1be9a8ed3898ade6274b39a73ef8` |
| Checker source snapshot | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `e7e7c76bc55f2bc6f09434c0a09871170960ab98e90a9c1d6e6bb742334a8499` |
| Ordinary frontend executable | — | `1a05a553dff9b8c83f72d2d42aa0c6154a1437d672baa1dc267096e0e33c8980` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10** and Valgrind **3.18.1**. No cross-platform execution claim is made.

## Remaining scope

Namespace-local types/constants/classes/imports, namespace aliases/exports,
`using`, anonymous/inline namespaces, extension methods and literal public
native namespace ABI remain separate work. Private source module scopes do
not merge across files. General C++ source ingestion and TypeScript runtime
namespace compatibility are not implied.

## Temporary artifacts

After the final audit, the task-owned temporary tree was removed: **3,254
files, 268 directories, 404,258,816 allocated bytes** (385.5 MiB).
Allocated usage counts each `(device, inode)` once and includes directory
blocks; logical file bytes were **391,704,030**. Copied checker sources,
Go/Nim caches, ordinary/instrumented compiler builds, generated probes, binaries
and raw logs were removed. Only this task's temporary artifacts were deleted.
Tests, examples, source fingerprints and verification results remain in the
repository.
