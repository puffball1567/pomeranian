# Native free/static reference-result verification

Date: 2026-11-20.

## Scope

[Explicit reference-result projections](../cpp-native-reference-results.md)
now apply to owner-argument C++ free functions and static methods. Four copy
modes retain exact mutable/const lvalue or rvalue native result types while
returning ordinary scalar/enum values. Native owner arguments keep their
readonly-borrow, mutable-borrow or consuming modes. No source reference,
second owner, class clone or projection allocation is introduced.

The primary matrix compares **512 input pairs × 59 complete values** against
handwritten Go and native C++. It covers all **11 scalar types plus a nominal
enum**, each through all four result reference categories. Floats/doubles use
bit comparisons. Additional values exercise independent copies after mutation,
overloaded selection from two borrowed owners, duplicate readonly aliases,
selection from two consuming arguments, actual static methods, static result
aliases and independently live storage returned after a by-value callee ends.
The final live/created/released counters are **0 / 30 / 30** per input. Payloads
use actual heap allocation and automatic native destruction.

The standard-library matrix calls actual `std::get<I>` specializations over
`std::tuple<int64_t, uint64_t>`. It compares **512 input pairs × 8 complete
values** against Go and direct C++, preserving all four reference categories.
There is no custom C++ forwarding function implementing those standard calls.
The [public CLI example](../../examples/native-free-reference-results/main.kirsrc)
returns **42**. Separate C++ library/client compilation and selected scalar C
ABI exports compare **512 inputs × 2 complete values** with Go. Native owners
and references stay private to implementation code.

Nine invalid source cases reject readonly mutation, reuse after consumption,
consuming aliases and escaping native callable values. Fourteen declaration
selections reject mismatched result category/constness, discarded free-function
results, omitted projections, missing native owner arguments, ambiguous
overloads, constructors and inaccessible/deleted/throwing static methods.
Invalid native applications and intentional native crashes are not executed.

## Static contracts and checking

KIR tests cover **4 copy modes × 5 owner argument modes = 20 signature/transport
combinations**. These are contract/transport cases, not 20 distinct native-body
implementations. Invalid lifetime, operation, C linkage, ownerless signature,
result type and nonescape/exception contracts reject. Synthetic inventories
cover **4 copy modes × free/static forms = 8 discovery combinations**, retaining
borrowing and requiring explicit projection selection.

A fresh release build of unmodified committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** is selected explicitly. Positive
controls reject before native compilation. All **218 frontend translation
units / 692 reported function-name entries** have ownership, bounds and
initialisation in file mode, with no findings or unsafe vouches. Frontend
modeled-memory counters remain **0**; they do not count all operations examined
by file-wide checks.

The native header separately reports **66 function-name entries**, **63
modeled / 63 green / 63 verified / 63 adopted / 0 red**, with all three
mandatory axes in file mode and no findings/vouches. Each generated native
program and handwritten C++ driver passes its configured checker before
compilation. The C++ frontend implementation and KIR wire schema are unchanged.

The `until-copy` promise requires an actually live referent after the external
callee returns. A reference into a destroyed by-value parameter cannot be
repaired by copying in the adapter. The executed by-value case deliberately
returns independently live scalar storage, with no retention of the native
owner. External declaration contracts remain reviewed lifetime promises, not a
proof of arbitrary third-party bodies or preconditions.

The handwritten reference driver declares the actual borrowing behavior of
`std::as_const` with `@contract as_const { borrows: $1 }`. The name selects the
standard-library declaration present in this driver; it is not an unsafe vouch.
A standalone driver check reports **28 modeled / 28 green / 0 verified / 28
adopted / 0 red**, with all three mandatory axes file-wide and no findings or
unsafe vouches. Its calls across header declarations remain conditional in
that report; the native header is checked separately as described above.
These counters are not replaced by a whole-library or cross-TU proof claim.

## Public example memory evidence

The public generated example reports **37 function-name entries**, **6 modeled /
6 green / 6 verified / 6 adopted / 0 red**, with ownership, bounds and
initialisation in file mode and no findings/vouches. Clang O0/O2 and
ASan/UBSan O0/O2 each return **42**. Full Valgrind O0 reports **0 errors**,
**0 bytes / 0 blocks at exit**, **3 allocations / 3 frees / 76,856 allocated
bytes**. O2 reports **0 errors**, **0 bytes / 0 blocks**, **2 allocations / 2
frees / 76,800 allocated bytes**. O0 retains the real 56-byte payload allocation
that O2 elides. Totals include runtime/I/O activity and are not per-object costs
or a performance benchmark.

Binaries are non-PIE/DWARF4. ASan leak detection is disabled. Valgrind checks
all leak kinds with error exit 99. These checks instrument generated programs;
they do not claim a new instrumented frontend build when its C++ sources are
unchanged.

## Native execution matrix

The final primary and standard-library matrices complete Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2 without
findings. LSan positive controls report ptrace incompatibility and skip without
leak-free credit. Separate library/client checks complete their Clang O0/O2,
ASan/UBSan and full Valgrind modes. The primary matrix takes **19.37 seconds**
and the standard-library matrix **9.33 seconds** after their static frontend
gate; the focused two-group invocation takes **151.786 seconds**.

The combined focused runs verify **27 distinct top-level groups: 6 new
free/static reference-result groups and 21 existing reference-result,
rvalue-result, free-operator and consuming-argument groups**. The initial batch
passes 25 groups in **744.321 seconds** and stops two groups before compilation:
the handwritten reference driver's `std::as_const` call lacks its borrow contract,
and the selected `std::pair` construction fails the required nonthrowing trait
on the tested library. Adding the true borrow contract and using a nonthrowing
`std::tuple` construction resolves those cases. The two affected groups pass on
rerun; the production exception/lifetime rules and mandatory checker axes are
unchanged. No invalid native executable is compiled or run for either stopped
case. These are focused checks, not a full repository regression.

## Go and report checks

KIR native/foreign/reference-copy regression passes **68 top-level groups** in
**22.887 seconds**. The full native import/discovery package passes in
**48.819 seconds**. Source compiler, source CLI, binding CLI and public CLI
checks pass. Capability-report checks pass initially in **23.126 seconds** and, after the
standard-library scope update, in **18.089 seconds** with both report files
regenerated. Source bridge paths remain separate from backend
implementation paths; no backend-only path receives frontend implementation
credit.

Full Go vet reports the same two existing oversized-shift reference warnings
and one parallel-loop self-assignment warning. Remaining analyzers pass with
`shift`/`assign` disabled. This is not an unqualified full-vet pass; no mandatory
Kenbi axis is disabled.

## Progress and boundaries

Catalog **4** retains its row IDs and acceptance goals. Low-level correspondence
remains **6 supported / 24 partial / 7 pending**, **30/37 usable (81.1%)**.
High-level correspondence remains **0 supported / 18 partial**. The original
source plan remains **2 supported / 46 partial / 0 pending**, **48/48 usable**.
These are selected inventories, not whole-language or whole-C++ completion.

This extends partial native function/class/operator/value-boundary scopes.
General source reference variables, owning or pointer/view projections,
reference escape, general template discovery and exception translation remain
separate work. No freestanding, concurrency, WCET or performance guarantee is
added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeFreeReferenceResult.*$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./internal/bindingcli ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their package/source
directories; selected test/example paths are relative to the project. These
are scoped inventories, not a whole-repository attestation. The 13-file
test/example inventory includes the independent Go/native C++ matrix, public
header/source/plan and both KIR/discovery contract tests.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 306 | `b73d16092778a1a1a3a91142e9569751a8b5ec4c32fe42a1277c42514c6d2b76` |
| Native import/discovery Go implementation | 22 | `037b0c9f808daea4b93eb0264a348138b0620e3b9f249d97c644cc303cc7d3b6` |
| New tests and public example | 13 | `4d5f704c829295b3b4e8c556b634df31918318d296813a95ef379421835e8113` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `562f3b030ba97307ebccd83b79882e20358ea0f14d8f8697ec5cce22a0d16d65` |

The ordinary frontend snapshot matches all 397 current source/header hashes.
All 22 checker implementation files match the recorded commit byte-for-byte.
No sibling working-tree implementation is used for the checker build.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, caches, generated catalogs/C++,
snapshots, binaries and raw logs. It contained **3,676 files / 271
directories**, occupying **393,064,448 allocated bytes (374.86
MiB)** across unique filesystem inodes, including directories. Logical
non-directory size was **378,920,915 bytes**. Unrelated temporary files were
retained; tests, public examples and this record remain in the project.
