# Namespace type and constant verification

Date: 2026-11-19.

The [namespace data profile](../cpp-namespace-data.md) adds transparent type
aliases and explicitly typed compile-time constants inside named namespaces.
It reuses ordinary type/value dependency resolution, automatic ownership and
typed KIR rather than adding runtime namespace or global initialization state.

## Behavioral evidence

The primary fixture compares **512 input pairs × 13 complete uint64 values =
6,656 observations per mode** against handwritten Go. It covers declaration
reordering, namespace/ancestor type lookup over same-spelled module types and
constants, array lengths from scoped constants, record/array constants, root
namespace aliases, defaults, local captured-value shadowing, local type aliases,
integer conversions and inferred owning-record borrowing/replacement. Canonical
KIR survives encode/decode; source declaration-context markers are absent.

An independent C++ model uses real namespace aliases, `using` declarations,
`constexpr` arrays/records, defaults and `std::unique_ptr` replacement. **1,024
evaluations × 13 complete values = 13,312 observations** match generated C++
and Go checksum **2466078752004255619**. Both matrices pass Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.

Twelve composition programs return **42** in those five modes: semicolon
omission; reopening; nearest ancestor type/value lookup; a namespace callback
type/default; generic specialization with a qualified type; local type aliases
over a namespace type or constant in an array extent; namespace type/value
spellings matching a builtin; record fields sharing namespace member names;
qualified array extents/types through a namespace alias; and a namespace-local
type sharing its spelling with a global namespace.

The public CLI example returns **42** from a record constant used as a default
argument. A scalar freestanding program compares **203 signed inputs** against
Go under Clang O0/O2, ASan/UBSan and Valgrind. Its core object retains no undefined
symbols or writable static storage. This is execution/object evidence, not a
hardware, bounded-stack or WCET proof.

Three source modules independently declare nested aliases/constants and export
root wrappers. The extended library test also publishes root type/constant
aliases from those scopes and uses imported types in public signatures. A
separate native C++ client exercises both public C++ and selected scalar C ABI
headers: **512 inputs × 2 full values = 1,024 observations per mode** under
Clang O0/O2, ASan/UBSan and Valgrind. Headers expose no private namespace
implementation names. This is not a literal matching C++ namespace/type ABI or
a new standalone C-language client test.

## Diagnostics and compiler memory

Twenty-eight small invalid sources reject same-kind duplicates, cross-kind
type/value/function collisions, namespace/member collisions, type/value/mixed
dependency cycles, runtime calls in constant initialization, inferred constants,
mutable namespace variables, resource-bearing constant allocation, member
exports, parent-only qualified members, value/function names used as types,
unknown dependencies, invalid array extents, initializer mismatches and a child
namespace incorrectly used as a same-spelled outer type.
Invalid programs are not emitted/executed as native code. No intentional crash
or resource-exhaustion workload is introduced.

The final compiler-memory group contains **31 module graphs: 3 accepted and 28
rejected**. ASan/UBSan and full Valgrind compare its output/diagnostics
byte-for-byte with the ordinary frontend. The added accepted/rejected boundary
graphs check the namespace/type shadowing rules under instrumentation as well
as ordinary value execution. All 31 inputs pass both instrumented modes. The older namespace rejection corpus
now rejects inferred constants and mutable declarations where its original
profile rejected the newly accepted typed constants and aliases.

## Static and runtime memory checks

A fresh unmodified Kenbi release build checks **213 frontend translation units /
673 reported function-name entries** before native compilation. Ownership,
bounds and initialization are file-wide on all units, with no findings, unsafe
vouches or disabled mandatory axes. Static positive controls remain active.
The frontend's **0 modeled memory functions / 0 verified** counters are not a
count of all operations checked by the three file-wide axes. Optional lock and
tagged-union axes are not enabled for this increment.

The generated public example separately passes direct Kenbi checks on **22
reported function-name entries**, all three axes file-wide, no findings/vouches
and zero modeled memory functions. Clang O2, ASan/UBSan and full Valgrind return
**42**. Memcheck reports **0 errors**, **0 bytes / 0 blocks** at exit,
**2 allocations / 2 frees** and **76,800 total allocated bytes**, including
runtime/library activity.
Regenerating the example with the final frontend produces byte-identical C++
to the directly checked and executed artifact.

ASan disables leak detection; Valgrind checks all leak kinds with error exit
code 99. Sanitized executables use non-PIE and DWARF4. LSan runtime controls
report ptrace incompatibility and skip without leak-free credit. No concurrency
workload or new native TSan result is introduced.

## Recorded results

The final broader batch passes **23 top-level groups in 848.556 seconds**,
including eight new namespace-data groups and the expanded 31-graph
compiler-memory corpus. Existing constant-expression, floating-point,
global-constant, local-type-alias and namespace/alias/nested-namespace scopes
are included. The local type-alias group also checks **34 accepted/rejected
compiler inputs** under memory instrumentation.

The selected module import/export and extended namespace-data library batch
passes in **233.560 seconds**. That selection covers transport, diagnostics,
execution matrices, library/freestanding composition, generics and overloads;
it does not rerun the older import/export compiler-memory groups. Capability
report checks pass in **17.281 seconds**. Source compiler, source CLI, public
CLI package and Go vet checks also pass. This is focused verification, not a
whole-repository regression.

## Progress accounting

This extends the existing partial namespace row. The selected correspondence
inventory remains **6 supported / 24 partial / 7 pending**, or **30/37 usable
low-level rows (81.1%)**, with **6/37 fully supported**. High-level rows stay
**0 supported / 18 partial**. The separate mixed source plan remains **2
supported / 46 partial / 0 pending**, with **48/48** usable goals.

Catalog version **4**, row IDs/acceptance goals and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are retained. Current scopes, evidence and remaining limits are updated. These
counts are not language completion, complete C++ syntax coverage or
API-size-weighted progress.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NamespaceData.*|NamespaceDeclarations|NamespaceCompositions|NamespaceRejections|NestedNamespaces|NestedNamespacesReference|NestedNamespaceLookup|NestedNamespaceRejections|NamespaceAliases|NamespaceAliasesReference|NamespaceAliasCompositions|NamespaceAliasRejections|ConstantExpressionsDifferential|GlobalConstantsDifferential|FloatingPointDifferential|LocalTypeAliases.*)$' \
  -count=1 -v -timeout=40m
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Namespace(Imports|Exports)|NamespaceDataLibrary)$/(Transport|Rejections|Matrix|Library|Freestanding|Generics|Overloads|O0|O2|gcc|asan|lsan|valgrind)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
```

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend paths are relative to `frontend/cpp`, checker paths to its package,
and test/example paths to the project. File inventories are not executed test
counts. The copied checker sources match revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef` and remain unmodified.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 389 | `74f135fc0a0f97c66a6178f0fe5987a155663f60e8bb58fd82ce5c4ba10cf506` |
| New data tests and public example | 7 | `52f3685da0a284337c9e4a6949584b0013951db8b54bf7aa0240be229e28612c` |
| Unmodified checker snapshot | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `a1c36c99f688c340013bb871aee41bf269c67a63d03d87fc74aed22982b058c3` |
| Ordinary frontend executable | — | `fde6a33a1984b7fc1d119767a4b59e57e3ad7760d6c661d2f3cf512d071d57a5` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**. No cross-platform execution claim is made.

## Remaining scope

Namespace-local classes/imports and namespace-alias declarations, generic type-alias declarations,
runtime/mutable global initialization, resource-bearing globals, `using`,
namespace exports and literal public native namespace/type ABI remain separate
work. Type aliases retain existing transparent source type semantics; this does
not add C++ nominal source class identities or general C++ source ingestion.

## Temporary artifact cleanup

After all checks completed, the task-specific temporary directory was removed,
including copied checker sources, caches, binaries, snapshots and raw logs.
It contained **3,301 files and 271 directories**, with **534,474,752
allocated bytes (509.71 MiB)** across unique filesystem inodes
(including directories). Logical non-directory size was **521,690,659 bytes**.
Unrelated temporary files were retained. Source tests, examples and this
verification record remain in the project.
