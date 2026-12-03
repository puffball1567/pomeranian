# Native source type publication verification

Date: 2026-11-08.

This increment publishes [native type aliases](../cpp-native-type-modules.md)
through the existing source-module loader. Scoped enum value aliases can appear
inside supported arrays, records and value-only callable signatures. Native
owner aliases publish only as standalone types, retaining ordinary construction,
borrow, transfer and cleanup checks. Source type publication adds no runtime
type/namespace object, allocation, alias wrapper or KIR schema change.

## Corpus and independent model

The main graph has **nine source modules and 33 public native-related aliases**:
eight enum aliases, eight fixed-array aliases, eight record aliases, eight
enum-callback aliases and one standalone native owner alias. It exercises named
type imports, renamed/local forwarding, wildcard type re-exports, canonical
diamonds, namespace views and nested type-namespace qualification. Private type
bindings remain private. Header/native-symbol/integer identities survive alias
renaming and declaration-origin forwarding.

The existing discovered **49-binding** enum/class fixture supplies the native
calls. Sixty-four boundary/raw-word input pairs produce **86 observations**:

- The prior 64-observation enum/class/switch model remains intact.
- Sixteen additional observations compare enum callback results and independent
  record/array snapshots across all eight signed/unsigned widths.
- Six observations compare an enum-valued owner state before/after mutation and
  transfer across typed source wrappers, followed by zero live resources and
  one balanced creation/release.

The handwritten Go model uses distinct integer-backed enum types, ordinary
value arrays/records/callbacks and an independent owner model with explicit
model scope cleanup. Its counters do not depend on Go GC timing. The final
transport sentinel is excluded from the **64 × 86** observation count.

The native program creates/releases **seven fixture resources per input**:
six in the base scenario and one across typed wrapper modules. That is **448
resources per matrix mode**. The separate client calls both the scalar C export
and C++ array export, producing **896 resources per mode**. The base and wrapper
scenarios reset their logical counters separately; their individual balance
observations remain in the output. Native ASan/UBSan and full Valgrind checks
complement those logical counters. No allocation-failure injection is claimed.

Four type-only programs additionally use native enums, enum callback signatures,
enum-bearing records and native owner signatures without importing any native
functions. Each retains the appropriate hosted/header/type-trait profile and
returns **42** under O2, ASan/UBSan and Valgrind.

## Type admission and safety boundaries

The source export walker accepts native enum leaves recursively and native
owners only at its root. Existing storage/lifetime restrictions still reject
owner-bearing callbacks/records/arrays and general Box publication. The
32-level exported-type nesting limit remains unchanged.

KIR's private function-value profile now recognizes native enum value slots.
Eight-width unit checks retain canonical encode/decode stability, otherwise
unused callback-signature header/representation guards and rejection of
owner/Box/reference slots. Native enum callbacks remain unavailable to the Go
emitter and public/foreign value ABI; no foreign callback adapter is added.

Eighteen negative source graphs reject private/type-value misuse, conflicting
bindings, calling type aliases as constructors/conversions, owner-bearing
callback/aggregate publication, Box publication, incompatible enum callback or
constructor signatures, const-owner mutation, use after transfer, wildcard
origin ambiguity and cycles. Fifteen reject in the frontend; three ownership
cases transport into KIR and reject before native emission. Four separate
checks keep native enum/owner signatures out of public C/C++ library ABI.
Rejected programs are not executed and produce no native implementation output.

Native non-retention/effect promises remain reviewed trusted contracts, not
facts inferred by type publication. Actual C++ compilation retains the existing
exact native signature, representation, comparison and move/destructor guards.
Source publication alone does not validate an otherwise-unused arbitrary
unselected native header or supply package/toolchain/include configuration.

## Static and dynamic checks

A fresh checker built from the current 21-file Nim/nimble CLI inventory gates
the full C++ frontend before native compilation. Static positive controls catch
double-free, unchecked indexing and uninitialized use without running those
invalid examples. The frontend gate covers **163 translation units / 547
reported function-name entries**, with ownership, bounds and initialization
`mode=file`, no findings and no unsafe vouches. Its zero modeled memory-function
count is not an enumeration of all compiler memory operations or paths.

The native fixture and generated units/clients receive their own Kenbi gates.
The unchanged fixture's RAII slot matches visible unique storage, deleted
copying, nonthrowing moves and cleanup; source aliases do not weaken that
contract or introduce a new owner representation.

The 86-observation matrix passes Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan
and full Valgrind. Separate library/client units pass O0/O2, ASan/UBSan and full
Valgrind; a scalar C export returns **1** while private aliases/native types stay
out of public headers. The binding/source CLI returns **42**, as does the
modularized [repository example](../../examples/native-enum-objects/main.kirsrc).

The final native/publication/compiler batch passed in **559.360s**. The matrix
passed in **16.87s**, library/client group in **14.85s**, CLI in **13.18s**, four
type-only cases in **19.60s**, modular example in **4.42s**, source rejections in
**4.79s**, and the four native ABI boundary checks in **4.15s**. No active
ASan/UBSan or full Valgrind check reported an error.

Focused KIR owner/enum/function-shape checks passed in **0.413s**. Related Go
packages passed: importer **55.635s**, binding CLI **1.363s**, source compiler
driver **0.107s**, source CLI **0.038s**. Final progress/evidence tests passed in
**20.367s**. Final Go race checks passed for the importer in **67.772s** and
binding CLI in **2.289s**. Formatting and scoped production/driver/report vet
passed.

Existing structural module-type transport/rejection, integer/string/array/record
and callback matrix, separate library-client and restricted freestanding checks
also pass. Their existing compiler-memory subtest is omitted from this batch;
the new graph compiler-memory corpus is run separately. The prior discovered
enum **64 × 179** and class/switch **64 × 64** runtime matrices passed in the
initial batch. That initial batch encountered the missing native enum callback
KIR shape and is not credited as an overall pass; the callback profile was
connected and covered by the final module matrix and focused KIR checks.

LSan is credited only after an independent working leak control. Ptrace
incompatibility is a skip without leak-free credit. No concurrent native
workload is introduced, so no native TSan result is claimed. Go race checks
exercise the importer/binding CLI code. These are focused checks, not a whole-
repository regression; prior broader KIR failures remain recorded in
[the native scalar report](native-scalars.md#full-suite-limitation).

## Compiler inputs and progress accounting

The new compiler workload contains **19 source graphs**: the complete valid
graph and all eighteen invalid graphs. Its three raw-frontend-accepted
ownership errors are compared as frontend transport outputs, while the full
pipeline separately rejects their KIR. No invalid native program or intentional
crash workload is part of these checks.

The group passed in **355.41s**, including the fresh ASan/UBSan frontend build.
All nineteen inputs matched ordinary output/diagnostics under ASan/UBSan and
full Valgrind; the Valgrind group passed in **41.81s** without a reported error.
Across the initial and final batches, **eight unique LSan groups** skipped after
their independent controls reported ptrace incompatibility. Repeated groups
receive no additional coverage credit, and no LSan leak-free result is claimed.

The detailed correspondence inventory remains **6 supported / 22 partial / 9
pending low-level rows**, or **28/37 with usable scope**; high-level rows remain
**18 partial**. The original mixed source plan remains **2 supported / 46
partial / 0 pending**, or **48/48 usable**. Native enums, native classes and
modules gain executable scope/evidence without changing acceptance goals,
fingerprints or denominators. This is not overall completion or weighted C++
API coverage.

General owning/reference/source-class or generic/recursive aliases, public
native enum/owner ABI, arbitrary C++ layouts/classes/templates, escaping
resource callbacks and a freestanding native-type profile remain outside this
increment.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
Its copied 21-file Nim/nimble CLI inventory matched current checker sources
after validation. The 292-file frontend source/header inventory matched the
compiled ordinary snapshot, including the updated type-export walker.
Inventory fingerprints hash sorted project-relative paths and SHA256 values
as sorted, two-space-indented JSON without a final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `e1c417fdd4761c1a04f4beec02a48b045aa2e6a5a4898dc2bedc32447ba7185b` |
| Frontend source inventory | `83d68fa579a418480c7fc007369183b8d5c74aaec7dec1641dbdd357a845a89e` |
| frontend/cpp/source_type_exports.cpp | `f5dd988bc33c78b53ef626dda1ddd1eaa2116dce5983a2ab209b02fdcda4df70` |
| kir/function_value.go | `92c748d9cbeea27d96437d6d1a3d508ae0c235a7452a53448ff01c3b3a7661e0` |
| examples/native-enum-objects/types.kirsrc | `5d1c4de4b679c11996142eaf8caab891a17a4cc0f55fe747dcc7527060984225` |
| examples/native-enum-objects/device.kirsrc | `c33337bc43ba179206815e96641d866f204ca434c057a6be5e8c391738f4424e` |
| examples/native-enum-objects/api.kirsrc | `09f03d9c4dfa95fa249a3a35598be80cf7c0602b2425329a9e8191d6d52e6e27` |
| examples/native-enum-objects/main.kirsrc | `a4c0b81ba75d6029d12bada4d1104e76331d176f31dd137121c45ffc3f796840` |

Executed tools: Linux x86_64, Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-checker>
go test -buildvcs=false ./kir \
  -run '^(TestNativeEnum|TestNativeObject|TestFunctionValueTypesAndValidation$|TestFunctionNilValidation$)' \
  -count=1
go test -buildvcs=false ./internal/cppbindings ./internal/bindingcli \
  ./internal/sourcecompiler ./internal/sourcecli ./tools/coverage-report -count=1
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli -count=1
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeTypeModules|ImportedModuleTypes$|EnumOperationsExample$)' \
  -skip '^TestCPPFrontendImportedModuleTypes/CompilerMemory$' \
  -count=1 -v -timeout=30m
```

## Temporary artifacts

After the final source/result audit, the task-owned temporary directory and its
locator were removed: **4,209 files / 395,090,324 logical bytes**
(376.8 MiB). This includes copied checker sources, Go/Nim caches,
compiler snapshots, generated catalogs, binaries and raw logs. Only this task's
artifacts were removed; results, source fingerprints and reproduction
instructions remain in this report.
