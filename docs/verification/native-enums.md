# Scoped native enum verification

Date: 2026-11-08.

This records the initial enum profile. Subsequent
[declaration discovery](enum-discovery.md) and
[class/switch support](enum-operations.md) extend its original limits; the
historical results below retain their original corpus and scope.

The [native enum profile](../cpp-native-enums.md) preserves external scoped C++
enum identities, exact fixed integer representations, named members and explicit
integer conversion. It is not a source-enum declaration or general native-header
discovery implementation.

## Behavioral evidence

The fixture defines eight scoped enums with int8/int16/int32/int64 and
uint8/uint16/uint32/uint64 representations. A ninth distinct uint8 enum checks
nominal mismatch rejection. The catalog contains 46 bindings: 24 named members,
eight by-value echoes, eight two-reference selection functions, one member of
the distinct enum and five functions for ordered effects/counters.

Sixty-four deterministic boundary/raw-word pairs produce **179 observations per
pair**. Twenty-two observations for each of eight representations check full
integer words, reassignment/copy isolation, native returns, fixed-array and
record snapshots, zero/one/maximum members, all six comparisons, const-reference
calls, size, positive alignment and loop accumulation. Three final observations
check the result and order of two stateful calls: **258**, trace **12**, two calls.

The handwritten Go model defines eight distinct enum-like integer types and
computes the same conversions, copies, comparisons, iteration and stateful
steps independently. It includes unnamed representable enum values, signed
extrema and unsigned high words. This is value/ordering evidence, not an
exhaustive enumeration of C++ APIs or all possible programs.

The generated matrix passed Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind with all **64 × 179** observations matching Go. CLI executable output
returns **42** under O2, ASan/UBSan and Valgrind. Separate C++ library/client
translation units compare the same matrix under O0/O2, ASan/UBSan and Valgrind;
a scalar C export returns **258** without exposing native enum types.

## Rejection and static checks

Fourteen source programs reject different enum identities, integer/enum mixing,
wrong underlying widths, wrong conversion targets, arithmetic/bitwise/unary
operations, implicit numeric casts, enum switch subjects and invalid arity.
Thirteen reject in the frontend. The switch case first transports into KIR,
where the unsupported subject type rejects before C++ generation. Invalid KIR
is never executed. These are normal diagnostics, not crash workloads.

Native semantic inspection checks a valid scoped type and rejects a mismatched
underlying width, an unscoped enum and a scoped enum with a custom comparison
operator. Even an otherwise-unused enum signature retains these guards.
These negative C++ probes use `-fsyntax-only`; no invalid program is linked or run.

Comparison guards run after every selected native header is visible. An
additional header that introduces an ordinary global comparison overload also
rejects. Enum header inclusion uses the same frozen header lookup as verified
borrow imports; an actual Kenbi verification followed by mutation of the header
checks that enum use cannot reintroduce a mutable include.

KIR tests cover all eight type descriptors, encode/decode stability, conversion
metadata, invalid types/headers/symbols, nominal mismatch, aggregate storage,
declaration ordering and C ABI/Go-output restrictions. Catalog tests preserve
the native identity through source preludes and aliased named imports.

The current C++ frontend passes a fresh Kenbi gate before compilation: **163
translation units / 547 reported function-name entries**, with ownership,
bounds and initialization `mode=file`, no findings and no unsafe vouches.
Static positive controls detect double-free, unvalidated indexing and
uninitialized use without executing those invalid examples. The frontend's
zero modeled memory-function count is not a count of all memory operations.

## Recorded integration results

The final native/module boundary group passed in **183.760s**: all eight-width
matrix modes, inferred enum values crossing source-module function boundaries,
separate native clients, CLI execution, four basic representation probes and the
later-header comparison probe. The module test does not publish a native enum
type alias; that existing restriction is retained and documented.

The broader native regression batch passed the existing 64 × 16 integer-class
matrix, 64 × 16 discovered free-function matrix and 64 × 27 floating-class
matrix in their five active native modes. Its 15-input compiler memory group
passed ASan/UBSan and full Valgrind, including 13 frontend type errors and a
switch program rejected subsequently by KIR. The initial module test in that
batch attempted unsupported type-alias publication; no full-batch success is
assigned to that run. The final module scope above was rerun successfully.

The final layout/compiler-memory group passed in **561.130s**, including a
fresh frontend build after the type-only layout fix. A program using only
`sizeOf<Enum>()` and `alignOf<Enum>()`, without native function imports or enum
values, returns **42** under O2, ASan/UBSan and Valgrind. Its hosted-header
metadata must still be present. The final compiler workload contains **16
inputs**: two valid programs, thirteen frontend errors and the switch program
subsequently rejected by KIR. All sixteen preserve ordinary frontend behavior
under ASan/UBSan and full Valgrind. No sanitizer or Memcheck error was reported.

Focused KIR tests pass for native enums and existing native owners, including
real frozen-header verification and header ordering. Related source driver/CLI,
catalog/discovery and capability-report checks pass. Catalog/discovery Go race
checks pass in **57.768s** and binding CLI race checks in **2.310s**. The CMake
manifest includes the new translation unit exactly once; Go formatting and
printf vet pass. This is focused verification, not a whole-repository regression.

The [repository example](../../examples/native-enums/main.kirsrc) was processed
by a fresh public `hakuryu` binary. Repeated C++ output was byte-identical; KIR
output also succeeded. Ordinary UBSan, ASan/UBSan and full Valgrind returned
**42**. Memcheck reported **0 errors**, **0 bytes / 0 blocks** at exit,
**6 allocations / 6 frees**, and **77,089 observed total allocated bytes**.
The count includes runtime/library activity; enum adapters allocate no owner box.

The example header, enum fixture, later-header fixture and generated example
passed direct Kenbi checks with ownership/bounds/initialization `mode=file` on
**1, 22, 2 and 30 reported function-name entries**, respectively. The generated
example reported **4 modeled memory functions / 4 verified**, no findings and no
unsafe vouches; the three value-only headers reported zero modeled memory
functions. These model/name counts do not enumerate all operations or paths.

## Progress accounting

The selected native correspondence denominator stays **37 low-level rows** and
**18 high-level rows**. The enum row advances from pending to a usable partial
scope: **6 supported / 22 partial / 9 pending**, or **28/37 first-use rows**,
compared with the prior **27/37**. High-level rows remain **18 partial**.

Correspondence catalog version **2** replaces the enum spelling placeholder;
row IDs, acceptance goals and layer totals remain fixed. Its version-1
fingerprint/baseline is retained and checked by tests. The original mixed
48-goal source plan remains **2 supported / 46 partial / 0 pending**, with **48/48**
usable goals. These are different inventories; neither is overall completion
or API-size-weighted coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeEnums|NativeScalars$|ClassDiscovery$|HeaderDiscovery$)' \
  -count=1 -v -timeout=35m
go test -buildvcs=false ./kir -run '^TestNativeEnum' -count=1
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli
```

LSan receives leak-free credit only after its independent leak control works.
Six unique LSan groups skipped because their independent leak controls reported
ptrace incompatibility; repeated runs of a group receive no additional credit.
ASan/UBSan and Valgrind passed, but no LSan leak-free result is claimed.
No concurrent enum workload is introduced, so the increment claims no native
TSan result. Trusted external
function purity/noescape promises remain separate from automatic Kenbi proofs.

## Source provenance

The checker was rebuilt from the current 21-file Nim/nimble CLI inventory,
with base revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. After validation,
its copied sources still matched the current checker source tree. The current
292-file frontend inventory matched the final compiled frontend snapshot.
Inventory fingerprints hash sorted project-relative paths and file SHA256s as
sorted, two-space-indented JSON without a final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `1591c0872536693d838a8cf2d88f6d8665329860cdb9e9c930ae5c37f99f3e4a` |
| Frontend source inventory | `77f11e65d27de79c7e16b1ff7271b1fcef2ab1c415a4a99e11a1073dad7155c9` |
| frontend/cpp/native_enums.cpp | `5fc3122d6d5108403b625bae39fe44fa9660d0b56ee22be0d45c3f08674cc477` |
| kir/native_enums.go | `acf27b19fff375816142e818bff03c9614f918310b38955e31b5eca3dbd5972e` |
| internal/cppfrontendtest/testdata/native_enums.hpp | `a42a190b04f2c06dc1dee824d749565a29861c1ef492de3695483f5de20c6988` |

Tools: Linux x86_64, Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**.
These results make no cross-platform execution claim.

## Remaining scope

Source enum declarations, source native-enum type-alias publication, native enum
discovery, unscoped/flexible enum semantics, enum switches, comparison-operator
contracts and public native enum ABI remain future work. Native enums require
C++ output and the hosted header profile; no freestanding or runtime-bound claim
is made. Existing whole-KIR-suite failures documented in
[the preceding report](native-scalars.md#full-suite-limitation) were not changed
or reclassified as passing by this increment.

## Temporary artifacts

After the final source/result audit, the task-owned temporary directory and its
locator were removed: **4,476 files / 650,936,872 logical bytes**
(620.8 MiB). This includes copied checker sources, compiler
snapshots, Go/Nim caches, generated probes, binaries and raw logs. Only this
task's artifacts were removed; the results, source fingerprints and reproduction
instructions remain in this report.
