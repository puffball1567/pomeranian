# Native enum class operations and switch verification

Date: 2026-11-08.

This records the class/switch increment and its original source fingerprints.
Subsequent [native type publication](native-type-modules.md) extends source
alias sharing and modularizes its public example; these historical results are
not a claim that every later source revision was tested by this run.

This increment extends the [scoped enum profile](../cpp-native-enums.md) to
native class constructor/method arguments, enum-valued method results and
source switches. It reuses the existing owner representation, exact native
signature checks, enum identity guards and ordered switch lowering. No new
reference counter, owner box, manual release API or C++ frontend syntax is added.

## Behavioral corpus

Clang discovers **49 selected bindings** from the fixture: 24 enumerators,
eight const-reference enum echo methods, one distinct enum member, two
constructors, four ordinary methods, two overload-selected methods, four
resource counter/reset functions and four ordered-effect functions.

The heap-backed `Holder` is move-only and owns one guarded nothrow allocation.
Its constructors accept const uint64-enum and const int8-enum snapshots, with
competing mutable-reference constructors deleted. Methods transport all eight
signed/unsigned enum widths. Its const `select` overloads distinguish value and
const-reference arguments through exact member-pointer signatures.

Sixty-four deterministic boundary/raw-word pairs produce **64 observations per
input**:

- Sixteen owner/value observations cover constructor snapshots, signed enum
  conversion, mutation, returned old values, overload calls, inferred read-only
  borrowing, transfer, replacement, selected constructors, discarded temporaries
  and case-local resource cleanup.
- Five observations for each of eight enum representations cover method value
  transport, named/unnamed switch results, default-first fallthrough, loop
  continue/break and a second input value.
- Five effect observations count subject/label calls, source-order traces,
  skipped labels during fallthrough and an empty switch's subject evaluation.
- Three final observations require **zero live resources, six creations and six
  releases** after the source helper returns.

The handwritten Go reference defines distinct enum-like integer types, a
separate holder model and explicit model scope cleanup. Its counters do not
depend on garbage-collection timing. Ordinary Go switches and explicit
fallthrough implement the control-flow reference independently. Native output
matches all **64 × 64 observations**. The final zero sentinel is transport
framing and is not counted as an observation.

Each matrix mode creates/releases **384 fixture resources**. The separately
compiled client calls both the scalar C export and array-valued C++ export for
each input, so it creates/releases **768 fixture resources per mode**. The
resource counter checks observe native allocations and final cleanup, not
wrapper allocation counts or general allocation-failure coverage. Allocation
failure is guarded but not fault-injected by this corpus.

## Static and runtime validation

A freshly rebuilt current Kenbi CLI passes positive controls for double-free,
unchecked indexing and uninitialized use before native compilation. The full
frontend gate covers **163 translation units / 547 reported function-name
entries**, with ownership, bounds and initialization `mode=file`, no findings
and no unsafe vouches. Its zero modeled memory-function count is not an
enumeration of all compiler memory operations.

The enum owner fixture directly reports **21 function-name entries**, all three
axes `mode=file`, and **22 modeled memory functions / 22 verified**, with no
findings or unsafe vouches. Its `Slot` declares an RAII contract matching visible
`std::unique_ptr` storage, deleted copying, nonthrowing moves and cleanup. The
public inline-value device example directly reports **3 function-name entries**
in the same axes, no findings/vouches and zero modeled memory functions.
These name/model counts do not imply exhaustive path coverage. Generated native
units and separate clients receive their own Kenbi gates before compilation.
Native non-retention and effect promises remain reviewed trusted contracts;
declaration discovery and these checker counts do not infer those promises.

The matrix passes Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.
Module imports pass O2, ASan/UBSan and Valgrind. Separate library/client units
add O0; their scalar C export returns **6** without exposing private native owner
or enum types. Binding/source CLI execution returns **42**, as does the
[repository example](../../examples/native-enum-objects/main.kirsrc), in all
three O2/ASan/Valgrind modes.

The first combined native batch passed in **285.765s**, including a fresh
ordinary frontend build. It also reran the existing discovered enum and manual
enum **64 × 179** matrices, floating-class **64 × 27** matrix, and ordinary
switch comparison over **203 loop inputs**, plus existing switch rejections.
Final boundary/compiler-input checks reuse only a source/compiler/binary-checked
ordinary frontend snapshot after another current-source Kenbi gate. The
instrumented frontend is built separately.

The final boundary/compiler-memory batch passed in **428.749s**. Its public
example, modules, separate clients, CLI, eight-width matrix and source rejection
groups all passed. The new **13-input** compiler group passed in **256.76s**,
including a fresh ASan/UBSan frontend build; the retained **16-input** enum group
then passed in **21.49s**. All **29 inputs** preserved ordinary frontend output
or diagnostics under ASan/UBSan and full Valgrind, without a reported sanitizer
or Memcheck error. The new group's nine frontend errors and three later KIR
errors remain distinct from native execution tests.

Focused KIR enum/native-owner/switch validation tests pass in **0.190s**. Related
importer, binding CLI, source compiler driver and source CLI packages pass in
**37.691s**, **0.799s**, **0.041s** and **0.012s**, respectively. Capability-report
tests pass in **20.376s**. Go race checks pass for the importer in **49.212s** and
binding CLI in **1.726s**. Formatting and scoped Go vet pass.

LSan requires an independent working leak control. Ptrace incompatibility is a
skip without leak-free credit; ASan/UBSan and full Valgrind provide the executed
native memory checks. No new concurrent native workload is introduced, so no
native TSan result is claimed.
Across both native batches, **seven unique LSan groups** skipped after their
independent controls reported ptrace incompatibility. Repeated groups receive
no additional coverage credit, and no LSan leak-free result is claimed.

## Invalid inputs and compiler memory

Twelve source programs reject constructor/method enum identity or numeric
mismatches, mutation through a const owner, use after transfer, a different enum
or integer case label, missing return coverage, consumption on only one switch
branch and a mismatched overload argument. Nine reject in the frontend. Three
first transport ownership metadata into KIR and reject there before native
emission. Rejected programs produce no generated C++ and are never executed.

The compiler memory workload compares normal frontend output and diagnostics
for the complete program and all twelve invalid inputs, including the three
raw-frontend-accepted ownership cases. The earlier native enum compiler corpus
adds two valid and fourteen invalid inputs. Its former blanket switch rejection
is replaced by a distinct-enum case-label rejection, since matching native enum
switches are now supported. No invalid native program or deliberate crash is
part of either workload.

## Progress and remaining scope

Selected low-level correspondence stays at **6 supported / 22 partial / 9
pending**, or **28/37 rows with usable scope**. High-level rows remain **18
partial**. The original mixed source plan remains **2 supported / 46 partial /
0 pending**, or **48/48 usable**. Enum, native-class, switch and discovery rows
gain executable scope/evidence without changing their acceptance goals or
denominators. Neither inventory is overall completion or API-size-weighted
coverage.

Source enum definitions/publication, unscoped enums, enum reference results,
retained argument addresses, general native class/templates/layout discovery,
public enum/owner ABI and exhaustive enum case analysis remain outside this
increment. Source switches retain runtime-label semantics rather than requiring
C++ constant expressions. Existing ordered dispatch is reused; no switch
performance improvement, cross-target execution or freestanding enum support
is claimed.

This is focused verification. The broader KIR failures recorded in the
[native scalar report](native-scalars.md#full-suite-limitation) are not
reclassified as passing. A broader vet invocation including the frontend test
package reports three diagnostics in unchanged reference-test files:
`destructuring_test.go:31` (self-assignment) and
`constant_expressions_test.go:29,30` (wide shifts on narrow operands). The scoped
production/driver/report vet succeeds; no full frontend-test vet pass is claimed.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-checker>
go test -buildvcs=false ./kir -run '^(TestNativeObject|TestNativeEnum)' -count=1
go test -buildvcs=false ./internal/cppbindings ./internal/bindingcli \
  ./internal/sourcecompiler ./internal/sourcecli ./tools/coverage-report -count=1
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli -count=1
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(EnumOperations|NativeEnumsRejections$|NativeEnumsCompilerMemory$)' \
  -count=1 -v -timeout=30m
```

Generate the public example's catalog from
[its selection plan](../../examples/native-enum-objects/selections.json) using
`hakuryu-bindings`; pass the result to `hakuryu` with the example header's include
directory, following the normal Kenbi-before-native-compilation workflow.

## Source provenance

The checker was rebuilt from the current 21-file Nim/nimble CLI inventory,
with base revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Its copied sources
were compared again with the current tree. The 292-file frontend source/header
inventory matched the compiled ordinary snapshot. Inventories map sorted
project-relative paths to SHA256 as sorted, two-space-indented JSON without a
final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `c6f9e65e86ee87811ca278acb8df6996d5cca7b0857952466ceee3a157a19b66` |
| Frontend source inventory | `77f11e65d27de79c7e16b1ff7271b1fcef2ab1c415a4a99e11a1073dad7155c9` |
| kir/native_objects.go | `8c8378366a18ae35e01814636cffb6d941f38cdc87ebbba71937ad3fa567bdaf` |
| kir/switch_validate.go | `7ea766465249c42dff728f487330a4acb1d8633bfc020c702631427392e7f729` |
| internal/cppbindings/discovery_classes.go | `1332eb986e748c98fd13e641c2e1030f76f629017f2ec7c449e718b179ebd156` |
| internal/cppfrontendtest/testdata/native_enum_cells.hpp | `2ed0982500a0b6416b7c4d1a0e07ba23a66637912db2b08d5064f270538498f3` |
| examples/native-enum-objects/main.kirsrc | `e3dc7216858e8cb8afb367ee391a3c0fd877a2a9d79c380e42f5e13997c00554` |

Executed tools: Linux x86_64, Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After the final source/result audit, the task-owned temporary directory and its
locator were removed: **4,148 files / 379,772,353 logical bytes**
(362.2 MiB). This includes copied checker sources, Go/Nim caches,
compiler snapshots, generated catalogs, binaries and raw logs. Only this task's
artifacts were removed; results, fingerprints and reproduction instructions
remain in this report.
