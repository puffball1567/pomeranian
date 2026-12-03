# Ownerless native value/reference verification

Date: 2026-11-21.

## Scope

[Ordinary free/static value calls](../cpp-native-free-values.md) now accept
bounded scalar/enum/fixed-array mutable/const rvalue inputs and string
mutable/const rvalues or const string-view references. Four native reference
result categories copy independent source values. A native owner argument is
optional; zero-argument functions may copy independently live global/static
storage under an explicit until-copy promise.

Input borrowing still requires `noEscape`. Zero-argument results do not invent
an input borrow: their validity comes from the separate result lifetime. Native
owner parameters and instance methods retain their existing mandatory nonescape
and ownership rules. Receiver-discard projections stay instance-only and C ABI
reference signatures remain unsupported. New mutable/rvalue result copies use
the bounded snapshot/string profile; legacy wider const-reference copies remain
compatible.

Mutable/rvalue string reference results copy through a const string reference.
In particular, observing a native global `std::string&&` does not move its bytes
out of library storage. Returned copies survive native clear/release. No source
reference variable, allocator, refcount or manual release operation is added.

## Differential workloads

The [native header](../../examples/native-free-value-calls/api.hpp) and
[155-function selection plan](../../examples/native-free-value-calls/selections.json)
exercise all eleven scalar types, one nominal enum, arrays of each leaf,
nested/empty arrays, four reference-result categories and by-value mutation
results. Mutable native snapshots are overwritten after copying; source inputs
are observed afterward. Source values, exact native call categories and
complete returned contents are compared with handwritten Go and direct C++.

The primary matrix compares **512 input rows × 332 complete values = 169,984
values per execution mode**: **312 integer/bit-encoded words, five category
counters and 15 complete byte strings**. All five numeric categories execute
**26 calls each** per row, including empty arrays. Floating transports include
signed zero, subnormals, infinities, signaling/quiet NaN encodings and fixed-seed
random words. Comparison encodes floating bits instead of using NaN equality;
no added floating arithmetic or normalization is expected from the adapter.
Enum inputs cycle four declared values. Array contents are compared in full.

The string matrix includes empty values, embedded NUL, invalid UTF-8, UTF-8 text,
SSO boundaries, randomized bytes and a 1026-byte payload; joined strings reach
2052 bytes. Four global reference results are copied before native storage is
cleared, and a subsequent native read verifies that copying an rvalue reference
has not moved from that storage. An empty default string view is materialized
without reading a null data pointer. Static member calls and view references
use exact native signatures. Hex encoding compares full byte contents.

The standard-library workload binds real `std::move` and `std::forward` template
specializations for uint64, three-element uint64 arrays and strings, with no
forwarding shim. Each of **512 rows × 15 complete values** compares twelve words
and three full strings against Go and direct C++; source inputs remain reusable.
Templates use structured KIR type arguments and actual nonthrowing function
pointer checks.

The [public CLI source](../../examples/native-free-value-calls/main.kirsrc)
checks copies from rvalue inputs, a const-view-reference input and independently
live global rvalue storage. A separate C++ library/client pair compares **512
binary-string round trips and 512 scalar C ABI results**, including unsigned
wrapping arithmetic. Native global storage remains private to implementation
code; the public C++ API uses owning strings and C ABI exports stay scalar.

Six invalid source cases reject incompatible types/shapes and escaping native
callables. Twelve declaration/selection cases reject wrong result categories,
unselected references, free receiver-discard results, mutable/volatile inputs,
throwing/deleted targets and a missing input nonescape promise. Invalid native
applications and intentional native crashes are not executed.

## Static and transport checks

KIR tests cover **15 type/shape profiles × two rvalue input categories × four
reference-result categories = 120 transport/emission cases**, plus invalid
copy/input types, C linkage and missing nonescape. Synthetic declaration tests
cover all four result categories with either an rvalue input or no input. Native
object result/argument profiles remain separate and retain their existing tests.

A fresh release build of committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** gates native compilation. Static
positive controls detect double release, unchecked indexing and uninitialised
use without executing invalid programs. All **218 frontend translation units /
692 reported function-name entries** have ownership, bounds and initialisation
in file mode with no findings or unsafe vouches. Frontend modeled-memory
counters remain **0**, not counts of all operations examined by file-wide checks.

The native header reports **32 function-name entries**, all three mandatory axes
file-wide, no findings/vouches and **0 modeled-memory functions**. This STL value
API has no user-defined raw ownership protocol; zero modeled-memory counters are
not treated as proof of every internal STL allocation. Generated programs and
native reference drivers are checked before compilation, and dynamic memory
modes separately exercise the generated/native programs. No checker patch,
mandatory-axis disable or unsafe vouch is introduced.

Trusted contracts do not certify arbitrary external bodies or repair already
dangling references. Native noexcept declarations do not prove allocation
success or add recoverable OOM handling. This record adds no freestanding,
concurrency, WCET or performance guarantee.

## Native execution and corrections

The primary matrix passes Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan,
ASan/UBSan O0/O2 and full Valgrind O0/O2 without findings. All **169,984
complete values per mode** match Go and direct C++ in **29.36 seconds** for
the group. The actual `std::move`/`std::forward` matrix passes the same working
modes in **10.28 seconds**. Separate library/client compilation passes
Clang O0/O2, ASan/UBSan and full Valgrind in **10.41 seconds** on the final header-check run.
LSan positive controls report ptrace incompatibility and skip without
leak-free credit.

Verification covers **19 distinct top-level groups**: six new ownerless-value
groups, six existing owner-argument reference-result groups, six existing
snapshot-argument groups and the whole-frontend checker summary. The initial
batch passes 18 groups in **518.503 seconds** and stops the standard-library
reference driver at compilation: explicit moves from class temporaries trigger
pessimizing-move warnings under warnings-as-errors. The handwritten baseline
now uses independent named local inputs for those moves/forwards. Its final
output formatter also retains exactly one delimiter after the last token.
No warning policy, checker axis or native contract is weakened. The focused
standard-library rerun passes in **120.622 seconds**, including the repeated
frontend gate and reuse of the source-matching ordinary frontend snapshot.

Public C++/C ABI headers are additionally checked for private `free_values::`
symbols, `kir_native_owner` and `api.hpp` dependencies. The strengthened header
assertion and all separate-client modes pass in **110.152 seconds**, including
the repeated unchanged-frontend gate.

The final 19 distinct groups have no unresolved failure. Invalid native
executables are not run for the stopped compile attempts. Existing matrices
remain regressions, not additional new API coverage. This is not a full
repository regression.

## Public CLI memory evidence

The generated public program passes its own pre-compilation Kenbi gate:
**44 function-name entries**, **6 modeled / 6 green / 6 verified / 6 adopted /
0 red**, all three mandatory axes file-wide and no findings/vouches. Clang
O0/O2 and ASan/UBSan O0/O2 each print **42**.

Full Valgrind at both O0 and O2 reports **0 errors**, **0 bytes / 0 blocks at
exit**, **2 allocations / 2 frees / 76,800 allocated bytes**. This short example
uses small-string storage; those totals are runtime/I/O activity and do not
provide evidence for native heap operations absent from the sample. Larger
binary string backing allocations and repeated global storage/release are
exercised by the primary, standard-library and library/client matrices.
Totals are not performance or per-object cost measurements.

Binaries use non-PIE/DWARF4. ASan leak detection is disabled; Valgrind checks
all leak kinds with error exit 99. No new instrumented frontend build is claimed:
all 397 frontend C++ sources/headers are unchanged. Generated programs and native
clients are instrumented in their stated modes.

## Go checks and progress

KIR native/foreign regression passes **143 top-level groups in 38.553 seconds**.
Full native import/discovery tests pass in **88.192 seconds**. Source compiler,
source CLI, binding CLI and public CLI checks pass. Capability report tests pass
in **19.103 seconds** after both reports are regenerated.

Full Go vet retains three pre-existing warnings: two oversized-shift reference
expressions and one parallel-loop self-assignment. Remaining analyzers pass with
only `shift`/`assign` disabled. This is not an unqualified full-vet pass; all
mandatory Kenbi axes remain enabled.

Correspondence catalog **4** retains row IDs, goals and fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`.
Low-level correspondence remains **6 supported / 24 partial / 7 pending**,
**30/37 usable (81.1%)**. High-level correspondence remains **0 supported /
18 partial**. The original source plan remains **2 supported / 46 partial /
0 pending**, **48/48 usable**. These are selected inventories, not whole-C++ or
whole-language completion. This broadens usable free/static native value
boundaries without promoting general source aliases or reference variables.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeFreeValueCalls.*|NativeSnapshotArguments.*|NativeFreeReferenceResult.*|Kenbi)$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|Foreign.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their source directories;
selected test/example paths are project-relative. The 16-file workload inventory
includes three shared input/byte-codec files, the new native/source/Go matrices,
unit cases and public example. These are scoped inventories, not a whole-project
attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 311 | `6d3f0a5c9d842fa35637c83ea490675fe813792236943407e49e0a017c95bfdd` |
| Native import/discovery Go implementation | 25 | `8af718ebabdbe9c3c49b0288770fabf988ab575350673e30b0f2f2a716d0fd52` |
| Selected tests and public example | 16 | `90518f8d0a61bd2041e6cf3d834a1056d7709aa157817ebe4ace6f149e8175ef` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `e8e1695429cb06497809766dc85c183163c5a24ced935dcb17971eb49d9c8f3d` |

All 397 frontend source/header hashes match the ordinary frontend snapshot.
All 22 checker implementation files match the recorded committed source
byte-for-byte. No sibling working-tree implementation is used for the build.
The frontend C++ implementation and KIR wire schema are unchanged.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including committed checker/dependency copies, caches, the ordinary
frontend snapshot, generated catalogs/C++, native binaries and raw logs. It
contained **3,717 files / 270 directories**, occupying **493,801,472
allocated bytes (470.93 MiB)** across unique filesystem inodes,
including directories. Logical non-directory size was **479,438,486 bytes**.
Unrelated temporary files were retained. Public examples, tests and this
verification record remain in the project.
