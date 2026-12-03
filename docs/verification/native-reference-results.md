# Native method reference-result verification

Date: 2026-11-20.

The [reference-result projection contract](../cpp-native-reference-results.md)
copies native scalar/enum lvalue references inside an adapter, or discards
mutable/const receiver-class lvalue references under a void source signature.
Explicit lifetime promises and exact member-pointer types remain mandatory.
No native alias, additional owner or lifetime extension reaches source code.

## Behavioral workloads

The primary matrix compares **512 input pairs × 19 complete values = 9,728
observations per native mode** with handwritten Go and a handwritten C++ program
using direct native methods. It covers bool, all eight fixed-width integers,
complete 32/64-bit floating representations and a nominal native enum. Mutable
reference copies retain independent values after both local and native mutation.
Const/mutable rvalue receiver reads copy before destruction; discarded fluent
results cannot be used as source values. Five logical native resources are
created/released per evaluation, with no live owners after the work scope.
Physical allocations may be elided in optimized builds.

The C++ oracle uses explicit by-value consuming helpers, copying their reference
results before argument destruction. Reviewed `@moves` contracts express those
helper boundaries; no unsafe vouch bypasses analysis. Readonly/mutable source
helpers retain borrow inference. Catalog discovery through a public class alias
is repeated byte-for-byte, and canonical KIR encode/decode retains result modes,
lifetimes and inferred ownership.

A standard-library matrix compares **512 pairs × 4 complete values** against
Go. It copies engaged `std::optional<int64_t>` const/mutable references before
reset and uses those snapshots afterward. Actual `std::bitset<64>` shift/flip
methods return receiver references, which are discarded while mutations remain
visible through `count`. Large shift counts retain standard bitset behavior.
No custom C++ header or forwarding function implements these standard calls.
This validates the chosen valid calls, not arbitrary optional engagement or
library preconditions.

The [public CLI example](../../examples/native-reference-results/main.kirsrc)
returns **42** after a fluent update, borrowed read and consuming reference
copy. Separate scalar C++ and selected C ABI wrappers compare **512 inputs ×
2 complete values** with Go from a separately compiled C++ client. Native
owners/references remain private to implementation code.

Eight invalid source cases reject readonly mutation, use after each consuming
selection, escaping native callable values and treating discarded results as
values. Eight declaration selections reject missing, throwing, deleted, private,
by-value, wrong-constness and owning results or an omitted projection. Invalid
applications and intentional native crashes are not executed.

## Contract and static evidence

KIR tests exercise **4 modes × 2 receiver constness forms × 3 ref qualifiers =
24 signature/transport combinations**. Invalid mode/lifetime/operation/result
contracts reject. Ordinary free-function reference-copy contracts remain on
their existing path. Synthetic Clang inventories cover scalar copies and
mutable/const receiver-reference discard, with no inferred projection by default.

A fresh unmodified release build of committed Kenbi
**958123ebd1fb00a36d8069c25250a3ba2eb01f57** rejects static positive controls
before native compilation. All **218 frontend translation units / 692 reported
function-name entries** have ownership, bounds and initialization in file mode,
without findings or unsafe vouches. Frontend modeled-memory counters remain
**0**; they do not count all operations examined by file-wide checks. The C++
frontend implementation and KIR wire schema are unchanged.

The new native header separately reports **31 function-name entries** and
**27 modeled / 27 green / 27 verified / 27 adopted / 0 red**, with all three
mandatory axes in file mode and no findings/vouches. Fixtures and generated
programs pass their configured checker before compilation. Trusted external
contracts are not a whole-library implementation or precondition proof.

The public generated example separately reports **37 function-name entries**
and **6 modeled / 6 green / 6 verified / 6 adopted / 0 red**, all mandatory axes
file-wide and without findings/vouches. Clang O0/O2 and ASan/UBSan O0/O2 return
**42**. Full Valgrind O0 reports **0 errors**, **0 bytes / 0 blocks at exit**,
**3 allocations / 3 frees / 76,856 allocated bytes**. O2 reports **0 errors**,
**0 bytes / 0 blocks**, **2 allocations / 2 frees / 76,800 allocated bytes**.
The O0 run retains a real payload allocation that O2 elides. Totals include
runtime/I/O activity and are not per-object costs or a performance benchmark.

## Memory modes and execution

Primary, standard-library and CLI matrices run Clang O0/UBSan, Clang O2/UBSan,
GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2. Separate library/client
checks use Clang O0/O2, ASan/UBSan and full Valgrind. Binaries are non-PIE/DWARF4;
ASan leak detection is disabled. Valgrind checks all leak kinds with error exit
99. LSan controls reporting ptrace incompatibility skip without leak-free
credit. Test-only O0 memory modes force optimization flags after ordinary
defaults without changing existing mode behavior.

The focused native batch passes **24 top-level groups in 495.407 seconds**:
**6 new reference-result groups and 18 existing native operator, receiver and
scalar-conversion groups**. All new source/native C++/Go comparisons, standard
calls, CLI and separate-library cases pass their completed memory modes without
sanitizer or Valgrind findings. LSan remains a controlled environment skip.

KIR native/foreign/reference-copy regression passes **66 top-level groups in
18.023 seconds**. The full import/discovery package passes in **45.487
seconds**. Source compiler, source CLI and public CLI checks pass with caching
disabled; capability-report checks take **20.778 seconds**. Source coverage
records actual discovery bridge files separately from backend implementation
paths, preserving catalog totals and acceptance goals.

Full Go vet reports the same two existing oversized-shift reference warnings
and one parallel-loop self-assignment warning. Remaining analyzers pass with
`shift`/`assign` disabled. This is not an unqualified full-vet pass; no Kenbi
ownership, bounds or initialization axis is disabled. Verification is focused,
not a full repository regression.

## Progress and boundaries

Catalog 4 keeps its row IDs and acceptance goals. Low-level correspondence
remains **6 supported / 24 partial / 7 pending**, **30/37 usable (81.1%)**;
high-level correspondence remains **0 supported / 18 partial**. The original
source plan remains **2 supported / 46 partial / 0 pending**, **48/48 usable**.
These are separate selected inventories, not whole-language completion. This
extends native class/operator/import/value-boundary scopes; it does not promote
the general native-reference row to supported or usable.

Escaping native references, reference-valued source APIs, rvalue-reference
results, pointer/view/owning copies, general native state/precondition proofs
and exception translation remain separate work. No freestanding, concurrency,
WCET or performance claim is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeReferenceResult.*$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, binding and checker paths are relative to their source/package
directories; test/example paths are relative to the project. These are scoped
inventories, not a whole-repository attestation. The test inventory includes the
shared native-mode harness that adds explicit O0 memory runs.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 306 | `a75d03a86eee59275560c03b532cc95a098b130e7433522ed52976c1ef1ccc79` |
| Native import/discovery Go implementation | 22 | `21120e3627851bd5885d109f7cfcc0c55580ef53e29bc068b8cd741b2983c4ef` |
| New/updated tests and public example | 12 | `8210b71829e249e773b232c4a768836058edd83b69186c586033ff9bd36cc715` |
| Committed checker sources | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `2966528552f862dd4eb71f27e457fc01b63919067136fda8d323090c40a2066a` |

The checker snapshot matches all 22 files of its recorded commit byte-for-byte.
The ordinary frontend snapshot matches all 397 source/header digests after
verification. No sibling working-tree code is used for the checker build.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, caches, snapshots, binaries,
generated catalogs/C++ and raw logs. It contained **3,618 files / 270
directories**, occupying **336,449,536 allocated bytes (320.86 MiB)** across
unique filesystem inodes, including directories. Logical non-directory size
was **322,510,628 bytes**. Unrelated temporary files were retained; tests,
public examples and this record remain in the project.
