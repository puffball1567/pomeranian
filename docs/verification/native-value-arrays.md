# Native fixed-array value verification

Date: 2026-11-20.

## Scope

[Native fixed-array values](../cpp-native-value-arrays.md) connect
`std::array<T, N>` inputs/results to independent source arrays. The profile
admits bool, fixed-width integers, float, double and nominal native enum leaves,
up to eight dimensions and 4096 shape slots. Empty dimensions count as one
slot for the budget, so they cannot conceal enormous inner template types.
Strings, owners, records, dynamic containers and reference/pointer leaves remain
outside this profile, including within empty arrays.

The primary differential matrix compares **512 input pairs × 208 complete
values** with handwritten Go and native C++. All **11 scalar types plus a
nominal enum** are copied as three-element arrays through five result forms:
by value, const/mutable lvalue references and const/mutable rvalue references.
Floating arrays use bit comparisons. Other values exercise constructor array
inputs, caller snapshot independence, native mutation after copied results,
ordinary free array functions, owner-argument free/static calls, nested and
empty arrays, and consuming result copies. Actual heap-backed owners finish
with **0 live / 27 created / 27 released** per input.

The standard-library matrix calls actual engaged
`std::optional<std::array<int64_t, 3>>` methods. It copies all four reference
categories before reset or owner release and compares **512 input pairs × 12
complete values** with Go and direct C++. No forwarding implementation supplies
those standard methods. Engagement is a reviewed external precondition, not
inferred typestate safety.

The [public CLI example](../../examples/native-value-arrays/main.kirsrc) returns
**42** after modifying and consuming a native owner while retaining a copied
array. Separate C++ library/client compilation and selected scalar C ABI
exports compare **512 inputs × 2 complete values**. Native owners and references
stay private to generated implementation code.

Eight invalid source cases reject readonly mutation, reuse after consuming
calls, incompatible array lengths/elements and erasing enum-array identity.
Seven declaration selections reject incompatible reference kind/constness,
by-value/reference mismatches, omitted projections and receiver-class discard
for array results. Invalid native applications and intentional native crashes
are not executed.

## Type and discovery contracts

KIR tests cover four array shapes through **five result forms = 20 transport
combinations**, and three array shapes through **value/const-reference input =
6 signature combinations**. Shapes include empty, floating, enum and nested
arrays. Snapshot validation rejects rank nine, excessive extents/shape products,
empty arrays hiding huge inner types, owning leaves, noncanonical bounds and a
10,000-dimension spelling through iterative parsing. These are metadata cases;
no corresponding oversized native object is allocated or executed.

Declaration tests preserve alias declaration scope, nested/empty shape and
canonical extents, and distinguish actual volatile qualifiers from identifiers.
The native enum is deliberately named `volatile_mode`; it remains a nominal
enum rather than being mistaken for a qualifier. Actual volatile leaves still
reject. C arrays, spans and arbitrary templates receive no implicit layout
conversion. The shared source-array and C++ owner mechanisms are reused; no new
KIR wire field or runtime memory manager is introduced.

## Static checking

A fresh release build of unmodified committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** is explicitly selected. Positive
controls reject before native compilation. All **218 frontend translation
units / 692 reported function-name entries** have ownership, bounds and
initialisation in file mode, with no findings or unsafe vouches. Frontend
modeled-memory counters remain **0**; they do not count all operations examined
by file-wide checks.

The native header separately reports **77 function-name entries**, **73 modeled /
73 green / 73 verified / 73 adopted / 0 red**, with all three mandatory axes in
file mode and no findings/vouches. The handwritten native reference uses true
`@moves` owner contracts and the `as_const` borrowing contract. Generated
programs and reference drivers pass their configured checker before native
compilation. External nonescape/lifetime promises remain reviewed contracts,
not a whole-library implementation or precondition proof.

## Public example memory evidence

The generated public example reports **39 function-name entries**, **6 modeled /
6 green / 6 verified / 6 adopted / 0 red**, with the three mandatory axes
file-wide and no findings/vouches. Clang O0/O2 and ASan/UBSan O0/O2 each return
**42**. Full Valgrind O0 and O2 each report **0 errors**, **0 bytes / 0 blocks
at exit**, **3 allocations / 3 frees / 76,984 allocated bytes**. Both preserve
the real **184-byte payload allocation**. Totals include runtime/I/O activity
and are not per-object costs or a performance benchmark.

The public C++ emission is byte-identical before and after the empty-shape
budget hardening for its supported shapes. Memory modes use non-PIE/DWARF4;
ASan leak detection is disabled. Valgrind checks all leak kinds with error exit
99. These runs instrument generated programs rather than claiming a new
instrumented frontend build when all frontend C++ implementation files are
unchanged.

## Native execution matrix

The final primary and standard-library matrices complete Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2 without
findings. LSan positive controls report ptrace incompatibility and skip without
leak-free credit. Separate library/client checks complete their Clang O0/O2,
ASan/UBSan and full Valgrind modes. The primary comparison takes **24.96
seconds**, the standard-library comparison **9.11s**, after their static
frontend gate; the final two-group invocation takes **140.955 seconds**.

Focused runs verify **25 distinct top-level groups: 6 new native-array groups
and 19 existing reference-result/rvalue-result/free-reference/consuming-signature
groups**. The initial batch passes 23 groups in **547.669 seconds**; the two
workload fixtures stop in source parsing before native compilation because an
import name collides with a reserved type and one aggregate expression exceeds
the existing 128-node expression limit. Renaming the fixture binding and
splitting values into named fixed arrays resolves those cases. Parser limits
are unchanged. The final workload rerun passes; no invalid native application
is compiled or executed for the stopped attempts.

The four other new groups pass again after empty-shape budget hardening. KIR
native/foreign/reference-copy regression on the final implementation passes
**71 top-level groups in 19.295 seconds**. Focused bounds/discovery tests also
pass after hardening. This is focused verification, not a full repository
regression.

## Go and report checks

The full native import/discovery package passes in **50.402 seconds**. Source
compiler, source CLI, binding CLI and public CLI checks pass. Both generated
reports are refreshed, and capability-report checks pass in **25.712 seconds**.
Only the actual declaration bridge receives frontend implementation credit;
KIR backend policy paths remain backend implementation records.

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

This expands partial array/native/value-boundary scopes. General source
references, owning/class/pointer/view arrays, general template discovery and
exception translation remain separate work. No freestanding, concurrency,
WCET or total-program stack guarantee is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeValueArray.*$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their package/source
directories; selected test/example paths are relative to the project. These
are scoped inventories, not a whole-repository attestation. The 14-file
test/example inventory includes the shared negative-policy update, source/Go/
C++ matrices, public header/source/plan and KIR/discovery contracts.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 307 | `9345acb362a437d3bbd474654adffc70e6992d23bc986503fab64b6291a17d29` |
| Native import/discovery Go implementation | 23 | `ff9ec3890ab560149fa816181c74a5c159db4ddd8b210b480696a1a875206e42` |
| New/updated tests and public example | 14 | `b80a26437698d61e9f90c1e8925bda7d5198f33f3c52827e1995a56141a6ee0a` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `f056b48a70715f15d3c2019e88af3df1c46801bd31d0769009c8931e8e50e200` |

The ordinary frontend snapshot matches all 397 current source/header hashes.
The checker snapshot matches its committed implementation byte-for-byte; no
sibling working-tree implementation is used for that build.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, build caches, snapshots,
generated catalogs/C++, binaries and raw logs. It contained **3,720 files /
271 directories**, occupying **539,283,456 allocated bytes
(514.30 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **524,935,818 bytes**. Unrelated
temporary files were retained; tests, public examples and this record remain
in the project.
