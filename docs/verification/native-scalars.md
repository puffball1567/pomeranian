# Native class scalar binding verification

Date: 2026-11-07.

This addition extends constructor and instance-method contracts with floating
values and read-only scalar reference arguments. It uses the same validation
and emission for manual catalogs and Clang-discovered catalogs. The
[contract documentation](../cpp-native-scalars.md) describes application-facing
behavior and limits.

## Corpus and independent reference

The native fixture provides two move-only floating cells and a move-only echo
object. Each owns one checked `std::nothrow` heap allocation. Clang discovers
27 selected bindings, with 15 read-only scalar reference arguments across
constructors, setters and echo methods. Constructor selection explicitly takes
`const float&`/`const double&` despite a private deleted mutable-reference
overload. The wrapper casts the snapshot to the selected const reference type.

Sixty-four deterministic inputs reuse the boundary/raw-word task-data corpus.
Each has four input words and 27 observations. Handwritten Go computes the
expected float transport, assignment/copy behavior and eight integer-width
conversions independently. Comparisons use raw float32/float64 words, including
signed zero, subnormals, infinities and NaN encodings. Eleven scalar types cross
read-only native arguments. Floating getters/exchanges also cover by-value
arguments and results.

The source changes its input variable after construction and again after a
setter call, then observes the stored value. These changes must not affect the
class's copied scalar. This establishes snapshot isolation for the fixture,
not a proof that arbitrary external libraries honor a noescape promise.

The last three observations assert zero live resources, three creations and
three releases after the source helper returns. Those expected counts follow
from the three fixture constructors and automatic cleanup; they do not depend
on Go GC timing. The main matrix performs 192 resource allocations/releases
per native mode. Allocation failure is guarded by the fixture but is not
fault-injected by this corpus. No allocation-failure coverage is claimed.

The same values cross a relative source-module import boundary and separately
compiled C++ library/client translation units. The library exposes only copied
values and also provides a scalar C ABI export. Owners remain private; this
does not test a separate C11 client or public native-owner ABI. The binding CLI
and source CLI process the floating class program and produce executable C++.

## Admission and rejection

KIR tests cover all eleven scalar types, binary round trips, floating profile
guards in unused signatures, exact reference member signatures and exclusive
mutable receivers. Malformed passing-mode lists, an incorrect receiver marker,
mutable modes, non-scalar payloads and missing noescape promises reject.

Nine source inputs reject float32/float64 constructor/setter mismatches, mutation
through const receivers, use after transfer, wrong class receivers, wrong echo
widths and boxed values in scalar arguments. Discovery retains rejection of
mutable/rvalue/volatile arguments, reference/pointer results, inaccessible
members, throwing/ref-qualified methods and member templates. Existing class
and free-function discovery regressions run alongside the extension.

Compiler memory checks compare the accepted complete program and all nine
invalid programs with ordinary frontend output/diagnostics. Seven type errors
reject in the frontend with normal status 1, a diagnostic and no output.
The const/moved-owner cases first transport their ownership metadata into KIR;
KIR rejects them in the complete compiler pipeline. Instrumentation must preserve
their ordinary frontend output without executing that invalid KIR. These tests
do not intentionally crash a compiler or generated application.

## Static and dynamic validation

The freshly rebuilt checker runs before native compilation. The fixture declares
its custom `Slot` as an RAII owner using Kenbi's existing `@raii` contract;
this matches its visible `std::unique_ptr` storage, deleted copying, nonthrowing
moves and destructor. Without this declaration, Kenbi reports missing origin
metadata for the containing classes. No checker finding is suppressed and no
unsafe vouch is added.

The corrected fixture has ownership, bounds and initialization `mode=file` on
all **25 reported function-name entries**, **29 modeled memory functions / 29
verified**, no findings and no unsafe vouches. These are checker-reported name
and model counts, not exhaustive operation or path coverage. Locks/tagged-union
axes remain off. External noescape/effect contracts remain reviewed promises.

The complete current frontend gate covers **162 translation units / 542
reported function-name entries** in those three axes, with static positive
controls for double-free, unchecked indexing and uninitialized use. The source
inventory contains 290 C++ source/header files. Generated units and separate
clients receive their own Kenbi gates before compilation.

Native modes are Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.
Source modules and CLI use O2, ASan/UBSan and full Valgrind; separate native clients
add O0. The frontend itself runs accepted/rejected inputs under ASan/UBSan and
Valgrind. LSan is credited only after its independent leak control works; a
ptrace-incompatible runtime is a skip without leak-free credit. No new concurrent
native workload is introduced, so this addition claims no native TSan result.

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeScalars|ClassDiscovery|HeaderDiscovery)' \
  -count=1 -v -timeout=40m
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli
```

## Scope and progress accounting

This expands existing partial goals. Selected correspondence remains **6
supported / 21 partial / 10 pending** at the low-level layer and **18 partial**
at the high-level layer. The independent mixed 48-goal checklist remains **2
supported / 46 partial / 0 pending**. These are bounded plan counts, not overall
language completion or exhaustive C++ API coverage. General class layouts,
member-template discovery, native reference results, retained argument addresses
and public owner ABI remain outside this addition. Hosted scalar wrappers add
no reference counter or wrapper heap allocation; no whole-program real-time or
freestanding claim is made.

## Recorded native results

| Check | Result |
| --- | --- |
| Scalar class matrix | All **64 × 27** observations match Go in Clang O0/O2 UBSan, GCC UBSan, ASan/UBSan and full Valgrind; three creations/releases and zero live resources per row |
| Relative source modules | The same complete observations match in O2, ASan/UBSan and Valgrind |
| Separate C++ library/client | The same complete observations and scalar C export pass O0/O2, ASan/UBSan and full Valgrind; no native owner in the public header |
| Binding/source CLI | Selected declarations generate a catalog, KIR and executable C++; result **42** in O2, ASan/UBSan and full Valgrind |
| Source rejection boundary | All nine invalid calls reject with no generated C++ |
| Frontend compiler memory | All ten ordinary baselines match ASan/UBSan and full Valgrind: one valid program, seven frontend type errors and two programs whose ownership errors are checked by KIR |
| Discovery/CLI Go race checks | Pass: catalog/discovery **45.795s**, binding CLI **1.895s** |
| Related packages | Source compiler, source CLI, binding CLI and capability-report tests pass; printf vet and Go formatting pass |

Existing integer class and free-function discovery regressions also passed,
including the previous two 64 × 16 matrices, modules, native clients, repository
examples, CLI and seven accepted/rejected compiler inputs under ASan/UBSan and
Valgrind. The first combined run took **894.391s** and ended with the new compiler
memory test's incorrect frontend rejection expectation; the core/native checks
above passed within that run. Verification wall time is not application speed.
After separating the rejection stages, a focused rerun of source rejections
and compiler memory passed in **403.377s**, including a fresh full-source Kenbi
gate, fingerprint-checked ordinary frontend reuse and a fresh ASan/UBSan frontend
build. The corrected memory group passed all ten inputs under both ASan/UBSan
and Valgrind. Across the combined and focused runs, **nine unique LSan groups**
skipped because their independent leak controls reported ptrace incompatibility;
none receives leak-free credit.

Fresh public `hakuryu-bindings` and `hakuryu` binaries also processed a float64
cell smoke program. KIR and executable C++ emission succeeded; repeated C++
generation was byte-identical. Ordinary UBSan, ASan/UBSan and full Valgrind returned
**42**, observing the original constructor copy, the updated setter copy and
automatic release. Memcheck reported **0 errors**, **0 bytes / 0 blocks** at exit,
**7 allocations / 7 frees**, and **77,099 total allocated bytes**. That total
includes library/runtime activity, not just the one native cell allocation.
The generated unit's Kenbi report had all three mandatory axes `mode=file` on
**53 reported function-name entries**, **4 modeled memory functions / 4 verified**,
no findings and no unsafe vouches.

Tools: Linux x86_64, Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**.
The tests provide no cross-platform execution or unenumerated C++ API claim.

## Source provenance

The checker was rebuilt from the current 21-file Nim/nimble CLI inventory.
Base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The complete inventory
was compared again after native validation; it still matched current sources.
The 290-file frontend inventory likewise remained unchanged. Inventories map
sorted project-relative paths to SHA256 as sorted, two-space-indented JSON
without a final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `928e5708e9540af893f57b9e9f2038dde5a9128dbc301ffd6be1b11faf724318` |
| Frontend source inventory | `df54470163f4cc0fcfb5a529d53a46cdc66599c6bf72c79ce3603f7cce0115ed` |
| kir/native_objects.go | `c9331b6c4ae9f0a7fe069d0bd6650a6c00f2dc6a30a5003abf7cf21493d79b47` |
| kir/native_object_passing.go | `611284e5f2f30261b9b50890da8486816781cbddacdff6b0e1f9b46e2240d37c` |
| internal/cppbindings/discovery_classes.go | `64b16c1a8573d8cc527b5136a82b97b54ad1cd46ad1fbf4ffaff894cc4d1b023` |
| internal/cppbindings/discovery_generate.go | `bbc7728371297dc3ad5733bb3ee76a13a32d0ca64ea01d53e5e63cf07a79e12e` |
| internal/cppfrontendtest/testdata/native_scalar_cells.hpp | `4bcd482770c5db8b550977b14bc18bb40eccd98aa848f466b2ff6b68ca64360b` |

## Full-suite limitation

A broader `go test ./kir` attempt reached its default ten-minute timeout and
reported five failing tests before timeout: `TestCallbackStorageExecutionAndIdentity`,
`TestCPPBorrowScalarArgumentsProfile`,
`TestCPPInternalMutableBorrowRequiresExclusiveVariable`,
`TestOwnedBorrowRejections` and `TestSharedControlsKeepOtherProofsClosed`.
The same five failures reproduce with a temporary Go overlay restoring the
previous integer/boolean, value-only native-object validator/emitter profile,
and with the current profile. This isolates them from this native scalar
extension; it is not a clean-checkout or complete baseline regression run.
They remain unresolved here, so no full KIR-suite pass is claimed. The focused
`TestNativeObject` group passes with the new profile.

The public smoke program explicitly types its uint64 resource-counter constants.
A separate untyped-literal comparison encountered an existing expression-staging
signedness warning under `-Werror`; this report does not claim that such native
counter comparisons are warning-free. These broader numeric/test-maintenance
issues need separate follow-up.

## Temporary artifacts

After the final source and result audit, the task-owned temporary directory
and its locator were removed: **4,762 files / 454,613,435 logical bytes**
(433.6 MiB). This includes copied checker sources, Go/Nim caches,
compiler snapshots, generated catalogs, binaries, overlay probes and raw logs.
Only this task's artifacts were removed; executed results, fingerprints and
reproduction instructions remain in this report.
