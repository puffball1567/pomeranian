# Native string value verification

Date: 2026-11-20.

## Scope

[Native string and view adapters](../cpp-native-strings.md) connect owning source
byte strings to C++ constructor/member/free/static APIs. Inputs use explicit
string-value, string-const-ref or string-view modes. Results use a string value,
four reference-copy categories or an explicit until-copy string view. References
copy through a const string reference even when the native result is `T&&`;
a borrowed owner's contents are not silently moved out. Default empty views
produce empty strings without reading a possibly null data pointer.

The primary matrix compares **512 string input pairs × 21 complete values**
with handwritten Go and native C++: **17 complete byte strings, one boolean
result and three resource counters**. Inputs cover empty strings, embedded NUL,
invalid UTF-8, UTF-8 text, 15/16/31/32-byte boundaries, randomized bytes and a
1026-byte payload. Every output string is compared in full through hexadecimal
encoding. Checks include original contents after mutable/const rvalue-reference
copies, owner mutation after snapshots, views after mutation/release, consuming
receivers/arguments, constructor/view inputs and free/static calls. Owners finish
with **0 live / 6 created / 6 released** per input.

The standard-library matrix calls actual engaged `std::optional<std::string>`
const/mutable lvalue and rvalue dereference. It copies before reset or release
and compares **512 input pairs × 4 complete strings** with Go and direct C++.
No forwarding implementation supplies those standard methods. Engagement is a
reviewed precondition, not inferred typestate safety. String-value constructor
arguments move their independent wrapper snapshots, satisfying the actual
nonthrowing optional construction trait.

The [public CLI example](../../examples/native-string-values/main.kirsrc)
returns **42** after a native write and consuming read while retaining a prior
snapshot. Separate C++ library/client compilation compares **512 complete
binary string round trips** plus **512 scalar C ABI results** with Go. Public
C++ signatures use owning strings; the selected C ABI remains scalar. Native
owner storage stays private to implementation code.

Eight invalid source cases reject readonly mutation, reuse after consuming
calls, incompatible inputs and escaping native callable values. Twelve
selection cases reject wrong reference categories, by-value/reference/view
mismatches, omitted lifetime projections, wide strings and inaccessible,
deleted or throwing methods. Invalid native applications and intentional native
crashes are not executed.

## Static and type evidence

KIR tests cover **6 result modes × method/free forms = 12 transport cases**, plus
all **3 input modes** and invalid type/lifetime/passing/nonescape contracts.
Synthetic inventories exercise the six result modes using canonical string/view
probes. Reference-copy tests that formerly rejected strings now reject owning
string arrays; trivial fixed-array snapshot admission is unchanged.

Clang target probes include the selected `std::string` and `std::string_view`
canonical types. ABI inline namespaces, aliases and standard defaults come from
the actual target compiler. Similar names, custom traits/allocators and wide
string types do not match those probes. Views and references are not inferred
from unselected native results. Constructor/member/function signatures still
undergo native C++ validation.

A fresh release build of committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** runs before native compilation.
Static positive controls reject. All **218 frontend translation units / 692
reported function-name entries** have ownership, bounds and initialisation in
file mode without findings or unsafe vouches. Frontend modeled-memory counters
remain **0**; they do not count all operations examined by file-wide checks.

The native header reports **27 function-name entries**, **26 modeled / 26
green / 26 verified / 26 adopted / 0 red**, with all three mandatory axes
file-wide and no findings/vouches. Native reference helpers declare true owner
moves and the standard `as_const` borrowing behavior. Generated programs and
reference drivers pass their configured checker before compilation. The C++
frontend implementation and KIR wire schema are unchanged.

Native nonescape and until-copy declarations remain reviewed external contracts.
They do not certify arbitrary library bodies or repair dangling native views.
Owning string copies can allocate under the existing hosted string policy;
nonthrowing native declarations do not establish allocation success or add
recoverable allocation-failure handling. No new allocator, refcount, source
reference value or user memory-release operation is added.

## Public example memory evidence

The generated example reports **45 function-name entries**, **6 modeled / 6
green / 6 verified / 6 adopted / 0 red**, with ownership, bounds and
initialisation file-wide and no findings/vouches. Clang O0/O2 and ASan/UBSan
O0/O2 each return **42**. Full Valgrind O0 and O2 each report **0 errors**,
**0 bytes / 0 blocks at exit**, **3 allocations / 3 frees / 76,832 allocated
bytes**. Both preserve the real **32-byte owning payload allocation**. This
short example uses the implementation's small-string storage; larger backing
allocations are exercised by the primary/standard/library matrices. Totals
include runtime/I/O activity and are not per-object costs or a performance
benchmark.

Binaries are non-PIE/DWARF4. ASan leak detection is disabled. Valgrind checks
all leak kinds with error exit 99. Generated programs are instrumented; this
record does not claim a new instrumented frontend build when all frontend C++
implementation files are unchanged.

## Native execution matrix

The final primary and standard-library matrices complete Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2 without
findings. LSan positive controls report ptrace incompatibility and skip without
leak-free credit. Separate library/client checks complete their Clang O0/O2,
ASan/UBSan and full Valgrind modes. The primary comparison takes **21.65
seconds**, the standard-library comparison **11.37 seconds**, and the separate
library/client group **11.34 seconds** after their static frontend gate; the
final three-group invocation takes **157.560 seconds**.

Focused runs verify **30 distinct top-level groups: 6 new native-string groups
and 24 existing array/reference-result/rvalue/free-reference groups**. The
initial batch passes 27 groups in **716.798 seconds** and stops three groups
at the checker before compilation: the shared test encoder indexes its hex
table with a shift expression that the bounds checker cannot match. The encoder
now stores both indices in variables and checks each against the table's bound.
The codec check and all three affected native groups pass afterward. No marker,
mandatory axis or ownership contract is removed, and no unsafe vouch is added.
No invalid native executable is compiled or run for the stopped attempts.

KIR native/foreign/reference-copy regression passes **74 top-level groups in
20.063 seconds** on the final implementation. The owning-string reference
rejection expectations are updated to unsupported string arrays, with direct
positive coverage for admitted strings. These are focused checks, not a full
repository regression.

## Go and report checks

The full native import/discovery package passes in **99.301 seconds**. Source
compiler, source CLI, binding CLI and public CLI checks pass. Capability reports
pass after regeneration, including a final focused report check in **18.774
seconds**. Source declaration bridge paths remain distinct from KIR backend
implementation paths.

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

This expands partial string/native/value-boundary scopes. General source
references, mutable/rvalue string-reference input modes, string-view reference
signatures, wide/custom strings, native exception translation and allocator
budgets remain separate work. No freestanding, concurrency, WCET or performance
guarantee is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeStringValue.*$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their package/source
directories; selected test/example paths are relative to the project. These
are scoped inventories, not a whole-repository attestation. The 16-file
test/example inventory includes source/Go/native C++ byte matrices, the codec,
public header/source/plan and updated reference-result rejection contracts.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 308 | `65ae51247e22210ccb2bff39ead2c0864bc74f499e285dc0943aa3e89510e5e0` |
| Native import/discovery Go implementation | 24 | `4ed98c067cf975ef39dbe2caaf8dac585c238e638fb1768edbb747dada126926` |
| New/updated tests and public example | 16 | `9d8c9e7f7c604d5d4c776b13f498ede5cc5e91ccf840721478c4fd576ca670b6` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `ab051189174a7183bdfdc2ed34955a7824a5a00b01141596bb302ec736c49962` |

The ordinary frontend snapshot matches all 397 source/header hashes. All 22
checker implementation files match the recorded commit byte-for-byte. No
sibling working-tree implementation is used for the checker build.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, build caches, snapshots,
generated catalogs/C++, binaries and raw logs. It contained **3,713 files /
271 directories**, occupying **429,985,792 allocated bytes
(410.07 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **415,654,993 bytes**. Unrelated
temporary files were retained; tests, public examples and this record remain
in the project.
