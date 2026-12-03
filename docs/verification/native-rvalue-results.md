# Native rvalue-reference result verification

Date: 2026-11-20.

## Scope

[Explicit native result projections](../cpp-native-reference-results.md) extend
named instance imports with four result modes: mutable/const scalar or enum
rvalue-reference copies and mutable/const receiver-class rvalue-reference
discard. The adapter retains the exact native result type and returns an ordinary
source value or void. Receiver ref qualification independently determines
borrowing or consumption. There is no source reference escape, second owner,
implicit class move/clone, lifetime extension or projection allocation.

The primary differential workload compares **512 input pairs × 29 complete
values** with handwritten Go and native C++. Each input exercises mutable and
const rvalue results for **11 scalar types and one nominal enum**, independent
snapshots from lvalue receivers, four receiver-reference discard combinations,
and actual heap-backed owner destruction. Float/double outputs are compared by
bit representation; integer boundary and randomized inputs are retained.
Expected live/created/released counters are **0 / 27 / 27** after each workload.
Native reference helper boundaries use explicit `@moves` contracts.

The standard-library workload binds actual `std::optional<int64_t>` and
`std::optional<uint64_t>` mutable/const rvalue `operator*` signatures. It compares
**512 input pairs × 4 complete values** against Go and direct C++, without a
custom forwarding implementation. Every optional is engaged before dereference;
this is a reviewed external precondition, not inferred state safety.

The [public CLI example](../../examples/native-reference-results/rvalue.kirsrc)
returns **42**. Separate C++ library/client compilation and selected C ABI
exports compare **512 inputs × 2 complete values** with Go. Native owner and
reference representations remain private to generated implementation code.

Eight invalid source cases reject readonly mutation, use after consuming calls,
escaping native callable values and using discarded results as values. Eleven
declaration cases reject wrong reference kind, constness, class identity,
volatile referents and omitted projections. Invalid native applications and
intentional native crashes are not executed.

KIR round trips cover **8 result modes × 2 receiver constness forms × 3 receiver
ref qualifiers = 48 signature/transport combinations**. Discovery retains alias
scope, including a class member alias for `const uint64_t&&`, preserves explicit
overload selection and remains deterministic. The KIR wire schema and the C++
frontend implementation are unchanged.

## Static checking

A fresh release build of unmodified committed Kenbi
**958123ebd1fb00a36d8069c25250a3ba2eb01f57** is selected explicitly. Static
positive controls run before native compilation. All **218 frontend translation
units / 692 reported function-name entries** have ownership, bounds and
initialisation in file mode, without findings or unsafe vouches. Frontend
modeled-memory counters remain **0**; these counters do not count all operations
examined by file-wide checks.

A subsequent committed guidance update,
**27302672ae9048856e64bd6052a6d3ef107825ec**, changes the agent integration
documents only. All **22** committed checker implementation files match the
built snapshot byte-for-byte. The CLI procedure remains in use; no Kenbi MCP
server is connected. No checker capability was disabled to obtain clean results.

The expanded native header separately reports **49 function-name entries** and
**59 modeled / 59 green / 59 verified / 59 adopted / 0 red**, with ownership,
bounds and initialisation file-wide and no findings/vouches. Overloads explain
the distinct name-entry and modeled-function counts. Each generated program and
native reference driver passes its configured checker before compilation.
Trusted external declarations still require reviewed lifetime and precondition
contracts.

## Public example memory evidence

The public generated C++ example reports **37 function-name entries** and
**6 modeled / 6 green / 6 verified / 6 adopted / 0 red**, with the three
mandatory axes in file mode and no findings/vouches. Clang O0/O2 and
ASan/UBSan O0/O2 each return **42**. Full Valgrind O0 reports **0 errors**,
**0 bytes / 0 blocks at exit**, **3 allocations / 3 frees / 76,856 allocated
bytes**. O2 reports **0 errors**, **0 bytes / 0 blocks at exit**, **2
allocations / 2 frees / 76,800 allocated bytes**. O0 retains the real 56-byte
payload allocation that O2 elides. Totals include runtime/I/O activity and are
not per-object costs or a performance benchmark.

Binaries use non-PIE/DWARF4. ASan leak detection is disabled; Valgrind checks
all leak kinds with error exit 99. Generated programs are checked before
compilation. No frontend C++ implementation file changed, so these runs
instrument generated programs rather than claiming a new instrumented
frontend build.

## Native execution matrix

The final primary and standard-library matrices complete Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2.
The primary differential run compares **14,848 complete values per completed
mode** and passes in **23.03 seconds** after the static frontend gate; the
complete focused invocation takes **172.018 seconds**. LSan positive controls
report ptrace incompatibility and skip, without leak-free credit. Separate
library/client checks complete their Clang O0/O2, ASan/UBSan and full Valgrind
modes. The selected source preconditions are preserved in every run.

An initial native batch rejects a test-driver enum-name qualification error at
the pre-compilation gate. The corrected driver uses the fully qualified native
enum, and the affected differential group is rerun against the unchanged,
verified frontend. No invalid native executable is compiled or run for that
failed attempt.

The native batch plus the corrected differential invocation verify **30 distinct
top-level groups: 6 new rvalue-result groups and 24 existing reference-result,
scalar-conversion, native-operator and receiver groups**. The initial batch
passes 29 groups in **767.117 seconds** and fails only the driver qualification
case described above. The corrected affected group passes its complete matrix;
no native failure remains unresolved. These are focused checks, not a full
repository regression.

## Go and report checks

KIR native/foreign/reference-copy regression passes **66 top-level groups**.
The full native import/discovery package, source compiler, source CLI, public
CLI, binding CLI and capability-report checks pass. The generated report files
are refreshed before their consistency checks.

Full Go vet reports the same two existing oversized-shift reference warnings
and one parallel-loop self-assignment warning. Remaining analyzers pass with
`shift`/`assign` disabled. This is not an unqualified full-vet pass; all three
mandatory Kenbi axes remain enabled.

## Progress and boundaries

Catalog **4** retains its row IDs and acceptance goals. Low-level correspondence
remains **6 supported / 24 partial / 7 pending**, **30/37 usable (81.1%)**.
High-level correspondence remains **0 supported / 18 partial**. The original
source plan remains **2 supported / 46 partial / 0 pending**, **48/48 usable**.
These are selected inventories, not whole-language or whole-C++ completion.

This expands existing partial native class/import/operator/value-boundary
support. General source reference variables, arbitrary owning rvalue copies,
pointer/view projections, native-state precondition inference and exception
translation remain separate work. No freestanding, concurrency, WCET or
performance guarantee is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeRvalueResult.*$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./internal/bindingcli ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their package/source
directories; selected test/example paths are relative to the project. This is
scoped evidence, not a whole-repository attestation. The 12-file test/example
inventory includes the expanded shared native header and both KIR/discovery
contract tests.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 306 | `5a510948ed87d4764f1728cd9cccdaf3633076cfffde4a0c7800a09c1fdbf723` |
| Native import/discovery Go implementation | 22 | `d170a4a3b56eb0eaa1b6bd1f44f91fbaa1b0d2f76c67afa94b5f575e9bd5a87d` |
| New/updated tests and public examples | 12 | `2ab7e2610dece434a0d72c51be72fe51b6ac6274e307d8532b99cfe1481e9a7d` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `d9ae6f5b17c4df085b97c8a8aac0e2c739095e9bf48d55718263c7a6c76d504f` |

The ordinary frontend snapshot matches all 397 current source/header hashes.
The checker snapshot matches all 22 implementation files of both recorded
commits. No sibling working-tree implementation is used for the checker build.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, build caches, generated
catalogs/C++, snapshots, native binaries and raw logs. It contained **3,642
files / 270 directories**, occupying **375,754,752 allocated bytes
(358.35 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **361,725,742 bytes**. Unrelated
temporary files were retained; tests, public examples and this record remain
in the project.
