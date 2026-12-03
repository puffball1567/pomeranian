# Static namespace alias verification

Date: 2026-11-19.

The [namespace alias profile](../cpp-namespace-aliases.md) gives source namespaces
and visible imported subtrees module-level alternative names. It supports
forward references, transitive aliases, generic/overloaded functions, imported
types/constants and existing ownership behavior. It does not add runtime
namespace objects or publish native namespace aliases.

## Behavioral corpus

The primary matrix compares **512 input pairs × 14 complete uint64 values =
7,168 observations per mode** with handwritten Go. It composes aliases of three
nested source levels, sibling calls, forward alias chains, inherited callbacks,
captured/shadowed functions, generic specialization, bounded ordinary recursion
and automatic Box replacement. A separately exported namespace subtree supplies
an integer type, constant and function; a standard text-module alias supplies
ASCII trimming. Original source namespace scopes remain independent.

Canonical KIR survives encode/decode. The same program expressed with the
original full paths must produce byte-identical canonical KIR: aliases neither
add functions nor change the resulting calls or type/value representations.

An independent handwritten C++ implementation uses actual C++ namespace aliases
over nested namespaces, templates, lambdas and `std::unique_ptr` replacement.
It compares **1,024 evaluations × 14 complete values = 14,336 observations**
against generated C++ and Go checksum **364583030786002819**. These two matrices use Clang
O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.

Eleven composition programs cover exact overloads, a generic function value,
semicolon omission, an empty source namespace through an alias chain, alias
visibility inside nested functions, type-only imports, nested paths through an
alias, imported fixed-array constants/types, a default-exported namespace
subtree, an alias spelling that overlaps a private generated name, and the
accepted 64-alias forward chain. Each returns **42** in the five
native modes. The public CLI example also returns **42**.

The freestanding scalar fixture compares **203 signed inputs** against Go in
Clang O0/O2, ASan/UBSan and Valgrind. Existing object checks retain no undefined
symbols or writable static storage. This does not prove hardware execution,
bounded stack use or WCET.

Three source modules use independent private aliases behind exported wrappers.
Separate native library/client translation units compare **512 inputs × 2
complete values = 1,024 observations per mode** through public C++ and selected
scalar C ABI calls, under Clang O0/O2, ASan/UBSan and Valgrind. The C++ client uses
both headers; no new standalone C-language client test is claimed. Public
headers expose no private source namespace implementation identities.

## Diagnostics and compiler memory corpus

Thirty-three small source module graphs reject unknown or non-namespace targets,
self/indirect cycles, duplicate aliases, namespace/declaration/import collisions,
alias reopening, parameter/local/type-parameter shadowing, runtime namespace
values/computed access, nested/exported aliases, malformed paths/terminators,
hidden values and type-only value access. Bounds cases use a 257-byte name/path,
33 target components and 65 aliases. They request ordinary diagnostics, not
native crashes or resource exhaustion.

The compiler-memory group compares **35 graphs: 2 accepted and 33 rejected**
under the normal frontend, an ASan/UBSan-instrumented frontend and full Valgrind.
Accepted output and rejected diagnostics must remain byte-identical; invalid
programs are not generated or executed as native code.

## Static verification

A fresh unmodified Kenbi release build checks **212 frontend translation units /
670 reported function-name entries** before native compilation. Ownership,
bounds and initialization are file-wide on all units, without findings or unsafe
vouches. Static positive controls remain active. The frontend reports **0
modeled memory functions / 0 verified**; these model counters are not an
enumeration of all operations checked by the three mandatory axes. Optional
lock/tagged-union axes are not enabled for this increment.

The collector, iterative alias dependency resolver and bounded view construction
live in `namespace_aliases.cpp`; the parser binds these views before ordinary
type/constant/function resolution. KIR and backend schemas are unchanged.

File-wide generated-code checking also exposed existing text/collection helper
accesses in the imported standard module. Hex encoding now expresses the high
nibble's range directly. Base64 keeps its pre-sized single output buffer, checks
each output position before writing, and uses bounded fixed-alphabet lookups.
Invalid internal output positions return the ordinary empty failure result;
no unsafe vouch or intentional crash is introduced. Forward collection search
uses `std::find` over the same suffix. The former explicitly guarded indexed
loop triggers a [confirmed Kenbi false positive](kenbi-forward-search.md).
These are general backend changes, not test-output rewriting.

The complete generated alias/standard-module program subsequently passes direct
Kenbi checks on **118 function-name entries**, with all three axes file-wide,
**7 modeled memory functions / 7 verified**, no findings and no unsafe vouches.

## Execution results

All **35 compiler module graphs** pass ASan/UBSan and full Valgrind with
byte-identical ordinary output/diagnostics. The group takes **340.44s**, including
construction of the instrumented frontend. The eleven composition programs,
CLI example, freestanding matrix and separate library/client matrix also pass
their stated native modes.

The first native batch's primary/reference groups stopped at the generated-code
Kenbi gate because of the existing helper accesses described above. No success
is assigned to that whole batch. The repaired backend passes the repeated
primary matrix and independent reference in all five active modes. The final
backend batch passes in **317.426s**, including another fresh complete frontend
Kenbi gate. It also passes forward/reverse dynamic collection differential,
module and separate-client tests, and selected Hex/Base64 Matrix, Effects,
Library and Example subgroups. Their frontend CompilerMemory/Inputs subgroups
are not rerun by this backend selection.

Base64 covers **83,163 rows × 16 full fields** on both method and standard-module
surfaces, including all 65,536 two-byte payloads and all 4,096 two-sextet tails
in both alphabets. Hex covers **65,967 rows × 11 full fields**, including all
65,536 two-byte decoder inputs. Dynamic collections cover **1,024 input rows ×
12 element types**, preserving complete arrays, scalar results and owner traces.
These
runtime comparisons include ASan/UBSan and full Valgrind, not only static checks.

Nine existing namespace/function-overload groups pass: the namespace and nested
namespace main/reference/composition/rejection scopes and ordinary function
overload differential execution. Selected import/export transport, diagnostics,
matrix, generic/overload, library and freestanding regressions pass in
**247.990s**. That module regression selection excludes its `CompilerMemory`
subgroups; this increment's 35-graph compiler-memory group supplies the new
instrumented compiler evidence. A whole-repository pass is not claimed.

Capability-report, source compiler, source CLI and public CLI Go package checks
pass, as do focused KIR hex/Base64/dynamic collection contracts and relevant Go
vet checks. LSan runtime controls report ptrace incompatibility, so those groups
skip without leak-free credit. ASan/UBSan and Valgrind remain active.

The public example separately passes direct Kenbi checks on **21 reported
function-name entries**, with all three axes file-wide, no findings, no vouches
and zero modeled memory functions. Clang O2, ASan/UBSan and full Valgrind return
**42**. Memcheck reports **0 errors**, **0 bytes / 0 blocks** at exit,
**2 allocations / 2 frees**, and **76,800 total allocated bytes**, including
runtime/library activity. Sanitized executables use non-PIE and DWARF4.

## Progress accounting

The selected low-level inventory stays **6 supported / 24 partial / 7 pending**,
or **30/37 usable rows (81.1%)**, with **6/37 fully supported**. This increment
extends the namespace row; it does not add or close a row. High-level rows remain
**0 supported / 18 partial**. The separate mixed source plan remains **2
supported / 46 partial / 0 pending**, with **48/48** usable goals.

Catalog version **4**, its row IDs/acceptance goals, and the goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are unchanged. These inventories are not overall completion, C++ grammar
coverage or API-size-weighted progress.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NamespaceAlias.*|NestedNamespaces|NestedNamespacesReference|NestedNamespaceLookup|NestedNamespaceRejections|NamespaceDeclarations|NamespaceCompositions|NamespaceReference|NamespaceRejections|FunctionOverloadsDifferential)$' \
  -count=1 -v -timeout=40m
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNamespace(Imports|Exports)$/(Transport|Rejections|Matrix|Library|Freestanding|Generics|Overloads)$' \
  -count=1 -v -timeout=40m
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NamespaceAliases|NamespaceAliasesReference|TextHex|TextBase64|DynamicCollectionsDifferential|DynamicCollectionsModules|DynamicCollectionsLibrary)$/(Matrix|Effects|Library|Example|O0|O2|gcc|asan|lsan|valgrind)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./kir -run '^Test(TextHex|TextBase64|DynamicCollection|DynamicArray)' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
```

ASan disables leak detection; Valgrind independently checks all leak kinds with
error exit code 99. A working independent runtime control is required before
assigning LSan leak-free credit. This increment introduces no concurrent
workload or new native TSan result. A whole-repository regression is not claimed.

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend paths are relative to `frontend/cpp`, checker paths to its package,
and test/example paths to the project. File inventories are not executed-test
counts. Copied checker sources remain unmodified.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 387 | `8a10e67203c3b15c08ac7e879e16f9f57ccf5c3cda9932209b5a5efe7bdd3c23` |
| Alias tests and public example | 7 | `73784c225febc09447be5e51398de0938cd38c295e54a49d6274e725429594e0` |
| Changed backend emission sources | 3 | `d3bb710bc21163a6ec9b79cbcc0df3d71da89987800538cb0bd4ac01a1495464` |
| Unmodified checker snapshot | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `623254c93870aa9ded97d019e3100a3edbe7d98b4e9bc091405cc50537e1e29c` |
| Ordinary frontend executable | — | `50ff03d7dc68e592104d0861a8dee728d47eae3dd691aefd787eb0d99d9f777d` |

The checker snapshot matches revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef`. Backend inventory paths are relative
to the project and cover `kir/text_hex.go`, `kir/text_base64_cpp.go` and
`kir/dynamic_collections.go`. Tools: Linux x86_64, Nim **2.2.10**, Clang
**14.0.0**, GCC **11.4.0**, Go **1.26.10**, Valgrind **3.18.1**. No
cross-platform execution claim is made.

## Remaining scope

Aliases inside namespaces/functions, alias exports/reopening/local declarations,
`using`, namespace-local types/constants/classes/imports and a literal native
namespace alias ABI remain separate work. Import visibility and existing
namespace binding limits are preserved. General C++ source ingestion and
TypeScript import-equals/runtime namespace compatibility are not implied.

## Temporary artifacts

After the final audit, the task-owned temporary tree was removed: **4,436
files, 559 directories, 895,537,152 allocated bytes** (854.1 MiB).
Allocated usage counts each `(device, inode)` once and includes directory
blocks; logical file bytes were **879,408,780**. This removes copied checker
sources, Go/Nim caches, ordinary/instrumented compiler builds, generated probes,
binaries and raw logs. Only this task's temporary artifacts were deleted.
Tests, examples, source fingerprints and verification results remain in the
repository.
